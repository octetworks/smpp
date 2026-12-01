package smpp

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"slices"
	"unsafe"
)

// ErrMalformedHeader indicates a malformed header field or a header that does not match the typed codec method.
var ErrMalformedHeader = errors.New("smpp: malformed header")

// ErrMalformedBody indicates a malformed body field or layout.
var ErrMalformedBody = errors.New("smpp: malformed body")

// Decoder decodes SMPP PDUs without copying strings or byte payloads.
// It holds no per-packet state and may be shared between goroutines.
type Decoder struct {
	v Version
}

// NewDecoder returns a decoder for the given SMPP version.
func NewDecoder(v Version) *Decoder {
	return &Decoder{v: v}
}

// take advances data past the first n bytes and returns them.
func (d *Decoder) take(data *[]byte, n int) ([]byte, error) {
	if n > len(*data) {
		return nil, io.ErrUnexpectedEOF
	}
	value := (*data)[:n:n]
	*data = (*data)[n:]
	return value, nil
}

func (d *Decoder) byte(data *[]byte) (uint8, error) {
	value, err := d.take(data, 1)
	if err != nil {
		return 0, err
	}
	return value[0], nil
}

func (d *Decoder) uint16(data *[]byte) (uint16, error) {
	value, err := d.take(data, 2)
	if err != nil {
		return 0, err
	}
	return binary.BigEndian.Uint16(value), nil
}

func (d *Decoder) uint32(data *[]byte) (uint32, error) {
	value, err := d.take(data, 4)
	if err != nil {
		return 0, err
	}
	return binary.BigEndian.Uint32(value), nil
}

// cstring reads a C-Octet String terminated with a NULL octet.
// limit is the maximum field size in octets, including the terminator.
// A fixed string is either a single NULL octet or exactly limit octets
// ending with NULL; any other terminator position is a protocol error.
func (d *Decoder) cstring(data *[]byte, limit int, fixed bool) (string, error) {
	value := (*data)[:min(len(*data), limit)]
	n := bytes.IndexByte(value, 0)
	if n < 0 {
		if len(*data) < limit {
			return "", io.ErrUnexpectedEOF
		}
		return "", fmt.Errorf("%w: C-Octet String longer than %d octets", ErrMalformedBody, limit)
	}
	if fixed && n != 0 && n != limit-1 {
		return "", fmt.Errorf("%w: fixed C-Octet String is not %d octets", ErrMalformedBody, limit)
	}
	*data = (*data)[n+1:]
	// The caller owns the input and must keep it immutable while the PDU is in use.
	return unsafe.String(unsafe.SliceData(value), n), nil
}

// resetList truncates the slice and clears its entries so they no longer
// reference the previous packet, keeping the backing array for reuse.
func (d *Decoder) resetList[S ~[]E, E any](s S) S {
	clear(s)
	return s[:0]
}

// init validates the frame and returns its dst.Body.
func (d *Decoder) init(header Header, commandID uint32, src []byte) ([]byte, error) {
	if header.CommandID != commandID {
		return nil, fmt.Errorf("%w: command 0x%08X, expected 0x%08X", ErrMalformedHeader, header.CommandID, commandID)
	}
	if !d.v.SupportsCommand(commandID) {
		return nil, fmt.Errorf("%w: command 0x%08X for version 0x%02X", ErrUnsupportedVersion, commandID, d.v)
	}
	if header.CommandLength < HeaderLength {
		return nil, fmt.Errorf("%w: command_length %d", ErrMalformedHeader, header.CommandLength)
	}
	if int(header.CommandLength) > len(src) {
		return nil, io.ErrUnexpectedEOF
	}

	return src[HeaderLength:header.CommandLength], nil
}

// decodeOptionalParameters decodes optional parameters from data into params.
func (d *Decoder) decodeOptionalParameters(params *OptionalParameters, data []byte) error {
	*params = d.resetList(*params)

	for len(data) != 0 {
		tag, err := d.uint16(&data)
		if err != nil {
			return err
		}
		length, err := d.uint16(&data)
		if err != nil {
			return err
		}
		value, err := d.take(&data, int(length))
		if err != nil {
			return err
		}

		*params = append(*params, OptionalParameter{
			Tag:    tag,
			Length: length,
			Value:  value,
		})
	}

	return nil
}

// DecodeHeader reads the first 16 bytes of src into dst; the body need not be
// present. It only parses the header; the Decode<Command> methods validate the frame.
func (d *Decoder) DecodeHeader(dst *Header, src []byte) error {
	length, err := d.uint32(&src)
	if err != nil {
		return err
	}
	id, err := d.uint32(&src)
	if err != nil {
		return err
	}
	status, err := d.uint32(&src)
	if err != nil {
		return err
	}
	sequence, err := d.uint32(&src)
	if err != nil {
		return err
	}

	dst.CommandLength = length
	dst.CommandID = id
	dst.CommandStatus = status
	dst.SequenceNumber = sequence

	return nil
}

// DecodeGenericNack decodes a generic_nack frame into dst, including its header.
func (d *Decoder) DecodeGenericNack(dst *GenericNackPDU, header Header, src []byte) error {
	data, err := d.init(header, GenericNack, src)
	if err != nil {
		return err
	}

	if err = d.decodeOptionalParameters(&dst.Body.OptionalParameters, data); err != nil {
		return err
	}

	dst.Header = header

	return nil
}

// DecodeBindReceiver decodes a bind_receiver frame into dst, including its header.
func (d *Decoder) DecodeBindReceiver(dst *BindReceiverPDU, header Header, src []byte) error {
	data, err := d.init(header, BindReceiver, src)
	if err != nil {
		return err
	}

	dst.Body = BindReceiverBody{
		OptionalParameters: d.resetList(dst.Body.OptionalParameters),
	}
	if dst.Body.SystemID, err = d.cstring(&data, 16, false); err != nil {
		return err
	}
	if dst.Body.Password, err = d.cstring(&data, 9, false); err != nil {
		return err
	}
	if dst.Body.SystemType, err = d.cstring(&data, 13, false); err != nil {
		return err
	}
	if dst.Body.InterfaceVersion, err = d.byte(&data); err != nil {
		return err
	}
	if dst.Body.AddrTon, err = d.byte(&data); err != nil {
		return err
	}
	if dst.Body.AddrNpi, err = d.byte(&data); err != nil {
		return err
	}
	if dst.Body.AddressRange, err = d.cstring(&data, 41, false); err != nil {
		return err
	}

	if err = d.decodeOptionalParameters(&dst.Body.OptionalParameters, data); err != nil {
		return err
	}

	dst.Header = header

	return nil
}

// DecodeBindReceiverResp decodes a bind_receiver_resp frame into dst, including its header.
func (d *Decoder) DecodeBindReceiverResp(dst *BindReceiverRespPDU, header Header, src []byte) error {
	data, err := d.init(header, BindReceiverResp, src)
	if err != nil {
		return err
	}

	dst.Body = BindReceiverRespBody{
		OptionalParameters: d.resetList(dst.Body.OptionalParameters),
	}
	if !header.IsErrorResponse() {
		if dst.Body.SystemID, err = d.cstring(&data, 16, false); err != nil {
			return err
		}
	}

	if err = d.decodeOptionalParameters(&dst.Body.OptionalParameters, data); err != nil {
		return err
	}

	dst.Header = header

	return nil
}

// DecodeBindTransmitter decodes a bind_transmitter frame into dst, including its header.
func (d *Decoder) DecodeBindTransmitter(dst *BindTransmitterPDU, header Header, src []byte) error {
	data, err := d.init(header, BindTransmitter, src)
	if err != nil {
		return err
	}

	dst.Body = BindTransmitterBody{
		OptionalParameters: d.resetList(dst.Body.OptionalParameters),
	}
	if dst.Body.SystemID, err = d.cstring(&data, 16, false); err != nil {
		return err
	}
	if dst.Body.Password, err = d.cstring(&data, 9, false); err != nil {
		return err
	}
	if dst.Body.SystemType, err = d.cstring(&data, 13, false); err != nil {
		return err
	}
	if dst.Body.InterfaceVersion, err = d.byte(&data); err != nil {
		return err
	}
	if dst.Body.AddrTon, err = d.byte(&data); err != nil {
		return err
	}
	if dst.Body.AddrNpi, err = d.byte(&data); err != nil {
		return err
	}
	if dst.Body.AddressRange, err = d.cstring(&data, 41, false); err != nil {
		return err
	}

	if err = d.decodeOptionalParameters(&dst.Body.OptionalParameters, data); err != nil {
		return err
	}

	dst.Header = header

	return nil
}

// DecodeBindTransmitterResp decodes a bind_transmitter_resp frame into dst, including its header.
func (d *Decoder) DecodeBindTransmitterResp(dst *BindTransmitterRespPDU, header Header, src []byte) error {
	data, err := d.init(header, BindTransmitterResp, src)
	if err != nil {
		return err
	}

	dst.Body = BindTransmitterRespBody{
		OptionalParameters: d.resetList(dst.Body.OptionalParameters),
	}
	if !header.IsErrorResponse() {
		if dst.Body.SystemID, err = d.cstring(&data, 16, false); err != nil {
			return err
		}
	}

	if err = d.decodeOptionalParameters(&dst.Body.OptionalParameters, data); err != nil {
		return err
	}

	dst.Header = header

	return nil
}

// DecodeQuerySm decodes a query_sm frame into dst, including its header.
func (d *Decoder) DecodeQuerySm(dst *QuerySmPDU, header Header, src []byte) error {
	data, err := d.init(header, QuerySm, src)
	if err != nil {
		return err
	}

	dst.Body = QuerySmBody{
		OptionalParameters: d.resetList(dst.Body.OptionalParameters),
	}
	if dst.Body.MessageID, err = d.cstring(&data, 65, false); err != nil {
		return err
	}
	if dst.Body.SourceAddrTon, err = d.byte(&data); err != nil {
		return err
	}
	if dst.Body.SourceAddrNpi, err = d.byte(&data); err != nil {
		return err
	}
	if dst.Body.SourceAddr, err = d.cstring(&data, 21, false); err != nil {
		return err
	}

	if err = d.decodeOptionalParameters(&dst.Body.OptionalParameters, data); err != nil {
		return err
	}

	dst.Header = header

	return nil
}

// DecodeQuerySmResp decodes a query_sm_resp frame into dst, including its header.
func (d *Decoder) DecodeQuerySmResp(dst *QuerySmRespPDU, header Header, src []byte) error {
	data, err := d.init(header, QuerySmResp, src)
	if err != nil {
		return err
	}

	dst.Body = QuerySmRespBody{
		OptionalParameters: d.resetList(dst.Body.OptionalParameters),
	}
	if !header.IsErrorResponse() {
		if dst.Body.MessageID, err = d.cstring(&data, 65, false); err != nil {
			return err
		}
		if dst.Body.FinalDate, err = d.cstring(&data, 17, true); err != nil {
			return err
		}
		if dst.Body.MessageState, err = d.byte(&data); err != nil {
			return err
		}
		if dst.Body.ErrorCode, err = d.byte(&data); err != nil {
			return err
		}
	}

	if err = d.decodeOptionalParameters(&dst.Body.OptionalParameters, data); err != nil {
		return err
	}

	dst.Header = header

	return nil
}

// DecodeSubmitSm decodes a submit_sm frame into dst, including its header.
func (d *Decoder) DecodeSubmitSm(dst *SubmitSmPDU, header Header, src []byte) error {
	data, err := d.init(header, SubmitSm, src)
	if err != nil {
		return err
	}

	dst.Body = SubmitSmBody{
		OptionalParameters: d.resetList(dst.Body.OptionalParameters),
	}
	if dst.Body.ServiceType, err = d.cstring(&data, 6, false); err != nil {
		return err
	}
	if dst.Body.SourceAddrTon, err = d.byte(&data); err != nil {
		return err
	}
	if dst.Body.SourceAddrNpi, err = d.byte(&data); err != nil {
		return err
	}
	if dst.Body.SourceAddr, err = d.cstring(&data, 21, false); err != nil {
		return err
	}
	if dst.Body.DestAddrTon, err = d.byte(&data); err != nil {
		return err
	}
	if dst.Body.DestAddrNpi, err = d.byte(&data); err != nil {
		return err
	}
	if dst.Body.DestinationAddr, err = d.cstring(&data, 21, false); err != nil {
		return err
	}
	if dst.Body.EsmClass, err = d.byte(&data); err != nil {
		return err
	}
	if dst.Body.ProtocolID, err = d.byte(&data); err != nil {
		return err
	}
	if dst.Body.PriorityFlag, err = d.byte(&data); err != nil {
		return err
	}
	if dst.Body.ScheduleDeliveryTime, err = d.cstring(&data, 17, true); err != nil {
		return err
	}
	if dst.Body.ValidityPeriod, err = d.cstring(&data, 17, true); err != nil {
		return err
	}
	if dst.Body.RegisteredDelivery, err = d.byte(&data); err != nil {
		return err
	}
	if dst.Body.ReplaceIfPresentFlag, err = d.byte(&data); err != nil {
		return err
	}
	if dst.Body.DataCoding, err = d.byte(&data); err != nil {
		return err
	}
	if dst.Body.SmDefaultMsgID, err = d.byte(&data); err != nil {
		return err
	}
	if dst.Body.SmLength, err = d.byte(&data); err != nil {
		return err
	}
	if dst.Body.ShortMessage, err = d.take(&data, int(dst.Body.SmLength)); err != nil {
		return err
	}

	if err = d.decodeOptionalParameters(&dst.Body.OptionalParameters, data); err != nil {
		return err
	}

	dst.Header = header

	return nil
}

// DecodeSubmitSmResp decodes a submit_sm_resp frame into dst, including its header.
func (d *Decoder) DecodeSubmitSmResp(dst *SubmitSmRespPDU, header Header, src []byte) error {
	data, err := d.init(header, SubmitSmResp, src)
	if err != nil {
		return err
	}

	dst.Body = SubmitSmRespBody{
		OptionalParameters: d.resetList(dst.Body.OptionalParameters),
	}
	if !header.IsErrorResponse() {
		if dst.Body.MessageID, err = d.cstring(&data, 65, false); err != nil {
			return err
		}
	}

	if err = d.decodeOptionalParameters(&dst.Body.OptionalParameters, data); err != nil {
		return err
	}

	dst.Header = header

	return nil
}

// DecodeDeliverSm decodes a deliver_sm frame into dst, including its header.
func (d *Decoder) DecodeDeliverSm(dst *DeliverSmPDU, header Header, src []byte) error {
	data, err := d.init(header, DeliverSm, src)
	if err != nil {
		return err
	}

	dst.Body = DeliverSmBody{
		OptionalParameters: d.resetList(dst.Body.OptionalParameters),
	}
	if dst.Body.ServiceType, err = d.cstring(&data, 6, false); err != nil {
		return err
	}
	if dst.Body.SourceAddrTon, err = d.byte(&data); err != nil {
		return err
	}
	if dst.Body.SourceAddrNpi, err = d.byte(&data); err != nil {
		return err
	}
	if dst.Body.SourceAddr, err = d.cstring(&data, 21, false); err != nil {
		return err
	}
	if dst.Body.DestAddrTon, err = d.byte(&data); err != nil {
		return err
	}
	if dst.Body.DestAddrNpi, err = d.byte(&data); err != nil {
		return err
	}
	if dst.Body.DestinationAddr, err = d.cstring(&data, 21, false); err != nil {
		return err
	}
	if dst.Body.EsmClass, err = d.byte(&data); err != nil {
		return err
	}
	if dst.Body.ProtocolID, err = d.byte(&data); err != nil {
		return err
	}
	if dst.Body.PriorityFlag, err = d.byte(&data); err != nil {
		return err
	}
	if dst.Body.ScheduleDeliveryTime, err = d.cstring(&data, 17, true); err != nil {
		return err
	}
	if dst.Body.ValidityPeriod, err = d.cstring(&data, 17, true); err != nil {
		return err
	}
	if dst.Body.RegisteredDelivery, err = d.byte(&data); err != nil {
		return err
	}
	if dst.Body.ReplaceIfPresentFlag, err = d.byte(&data); err != nil {
		return err
	}
	if dst.Body.DataCoding, err = d.byte(&data); err != nil {
		return err
	}
	if dst.Body.SmDefaultMsgID, err = d.byte(&data); err != nil {
		return err
	}
	if dst.Body.SmLength, err = d.byte(&data); err != nil {
		return err
	}
	if dst.Body.ShortMessage, err = d.take(&data, int(dst.Body.SmLength)); err != nil {
		return err
	}

	if err = d.decodeOptionalParameters(&dst.Body.OptionalParameters, data); err != nil {
		return err
	}

	dst.Header = header

	return nil
}

// DecodeDeliverSmResp decodes a deliver_sm_resp frame into dst, including its header.
func (d *Decoder) DecodeDeliverSmResp(dst *DeliverSmRespPDU, header Header, src []byte) error {
	data, err := d.init(header, DeliverSmResp, src)
	if err != nil {
		return err
	}

	dst.Body = DeliverSmRespBody{
		OptionalParameters: d.resetList(dst.Body.OptionalParameters),
	}
	if !header.IsErrorResponse() {
		if dst.Body.MessageID, err = d.cstring(&data, 65, false); err != nil {
			return err
		}
	}

	if err = d.decodeOptionalParameters(&dst.Body.OptionalParameters, data); err != nil {
		return err
	}

	dst.Header = header

	return nil
}

// DecodeUnbind decodes a unbind frame into dst, including its header.
func (d *Decoder) DecodeUnbind(dst *UnbindPDU, header Header, src []byte) error {
	data, err := d.init(header, Unbind, src)
	if err != nil {
		return err
	}

	if err = d.decodeOptionalParameters(&dst.Body.OptionalParameters, data); err != nil {
		return err
	}

	dst.Header = header

	return nil
}

// DecodeUnbindResp decodes a unbind_resp frame into dst, including its header.
func (d *Decoder) DecodeUnbindResp(dst *UnbindRespPDU, header Header, src []byte) error {
	data, err := d.init(header, UnbindResp, src)
	if err != nil {
		return err
	}

	if err = d.decodeOptionalParameters(&dst.Body.OptionalParameters, data); err != nil {
		return err
	}

	dst.Header = header

	return nil
}

// DecodeReplaceSm decodes a replace_sm frame into dst, including its header.
func (d *Decoder) DecodeReplaceSm(dst *ReplaceSmPDU, header Header, src []byte) error {
	data, err := d.init(header, ReplaceSm, src)
	if err != nil {
		return err
	}

	dst.Body = ReplaceSmBody{
		OptionalParameters: d.resetList(dst.Body.OptionalParameters),
	}
	if dst.Body.MessageID, err = d.cstring(&data, 65, false); err != nil {
		return err
	}
	if dst.Body.SourceAddrTon, err = d.byte(&data); err != nil {
		return err
	}
	if dst.Body.SourceAddrNpi, err = d.byte(&data); err != nil {
		return err
	}
	if dst.Body.SourceAddr, err = d.cstring(&data, 21, false); err != nil {
		return err
	}
	if dst.Body.ScheduleDeliveryTime, err = d.cstring(&data, 17, true); err != nil {
		return err
	}
	if dst.Body.ValidityPeriod, err = d.cstring(&data, 17, true); err != nil {
		return err
	}
	if dst.Body.RegisteredDelivery, err = d.byte(&data); err != nil {
		return err
	}
	if dst.Body.SmDefaultMsgID, err = d.byte(&data); err != nil {
		return err
	}
	if dst.Body.SmLength, err = d.byte(&data); err != nil {
		return err
	}
	if dst.Body.ShortMessage, err = d.take(&data, int(dst.Body.SmLength)); err != nil {
		return err
	}

	if err = d.decodeOptionalParameters(&dst.Body.OptionalParameters, data); err != nil {
		return err
	}

	dst.Header = header

	return nil
}

// DecodeReplaceSmResp decodes a replace_sm_resp frame into dst, including its header.
func (d *Decoder) DecodeReplaceSmResp(dst *ReplaceSmRespPDU, header Header, src []byte) error {
	data, err := d.init(header, ReplaceSmResp, src)
	if err != nil {
		return err
	}

	if err = d.decodeOptionalParameters(&dst.Body.OptionalParameters, data); err != nil {
		return err
	}

	dst.Header = header

	return nil
}

// DecodeCancelSm decodes a cancel_sm frame into dst, including its header.
func (d *Decoder) DecodeCancelSm(dst *CancelSmPDU, header Header, src []byte) error {
	data, err := d.init(header, CancelSm, src)
	if err != nil {
		return err
	}

	dst.Body = CancelSmBody{
		OptionalParameters: d.resetList(dst.Body.OptionalParameters),
	}
	if dst.Body.ServiceType, err = d.cstring(&data, 6, false); err != nil {
		return err
	}
	if dst.Body.MessageID, err = d.cstring(&data, 65, false); err != nil {
		return err
	}
	if dst.Body.SourceAddrTon, err = d.byte(&data); err != nil {
		return err
	}
	if dst.Body.SourceAddrNpi, err = d.byte(&data); err != nil {
		return err
	}
	if dst.Body.SourceAddr, err = d.cstring(&data, 21, false); err != nil {
		return err
	}
	if dst.Body.DestAddrTon, err = d.byte(&data); err != nil {
		return err
	}
	if dst.Body.DestAddrNpi, err = d.byte(&data); err != nil {
		return err
	}
	if dst.Body.DestinationAddr, err = d.cstring(&data, 21, false); err != nil {
		return err
	}

	if err = d.decodeOptionalParameters(&dst.Body.OptionalParameters, data); err != nil {
		return err
	}

	dst.Header = header

	return nil
}

// DecodeCancelSmResp decodes a cancel_sm_resp frame into dst, including its header.
func (d *Decoder) DecodeCancelSmResp(dst *CancelSmRespPDU, header Header, src []byte) error {
	data, err := d.init(header, CancelSmResp, src)
	if err != nil {
		return err
	}

	if err = d.decodeOptionalParameters(&dst.Body.OptionalParameters, data); err != nil {
		return err
	}

	dst.Header = header

	return nil
}

// DecodeBindTransceiver decodes a bind_transceiver frame into dst, including its header.
func (d *Decoder) DecodeBindTransceiver(dst *BindTransceiverPDU, header Header, src []byte) error {
	data, err := d.init(header, BindTransceiver, src)
	if err != nil {
		return err
	}

	dst.Body = BindTransceiverBody{
		OptionalParameters: d.resetList(dst.Body.OptionalParameters),
	}
	if dst.Body.SystemID, err = d.cstring(&data, 16, false); err != nil {
		return err
	}
	if dst.Body.Password, err = d.cstring(&data, 9, false); err != nil {
		return err
	}
	if dst.Body.SystemType, err = d.cstring(&data, 13, false); err != nil {
		return err
	}
	if dst.Body.InterfaceVersion, err = d.byte(&data); err != nil {
		return err
	}
	if dst.Body.AddrTon, err = d.byte(&data); err != nil {
		return err
	}
	if dst.Body.AddrNpi, err = d.byte(&data); err != nil {
		return err
	}
	if dst.Body.AddressRange, err = d.cstring(&data, 41, false); err != nil {
		return err
	}

	if err = d.decodeOptionalParameters(&dst.Body.OptionalParameters, data); err != nil {
		return err
	}

	dst.Header = header

	return nil
}

// DecodeBindTransceiverResp decodes a bind_transceiver_resp frame into dst, including its header.
func (d *Decoder) DecodeBindTransceiverResp(dst *BindTransceiverRespPDU, header Header, src []byte) error {
	data, err := d.init(header, BindTransceiverResp, src)
	if err != nil {
		return err
	}

	dst.Body = BindTransceiverRespBody{
		OptionalParameters: d.resetList(dst.Body.OptionalParameters),
	}
	if !header.IsErrorResponse() {
		if dst.Body.SystemID, err = d.cstring(&data, 16, false); err != nil {
			return err
		}
	}

	if err = d.decodeOptionalParameters(&dst.Body.OptionalParameters, data); err != nil {
		return err
	}

	dst.Header = header

	return nil
}

// DecodeOutbind decodes a outbind frame into dst, including its header.
func (d *Decoder) DecodeOutbind(dst *OutbindPDU, header Header, src []byte) error {
	data, err := d.init(header, Outbind, src)
	if err != nil {
		return err
	}

	dst.Body = OutbindBody{
		OptionalParameters: d.resetList(dst.Body.OptionalParameters),
	}
	if dst.Body.SystemID, err = d.cstring(&data, 16, false); err != nil {
		return err
	}
	if dst.Body.Password, err = d.cstring(&data, 9, false); err != nil {
		return err
	}

	if err = d.decodeOptionalParameters(&dst.Body.OptionalParameters, data); err != nil {
		return err
	}

	dst.Header = header

	return nil
}

// DecodeEnquireLink decodes a enquire_link frame into dst, including its header.
func (d *Decoder) DecodeEnquireLink(dst *EnquireLinkPDU, header Header, src []byte) error {
	data, err := d.init(header, EnquireLink, src)
	if err != nil {
		return err
	}

	if err = d.decodeOptionalParameters(&dst.Body.OptionalParameters, data); err != nil {
		return err
	}

	dst.Header = header

	return nil
}

// DecodeEnquireLinkResp decodes a enquire_link_resp frame into dst, including its header.
func (d *Decoder) DecodeEnquireLinkResp(dst *EnquireLinkRespPDU, header Header, src []byte) error {
	data, err := d.init(header, EnquireLinkResp, src)
	if err != nil {
		return err
	}

	if err = d.decodeOptionalParameters(&dst.Body.OptionalParameters, data); err != nil {
		return err
	}

	dst.Header = header

	return nil
}

// DecodeSubmitMulti decodes a submit_multi frame into dst, including its header.
func (d *Decoder) DecodeSubmitMulti(dst *SubmitMultiPDU, header Header, src []byte) error {
	data, err := d.init(header, SubmitMulti, src)
	if err != nil {
		return err
	}

	dst.Body = SubmitMultiBody{
		OptionalParameters: d.resetList(dst.Body.OptionalParameters),
		DestAddresses:      d.resetList(dst.Body.DestAddresses),
	}
	if dst.Body.ServiceType, err = d.cstring(&data, 6, false); err != nil {
		return err
	}
	if dst.Body.SourceAddrTon, err = d.byte(&data); err != nil {
		return err
	}
	if dst.Body.SourceAddrNpi, err = d.byte(&data); err != nil {
		return err
	}
	if dst.Body.SourceAddr, err = d.cstring(&data, 21, false); err != nil {
		return err
	}
	if dst.Body.NumberOfDests, err = d.byte(&data); err != nil {
		return err
	}

	dst.Body.DestAddresses = slices.Grow(dst.Body.DestAddresses, int(dst.Body.NumberOfDests))[:dst.Body.NumberOfDests]

	for i := range dst.Body.DestAddresses {
		dest := &dst.Body.DestAddresses[i]
		*dest = DestAddress{}

		if dest.DestFlag, err = d.byte(&data); err != nil {
			return err
		}
		switch dest.DestFlag {
		case DestFlagSme:
			if dest.DestAddrTon, err = d.byte(&data); err != nil {
				return err
			}
			if dest.DestAddrNpi, err = d.byte(&data); err != nil {
				return err
			}
			if dest.DestinationAddr, err = d.cstring(&data, 21, false); err != nil {
				return err
			}
		case DestFlagDistList:
			if dest.DlName, err = d.cstring(&data, 21, false); err != nil {
				return err
			}
		default:
			return fmt.Errorf("%w: unexpected dest_flag %d", ErrMalformedBody, dest.DestFlag)
		}
	}

	if dst.Body.EsmClass, err = d.byte(&data); err != nil {
		return err
	}
	if dst.Body.ProtocolID, err = d.byte(&data); err != nil {
		return err
	}
	if dst.Body.PriorityFlag, err = d.byte(&data); err != nil {
		return err
	}
	if dst.Body.ScheduleDeliveryTime, err = d.cstring(&data, 17, true); err != nil {
		return err
	}
	if dst.Body.ValidityPeriod, err = d.cstring(&data, 17, true); err != nil {
		return err
	}
	if dst.Body.RegisteredDelivery, err = d.byte(&data); err != nil {
		return err
	}
	if dst.Body.ReplaceIfPresentFlag, err = d.byte(&data); err != nil {
		return err
	}
	if dst.Body.DataCoding, err = d.byte(&data); err != nil {
		return err
	}
	if dst.Body.SmDefaultMsgID, err = d.byte(&data); err != nil {
		return err
	}
	if dst.Body.SmLength, err = d.byte(&data); err != nil {
		return err
	}
	if dst.Body.ShortMessage, err = d.take(&data, int(dst.Body.SmLength)); err != nil {
		return err
	}

	if err = d.decodeOptionalParameters(&dst.Body.OptionalParameters, data); err != nil {
		return err
	}

	dst.Header = header

	return nil
}

// DecodeSubmitMultiResp decodes a submit_multi_resp frame into dst, including its header.
func (d *Decoder) DecodeSubmitMultiResp(dst *SubmitMultiRespPDU, header Header, src []byte) error {
	data, err := d.init(header, SubmitMultiResp, src)
	if err != nil {
		return err
	}

	dst.Body = SubmitMultiRespBody{
		OptionalParameters: d.resetList(dst.Body.OptionalParameters),
		UnsuccessSmes:      d.resetList(dst.Body.UnsuccessSmes),
	}
	if !header.IsErrorResponse() {
		if dst.Body.MessageID, err = d.cstring(&data, 65, false); err != nil {
			return err
		}
		if dst.Body.NoUnsuccess, err = d.byte(&data); err != nil {
			return err
		}

		dst.Body.UnsuccessSmes = slices.Grow(dst.Body.UnsuccessSmes, int(dst.Body.NoUnsuccess))[:dst.Body.NoUnsuccess]

		for i := range dst.Body.UnsuccessSmes {
			sme := &dst.Body.UnsuccessSmes[i]
			*sme = UnsuccessSme{}

			if sme.DestAddrTon, err = d.byte(&data); err != nil {
				return err
			}
			if sme.DestAddrNpi, err = d.byte(&data); err != nil {
				return err
			}
			if sme.DestinationAddr, err = d.cstring(&data, 21, false); err != nil {
				return err
			}
			if sme.ErrorStatusCode, err = d.uint32(&data); err != nil {
				return err
			}
		}
	}

	if err = d.decodeOptionalParameters(&dst.Body.OptionalParameters, data); err != nil {
		return err
	}

	dst.Header = header

	return nil
}

// DecodeAlertNotification decodes a alert_notification frame into dst, including its header.
func (d *Decoder) DecodeAlertNotification(dst *AlertNotificationPDU, header Header, src []byte) error {
	data, err := d.init(header, AlertNotification, src)
	if err != nil {
		return err
	}

	dst.Body = AlertNotificationBody{
		OptionalParameters: d.resetList(dst.Body.OptionalParameters),
	}
	if dst.Body.SourceAddrTon, err = d.byte(&data); err != nil {
		return err
	}
	if dst.Body.SourceAddrNpi, err = d.byte(&data); err != nil {
		return err
	}
	if dst.Body.SourceAddr, err = d.cstring(&data, 65, false); err != nil {
		return err
	}
	if dst.Body.EsmeAddrTon, err = d.byte(&data); err != nil {
		return err
	}
	if dst.Body.EsmeAddrNpi, err = d.byte(&data); err != nil {
		return err
	}
	if dst.Body.EsmeAddr, err = d.cstring(&data, 65, false); err != nil {
		return err
	}

	if err = d.decodeOptionalParameters(&dst.Body.OptionalParameters, data); err != nil {
		return err
	}

	dst.Header = header

	return nil
}

// DecodeDataSm decodes a data_sm frame into dst, including its header.
func (d *Decoder) DecodeDataSm(dst *DataSmPDU, header Header, src []byte) error {
	data, err := d.init(header, DataSm, src)
	if err != nil {
		return err
	}

	dst.Body = DataSmBody{
		OptionalParameters: d.resetList(dst.Body.OptionalParameters),
	}
	if dst.Body.ServiceType, err = d.cstring(&data, 6, false); err != nil {
		return err
	}
	if dst.Body.SourceAddrTon, err = d.byte(&data); err != nil {
		return err
	}
	if dst.Body.SourceAddrNpi, err = d.byte(&data); err != nil {
		return err
	}
	if dst.Body.SourceAddr, err = d.cstring(&data, 21, false); err != nil {
		return err
	}
	if dst.Body.DestAddrTon, err = d.byte(&data); err != nil {
		return err
	}
	if dst.Body.DestAddrNpi, err = d.byte(&data); err != nil {
		return err
	}
	if dst.Body.DestinationAddr, err = d.cstring(&data, 21, false); err != nil {
		return err
	}
	if dst.Body.EsmClass, err = d.byte(&data); err != nil {
		return err
	}
	if dst.Body.RegisteredDelivery, err = d.byte(&data); err != nil {
		return err
	}
	if dst.Body.DataCoding, err = d.byte(&data); err != nil {
		return err
	}

	if err = d.decodeOptionalParameters(&dst.Body.OptionalParameters, data); err != nil {
		return err
	}

	dst.Header = header

	return nil
}

// DecodeDataSmResp decodes a data_sm_resp frame into dst, including its header.
func (d *Decoder) DecodeDataSmResp(dst *DataSmRespPDU, header Header, src []byte) error {
	data, err := d.init(header, DataSmResp, src)
	if err != nil {
		return err
	}

	dst.Body = DataSmRespBody{
		OptionalParameters: d.resetList(dst.Body.OptionalParameters),
	}
	if !header.IsErrorResponse() {
		if dst.Body.MessageID, err = d.cstring(&data, 65, false); err != nil {
			return err
		}
	}

	if err = d.decodeOptionalParameters(&dst.Body.OptionalParameters, data); err != nil {
		return err
	}

	dst.Header = header

	return nil
}

// DecodeBroadcastSm decodes a broadcast_sm frame into dst, including its header.
func (d *Decoder) DecodeBroadcastSm(dst *BroadcastSmPDU, header Header, src []byte) error {
	data, err := d.init(header, BroadcastSm, src)
	if err != nil {
		return err
	}

	dst.Body = BroadcastSmBody{
		OptionalParameters: d.resetList(dst.Body.OptionalParameters),
	}
	if dst.Body.ServiceType, err = d.cstring(&data, 6, false); err != nil {
		return err
	}
	if dst.Body.SourceAddrTon, err = d.byte(&data); err != nil {
		return err
	}
	if dst.Body.SourceAddrNpi, err = d.byte(&data); err != nil {
		return err
	}
	if dst.Body.SourceAddr, err = d.cstring(&data, 21, false); err != nil {
		return err
	}
	if dst.Body.MessageID, err = d.cstring(&data, 65, false); err != nil {
		return err
	}
	if dst.Body.PriorityFlag, err = d.byte(&data); err != nil {
		return err
	}
	if dst.Body.ScheduleDeliveryTime, err = d.cstring(&data, 17, true); err != nil {
		return err
	}
	if dst.Body.ValidityPeriod, err = d.cstring(&data, 17, true); err != nil {
		return err
	}
	if dst.Body.ReplaceIfPresentFlag, err = d.byte(&data); err != nil {
		return err
	}
	if dst.Body.DataCoding, err = d.byte(&data); err != nil {
		return err
	}
	if dst.Body.SmDefaultMsgID, err = d.byte(&data); err != nil {
		return err
	}

	if err = d.decodeOptionalParameters(&dst.Body.OptionalParameters, data); err != nil {
		return err
	}

	dst.Header = header

	return nil
}

// DecodeBroadcastSmResp decodes a broadcast_sm_resp frame into dst, including its header.
func (d *Decoder) DecodeBroadcastSmResp(dst *BroadcastSmRespPDU, header Header, src []byte) error {
	data, err := d.init(header, BroadcastSmResp, src)
	if err != nil {
		return err
	}

	dst.Body = BroadcastSmRespBody{
		OptionalParameters: d.resetList(dst.Body.OptionalParameters),
	}
	if !header.IsErrorResponse() {
		if dst.Body.MessageID, err = d.cstring(&data, 65, false); err != nil {
			return err
		}
	}

	if err = d.decodeOptionalParameters(&dst.Body.OptionalParameters, data); err != nil {
		return err
	}

	dst.Header = header

	return nil
}

// DecodeQueryBroadcastSm decodes a query_broadcast_sm frame into dst, including its header.
func (d *Decoder) DecodeQueryBroadcastSm(dst *QueryBroadcastSmPDU, header Header, src []byte) error {
	data, err := d.init(header, QueryBroadcastSm, src)
	if err != nil {
		return err
	}

	dst.Body = QueryBroadcastSmBody{
		OptionalParameters: d.resetList(dst.Body.OptionalParameters),
	}
	if dst.Body.MessageID, err = d.cstring(&data, 65, false); err != nil {
		return err
	}
	if dst.Body.SourceAddrTon, err = d.byte(&data); err != nil {
		return err
	}
	if dst.Body.SourceAddrNpi, err = d.byte(&data); err != nil {
		return err
	}
	if dst.Body.SourceAddr, err = d.cstring(&data, 21, false); err != nil {
		return err
	}

	if err = d.decodeOptionalParameters(&dst.Body.OptionalParameters, data); err != nil {
		return err
	}

	dst.Header = header

	return nil
}

// DecodeQueryBroadcastSmResp decodes a query_broadcast_sm_resp frame into dst, including its header.
func (d *Decoder) DecodeQueryBroadcastSmResp(dst *QueryBroadcastSmRespPDU, header Header, src []byte) error {
	data, err := d.init(header, QueryBroadcastSmResp, src)
	if err != nil {
		return err
	}

	dst.Body = QueryBroadcastSmRespBody{
		OptionalParameters: d.resetList(dst.Body.OptionalParameters),
	}
	if !header.IsErrorResponse() {
		if dst.Body.MessageID, err = d.cstring(&data, 65, false); err != nil {
			return err
		}
	}

	if err = d.decodeOptionalParameters(&dst.Body.OptionalParameters, data); err != nil {
		return err
	}

	dst.Header = header

	return nil
}

// DecodeCancelBroadcastSm decodes a cancel_broadcast_sm frame into dst, including its header.
func (d *Decoder) DecodeCancelBroadcastSm(dst *CancelBroadcastSmPDU, header Header, src []byte) error {
	data, err := d.init(header, CancelBroadcastSm, src)
	if err != nil {
		return err
	}

	dst.Body = CancelBroadcastSmBody{
		OptionalParameters: d.resetList(dst.Body.OptionalParameters),
	}
	if dst.Body.ServiceType, err = d.cstring(&data, 6, false); err != nil {
		return err
	}
	if dst.Body.MessageID, err = d.cstring(&data, 65, false); err != nil {
		return err
	}
	if dst.Body.SourceAddrTon, err = d.byte(&data); err != nil {
		return err
	}
	if dst.Body.SourceAddrNpi, err = d.byte(&data); err != nil {
		return err
	}
	if dst.Body.SourceAddr, err = d.cstring(&data, 21, false); err != nil {
		return err
	}

	if err = d.decodeOptionalParameters(&dst.Body.OptionalParameters, data); err != nil {
		return err
	}

	dst.Header = header

	return nil
}

// DecodeCancelBroadcastSmResp decodes a cancel_broadcast_sm_resp frame into dst, including its header.
func (d *Decoder) DecodeCancelBroadcastSmResp(dst *CancelBroadcastSmRespPDU, header Header, src []byte) error {
	data, err := d.init(header, CancelBroadcastSmResp, src)
	if err != nil {
		return err
	}

	if err = d.decodeOptionalParameters(&dst.Body.OptionalParameters, data); err != nil {
		return err
	}

	dst.Header = header

	return nil
}
