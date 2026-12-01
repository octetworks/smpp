package smpp

import (
	"encoding/binary"
	"errors"
	"fmt"
)

// ErrUnsupportedVersion is returned when the PDU is not supported by the codec version.
var ErrUnsupportedVersion = errors.New("smpp: unsupported version")

// Encoder encodes SMPP PDUs.
type Encoder struct {
	v Version
}

// NewEncoder returns an encoder for the given SMPP version.
func NewEncoder(v Version) *Encoder {
	return &Encoder{v: v}
}

// putByte writes v as one octet and returns the rest of the buffer.
func (e *Encoder) putByte(b []byte, v uint8) []byte {
	b[0] = byte(v)

	return b[1:]
}

// putString writes a C-Octet String and returns the rest of the buffer.
func (e *Encoder) putString(b []byte, s string) []byte {
	n := copy(b, s)
	b[n] = 0

	return b[n+1:]
}

// putBytes writes raw octets and returns the rest of the buffer.
func (e *Encoder) putBytes(b []byte, v []byte) []byte {
	return b[copy(b, v):]
}

// putUint16 writes v as a two-octet integer and returns the rest of the buffer.
func (e *Encoder) putUint16(b []byte, v uint16) []byte {
	binary.BigEndian.PutUint16(b, v)

	return b[2:]
}

// putUint32 writes v as a four-octet integer and returns the rest of the buffer.
func (e *Encoder) putUint32(b []byte, v uint32) []byte {
	binary.BigEndian.PutUint32(b, v)

	return b[4:]
}

// putHeader writes an SMPP PDU header into dst, which must hold HeaderLength bytes.
func (e *Encoder) putHeader(dst []byte, header Header) {
	binary.BigEndian.PutUint32(dst[0:4], header.CommandLength)
	binary.BigEndian.PutUint32(dst[4:8], header.CommandID)
	binary.BigEndian.PutUint32(dst[8:12], header.CommandStatus)
	binary.BigEndian.PutUint32(dst[12:16], header.SequenceNumber)
}

// init validates the command, writes the header and returns the body buffer.
func (e *Encoder) init(dst []byte, header Header, commandID uint32) ([]byte, error) {
	if header.CommandID != commandID {
		return nil, fmt.Errorf("%w: command 0x%08X, expected 0x%08X", ErrMalformedHeader, header.CommandID, commandID)
	}
	if !e.v.SupportsCommand(commandID) {
		return nil, fmt.Errorf("%w: command 0x%08X for version 0x%02X", ErrUnsupportedVersion, commandID, e.v)
	}

	e.putHeader(dst, header)

	return dst[HeaderLength:], nil
}

// putOptionalParameters writes optional parameters into dst.
func (e *Encoder) putOptionalParameters(dst []byte, params OptionalParameters) {
	for _, p := range params {
		dst = e.putUint16(dst, p.Tag)
		dst = e.putUint16(dst, uint16(len(p.Value)))
		dst = e.putBytes(dst, p.Value)
	}
}

// EncodeHeader writes an SMPP PDU header into dst, which must hold HeaderLength bytes.
func (e *Encoder) EncodeHeader(dst []byte, header Header) {
	e.putHeader(dst, header)
}

// EncodeGenericNack encodes a generic_nack PDU into dst, which must hold the complete frame.
func (e *Encoder) EncodeGenericNack(dst []byte, pdu *GenericNackPDU) error {
	dst, err := e.init(dst, pdu.Header, GenericNack)
	if err != nil {
		return err
	}

	e.putOptionalParameters(dst, pdu.Body.OptionalParameters)

	return nil
}

// EncodeBindReceiver encodes a bind_receiver PDU into dst, which must hold the complete frame.
func (e *Encoder) EncodeBindReceiver(dst []byte, pdu *BindReceiverPDU) error {
	dst, err := e.init(dst, pdu.Header, BindReceiver)
	if err != nil {
		return err
	}

	dst = e.putString(dst, pdu.Body.SystemID)
	dst = e.putString(dst, pdu.Body.Password)
	dst = e.putString(dst, pdu.Body.SystemType)
	dst = e.putByte(dst, pdu.Body.InterfaceVersion)
	dst = e.putByte(dst, pdu.Body.AddrTon)
	dst = e.putByte(dst, pdu.Body.AddrNpi)
	dst = e.putString(dst, pdu.Body.AddressRange)

	e.putOptionalParameters(dst, pdu.Body.OptionalParameters)

	return nil
}

// EncodeBindReceiverResp encodes a bind_receiver_resp PDU into dst, which must hold the complete frame.
func (e *Encoder) EncodeBindReceiverResp(dst []byte, pdu *BindReceiverRespPDU) error {
	dst, err := e.init(dst, pdu.Header, BindReceiverResp)
	if err != nil {
		return err
	}

	if !pdu.Header.IsErrorResponse() {
		dst = e.putString(dst, pdu.Body.SystemID)
	}

	e.putOptionalParameters(dst, pdu.Body.OptionalParameters)

	return nil
}

// EncodeBindTransmitter encodes a bind_transmitter PDU into dst, which must hold the complete frame.
func (e *Encoder) EncodeBindTransmitter(dst []byte, pdu *BindTransmitterPDU) error {
	dst, err := e.init(dst, pdu.Header, BindTransmitter)
	if err != nil {
		return err
	}

	dst = e.putString(dst, pdu.Body.SystemID)
	dst = e.putString(dst, pdu.Body.Password)
	dst = e.putString(dst, pdu.Body.SystemType)
	dst = e.putByte(dst, pdu.Body.InterfaceVersion)
	dst = e.putByte(dst, pdu.Body.AddrTon)
	dst = e.putByte(dst, pdu.Body.AddrNpi)
	dst = e.putString(dst, pdu.Body.AddressRange)

	e.putOptionalParameters(dst, pdu.Body.OptionalParameters)

	return nil
}

// EncodeBindTransmitterResp encodes a bind_transmitter_resp PDU into dst, which must hold the complete frame.
func (e *Encoder) EncodeBindTransmitterResp(dst []byte, pdu *BindTransmitterRespPDU) error {
	dst, err := e.init(dst, pdu.Header, BindTransmitterResp)
	if err != nil {
		return err
	}

	if !pdu.Header.IsErrorResponse() {
		dst = e.putString(dst, pdu.Body.SystemID)
	}

	e.putOptionalParameters(dst, pdu.Body.OptionalParameters)

	return nil
}

// EncodeQuerySm encodes a query_sm PDU into dst, which must hold the complete frame.
func (e *Encoder) EncodeQuerySm(dst []byte, pdu *QuerySmPDU) error {
	dst, err := e.init(dst, pdu.Header, QuerySm)
	if err != nil {
		return err
	}

	dst = e.putString(dst, pdu.Body.MessageID)
	dst = e.putByte(dst, pdu.Body.SourceAddrTon)
	dst = e.putByte(dst, pdu.Body.SourceAddrNpi)
	dst = e.putString(dst, pdu.Body.SourceAddr)

	e.putOptionalParameters(dst, pdu.Body.OptionalParameters)

	return nil
}

// EncodeQuerySmResp encodes a query_sm_resp PDU into dst, which must hold the complete frame.
func (e *Encoder) EncodeQuerySmResp(dst []byte, pdu *QuerySmRespPDU) error {
	dst, err := e.init(dst, pdu.Header, QuerySmResp)
	if err != nil {
		return err
	}

	if !pdu.Header.IsErrorResponse() {
		dst = e.putString(dst, pdu.Body.MessageID)
		dst = e.putString(dst, pdu.Body.FinalDate)
		dst = e.putByte(dst, pdu.Body.MessageState)
		dst = e.putByte(dst, pdu.Body.ErrorCode)
	}

	e.putOptionalParameters(dst, pdu.Body.OptionalParameters)

	return nil
}

// EncodeSubmitSm encodes a submit_sm PDU into dst, which must hold the complete frame.
func (e *Encoder) EncodeSubmitSm(dst []byte, pdu *SubmitSmPDU) error {
	dst, err := e.init(dst, pdu.Header, SubmitSm)
	if err != nil {
		return err
	}

	dst = e.putString(dst, pdu.Body.ServiceType)
	dst = e.putByte(dst, pdu.Body.SourceAddrTon)
	dst = e.putByte(dst, pdu.Body.SourceAddrNpi)
	dst = e.putString(dst, pdu.Body.SourceAddr)
	dst = e.putByte(dst, pdu.Body.DestAddrTon)
	dst = e.putByte(dst, pdu.Body.DestAddrNpi)
	dst = e.putString(dst, pdu.Body.DestinationAddr)
	dst = e.putByte(dst, pdu.Body.EsmClass)
	dst = e.putByte(dst, pdu.Body.ProtocolID)
	dst = e.putByte(dst, pdu.Body.PriorityFlag)
	dst = e.putString(dst, pdu.Body.ScheduleDeliveryTime)
	dst = e.putString(dst, pdu.Body.ValidityPeriod)
	dst = e.putByte(dst, pdu.Body.RegisteredDelivery)
	dst = e.putByte(dst, pdu.Body.ReplaceIfPresentFlag)
	dst = e.putByte(dst, pdu.Body.DataCoding)
	dst = e.putByte(dst, pdu.Body.SmDefaultMsgID)
	dst = e.putByte(dst, uint8(len(pdu.Body.ShortMessage)))
	dst = e.putBytes(dst, pdu.Body.ShortMessage)

	e.putOptionalParameters(dst, pdu.Body.OptionalParameters)

	return nil
}

// EncodeSubmitSmResp encodes a submit_sm_resp PDU into dst, which must hold the complete frame.
func (e *Encoder) EncodeSubmitSmResp(dst []byte, pdu *SubmitSmRespPDU) error {
	dst, err := e.init(dst, pdu.Header, SubmitSmResp)
	if err != nil {
		return err
	}

	if !pdu.Header.IsErrorResponse() {
		dst = e.putString(dst, pdu.Body.MessageID)
	}

	e.putOptionalParameters(dst, pdu.Body.OptionalParameters)

	return nil
}

// EncodeDeliverSm encodes a deliver_sm PDU into dst, which must hold the complete frame.
func (e *Encoder) EncodeDeliverSm(dst []byte, pdu *DeliverSmPDU) error {
	dst, err := e.init(dst, pdu.Header, DeliverSm)
	if err != nil {
		return err
	}

	dst = e.putString(dst, pdu.Body.ServiceType)
	dst = e.putByte(dst, pdu.Body.SourceAddrTon)
	dst = e.putByte(dst, pdu.Body.SourceAddrNpi)
	dst = e.putString(dst, pdu.Body.SourceAddr)
	dst = e.putByte(dst, pdu.Body.DestAddrTon)
	dst = e.putByte(dst, pdu.Body.DestAddrNpi)
	dst = e.putString(dst, pdu.Body.DestinationAddr)
	dst = e.putByte(dst, pdu.Body.EsmClass)
	dst = e.putByte(dst, pdu.Body.ProtocolID)
	dst = e.putByte(dst, pdu.Body.PriorityFlag)
	dst = e.putString(dst, pdu.Body.ScheduleDeliveryTime)
	dst = e.putString(dst, pdu.Body.ValidityPeriod)
	dst = e.putByte(dst, pdu.Body.RegisteredDelivery)
	dst = e.putByte(dst, pdu.Body.ReplaceIfPresentFlag)
	dst = e.putByte(dst, pdu.Body.DataCoding)
	dst = e.putByte(dst, pdu.Body.SmDefaultMsgID)
	dst = e.putByte(dst, uint8(len(pdu.Body.ShortMessage)))
	dst = e.putBytes(dst, pdu.Body.ShortMessage)

	e.putOptionalParameters(dst, pdu.Body.OptionalParameters)

	return nil
}

// EncodeDeliverSmResp encodes a deliver_sm_resp PDU into dst, which must hold the complete frame.
func (e *Encoder) EncodeDeliverSmResp(dst []byte, pdu *DeliverSmRespPDU) error {
	dst, err := e.init(dst, pdu.Header, DeliverSmResp)
	if err != nil {
		return err
	}

	if !pdu.Header.IsErrorResponse() {
		dst = e.putString(dst, pdu.Body.MessageID)
	}

	e.putOptionalParameters(dst, pdu.Body.OptionalParameters)

	return nil
}

// EncodeUnbind encodes a unbind PDU into dst, which must hold the complete frame.
func (e *Encoder) EncodeUnbind(dst []byte, pdu *UnbindPDU) error {
	dst, err := e.init(dst, pdu.Header, Unbind)
	if err != nil {
		return err
	}

	e.putOptionalParameters(dst, pdu.Body.OptionalParameters)

	return nil
}

// EncodeUnbindResp encodes a unbind_resp PDU into dst, which must hold the complete frame.
func (e *Encoder) EncodeUnbindResp(dst []byte, pdu *UnbindRespPDU) error {
	dst, err := e.init(dst, pdu.Header, UnbindResp)
	if err != nil {
		return err
	}

	e.putOptionalParameters(dst, pdu.Body.OptionalParameters)

	return nil
}

// EncodeReplaceSm encodes a replace_sm PDU into dst, which must hold the complete frame.
func (e *Encoder) EncodeReplaceSm(dst []byte, pdu *ReplaceSmPDU) error {
	dst, err := e.init(dst, pdu.Header, ReplaceSm)
	if err != nil {
		return err
	}

	dst = e.putString(dst, pdu.Body.MessageID)
	dst = e.putByte(dst, pdu.Body.SourceAddrTon)
	dst = e.putByte(dst, pdu.Body.SourceAddrNpi)
	dst = e.putString(dst, pdu.Body.SourceAddr)
	dst = e.putString(dst, pdu.Body.ScheduleDeliveryTime)
	dst = e.putString(dst, pdu.Body.ValidityPeriod)
	dst = e.putByte(dst, pdu.Body.RegisteredDelivery)
	dst = e.putByte(dst, pdu.Body.SmDefaultMsgID)
	dst = e.putByte(dst, uint8(len(pdu.Body.ShortMessage)))
	dst = e.putBytes(dst, pdu.Body.ShortMessage)

	e.putOptionalParameters(dst, pdu.Body.OptionalParameters)

	return nil
}

// EncodeReplaceSmResp encodes a replace_sm_resp PDU into dst, which must hold the complete frame.
func (e *Encoder) EncodeReplaceSmResp(dst []byte, pdu *ReplaceSmRespPDU) error {
	dst, err := e.init(dst, pdu.Header, ReplaceSmResp)
	if err != nil {
		return err
	}

	e.putOptionalParameters(dst, pdu.Body.OptionalParameters)

	return nil
}

// EncodeCancelSm encodes a cancel_sm PDU into dst, which must hold the complete frame.
func (e *Encoder) EncodeCancelSm(dst []byte, pdu *CancelSmPDU) error {
	dst, err := e.init(dst, pdu.Header, CancelSm)
	if err != nil {
		return err
	}

	dst = e.putString(dst, pdu.Body.ServiceType)
	dst = e.putString(dst, pdu.Body.MessageID)
	dst = e.putByte(dst, pdu.Body.SourceAddrTon)
	dst = e.putByte(dst, pdu.Body.SourceAddrNpi)
	dst = e.putString(dst, pdu.Body.SourceAddr)
	dst = e.putByte(dst, pdu.Body.DestAddrTon)
	dst = e.putByte(dst, pdu.Body.DestAddrNpi)
	dst = e.putString(dst, pdu.Body.DestinationAddr)

	e.putOptionalParameters(dst, pdu.Body.OptionalParameters)

	return nil
}

// EncodeCancelSmResp encodes a cancel_sm_resp PDU into dst, which must hold the complete frame.
func (e *Encoder) EncodeCancelSmResp(dst []byte, pdu *CancelSmRespPDU) error {
	dst, err := e.init(dst, pdu.Header, CancelSmResp)
	if err != nil {
		return err
	}

	e.putOptionalParameters(dst, pdu.Body.OptionalParameters)

	return nil
}

// EncodeBindTransceiver encodes a bind_transceiver PDU into dst, which must hold the complete frame.
func (e *Encoder) EncodeBindTransceiver(dst []byte, pdu *BindTransceiverPDU) error {
	dst, err := e.init(dst, pdu.Header, BindTransceiver)
	if err != nil {
		return err
	}

	dst = e.putString(dst, pdu.Body.SystemID)
	dst = e.putString(dst, pdu.Body.Password)
	dst = e.putString(dst, pdu.Body.SystemType)
	dst = e.putByte(dst, pdu.Body.InterfaceVersion)
	dst = e.putByte(dst, pdu.Body.AddrTon)
	dst = e.putByte(dst, pdu.Body.AddrNpi)
	dst = e.putString(dst, pdu.Body.AddressRange)

	e.putOptionalParameters(dst, pdu.Body.OptionalParameters)

	return nil
}

// EncodeBindTransceiverResp encodes a bind_transceiver_resp PDU into dst, which must hold the complete frame.
func (e *Encoder) EncodeBindTransceiverResp(dst []byte, pdu *BindTransceiverRespPDU) error {
	dst, err := e.init(dst, pdu.Header, BindTransceiverResp)
	if err != nil {
		return err
	}

	if !pdu.Header.IsErrorResponse() {
		dst = e.putString(dst, pdu.Body.SystemID)
	}

	e.putOptionalParameters(dst, pdu.Body.OptionalParameters)

	return nil
}

// EncodeOutbind encodes a outbind PDU into dst, which must hold the complete frame.
func (e *Encoder) EncodeOutbind(dst []byte, pdu *OutbindPDU) error {
	dst, err := e.init(dst, pdu.Header, Outbind)
	if err != nil {
		return err
	}

	dst = e.putString(dst, pdu.Body.SystemID)
	dst = e.putString(dst, pdu.Body.Password)

	e.putOptionalParameters(dst, pdu.Body.OptionalParameters)

	return nil
}

// EncodeEnquireLink encodes a enquire_link PDU into dst, which must hold the complete frame.
func (e *Encoder) EncodeEnquireLink(dst []byte, pdu *EnquireLinkPDU) error {
	dst, err := e.init(dst, pdu.Header, EnquireLink)
	if err != nil {
		return err
	}

	e.putOptionalParameters(dst, pdu.Body.OptionalParameters)

	return nil
}

// EncodeEnquireLinkResp encodes a enquire_link_resp PDU into dst, which must hold the complete frame.
func (e *Encoder) EncodeEnquireLinkResp(dst []byte, pdu *EnquireLinkRespPDU) error {
	dst, err := e.init(dst, pdu.Header, EnquireLinkResp)
	if err != nil {
		return err
	}

	e.putOptionalParameters(dst, pdu.Body.OptionalParameters)

	return nil
}

// EncodeSubmitMulti encodes a submit_multi PDU into dst, which must hold the complete frame.
func (e *Encoder) EncodeSubmitMulti(dst []byte, pdu *SubmitMultiPDU) error {
	dst, err := e.init(dst, pdu.Header, SubmitMulti)
	if err != nil {
		return err
	}

	dst = e.putString(dst, pdu.Body.ServiceType)
	dst = e.putByte(dst, pdu.Body.SourceAddrTon)
	dst = e.putByte(dst, pdu.Body.SourceAddrNpi)
	dst = e.putString(dst, pdu.Body.SourceAddr)
	dst = e.putByte(dst, uint8(len(pdu.Body.DestAddresses)))

	for _, d := range pdu.Body.DestAddresses {
		dst = e.putByte(dst, d.DestFlag)

		switch d.DestFlag {
		case DestFlagSme:
			dst = e.putByte(dst, d.DestAddrTon)
			dst = e.putByte(dst, d.DestAddrNpi)
			dst = e.putString(dst, d.DestinationAddr)
		case DestFlagDistList:
			dst = e.putString(dst, d.DlName)
		default:
			return fmt.Errorf("smpp: unexpected dest_flag %d", d.DestFlag)
		}
	}

	dst = e.putByte(dst, pdu.Body.EsmClass)
	dst = e.putByte(dst, pdu.Body.ProtocolID)
	dst = e.putByte(dst, pdu.Body.PriorityFlag)
	dst = e.putString(dst, pdu.Body.ScheduleDeliveryTime)
	dst = e.putString(dst, pdu.Body.ValidityPeriod)
	dst = e.putByte(dst, pdu.Body.RegisteredDelivery)
	dst = e.putByte(dst, pdu.Body.ReplaceIfPresentFlag)
	dst = e.putByte(dst, pdu.Body.DataCoding)
	dst = e.putByte(dst, pdu.Body.SmDefaultMsgID)
	dst = e.putByte(dst, uint8(len(pdu.Body.ShortMessage)))
	dst = e.putBytes(dst, pdu.Body.ShortMessage)

	e.putOptionalParameters(dst, pdu.Body.OptionalParameters)

	return nil
}

// EncodeSubmitMultiResp encodes a submit_multi_resp PDU into dst, which must hold the complete frame.
func (e *Encoder) EncodeSubmitMultiResp(dst []byte, pdu *SubmitMultiRespPDU) error {
	dst, err := e.init(dst, pdu.Header, SubmitMultiResp)
	if err != nil {
		return err
	}

	if !pdu.Header.IsErrorResponse() {
		dst = e.putString(dst, pdu.Body.MessageID)
		dst = e.putByte(dst, uint8(len(pdu.Body.UnsuccessSmes)))

		for _, u := range pdu.Body.UnsuccessSmes {
			dst = e.putByte(dst, u.DestAddrTon)
			dst = e.putByte(dst, u.DestAddrNpi)
			dst = e.putString(dst, u.DestinationAddr)
			dst = e.putUint32(dst, u.ErrorStatusCode)
		}
	}

	e.putOptionalParameters(dst, pdu.Body.OptionalParameters)

	return nil
}

// EncodeAlertNotification encodes a alert_notification PDU into dst, which must hold the complete frame.
func (e *Encoder) EncodeAlertNotification(dst []byte, pdu *AlertNotificationPDU) error {
	dst, err := e.init(dst, pdu.Header, AlertNotification)
	if err != nil {
		return err
	}

	dst = e.putByte(dst, pdu.Body.SourceAddrTon)
	dst = e.putByte(dst, pdu.Body.SourceAddrNpi)
	dst = e.putString(dst, pdu.Body.SourceAddr)
	dst = e.putByte(dst, pdu.Body.EsmeAddrTon)
	dst = e.putByte(dst, pdu.Body.EsmeAddrNpi)
	dst = e.putString(dst, pdu.Body.EsmeAddr)

	e.putOptionalParameters(dst, pdu.Body.OptionalParameters)

	return nil
}

// EncodeDataSm encodes a data_sm PDU into dst, which must hold the complete frame.
func (e *Encoder) EncodeDataSm(dst []byte, pdu *DataSmPDU) error {
	dst, err := e.init(dst, pdu.Header, DataSm)
	if err != nil {
		return err
	}

	dst = e.putString(dst, pdu.Body.ServiceType)
	dst = e.putByte(dst, pdu.Body.SourceAddrTon)
	dst = e.putByte(dst, pdu.Body.SourceAddrNpi)
	dst = e.putString(dst, pdu.Body.SourceAddr)
	dst = e.putByte(dst, pdu.Body.DestAddrTon)
	dst = e.putByte(dst, pdu.Body.DestAddrNpi)
	dst = e.putString(dst, pdu.Body.DestinationAddr)
	dst = e.putByte(dst, pdu.Body.EsmClass)
	dst = e.putByte(dst, pdu.Body.RegisteredDelivery)
	dst = e.putByte(dst, pdu.Body.DataCoding)

	e.putOptionalParameters(dst, pdu.Body.OptionalParameters)

	return nil
}

// EncodeDataSmResp encodes a data_sm_resp PDU into dst, which must hold the complete frame.
func (e *Encoder) EncodeDataSmResp(dst []byte, pdu *DataSmRespPDU) error {
	dst, err := e.init(dst, pdu.Header, DataSmResp)
	if err != nil {
		return err
	}

	if !pdu.Header.IsErrorResponse() {
		dst = e.putString(dst, pdu.Body.MessageID)
	}

	e.putOptionalParameters(dst, pdu.Body.OptionalParameters)

	return nil
}

// EncodeBroadcastSm encodes a broadcast_sm PDU into dst, which must hold the complete frame.
func (e *Encoder) EncodeBroadcastSm(dst []byte, pdu *BroadcastSmPDU) error {
	dst, err := e.init(dst, pdu.Header, BroadcastSm)
	if err != nil {
		return err
	}

	dst = e.putString(dst, pdu.Body.ServiceType)
	dst = e.putByte(dst, pdu.Body.SourceAddrTon)
	dst = e.putByte(dst, pdu.Body.SourceAddrNpi)
	dst = e.putString(dst, pdu.Body.SourceAddr)
	dst = e.putString(dst, pdu.Body.MessageID)
	dst = e.putByte(dst, pdu.Body.PriorityFlag)
	dst = e.putString(dst, pdu.Body.ScheduleDeliveryTime)
	dst = e.putString(dst, pdu.Body.ValidityPeriod)
	dst = e.putByte(dst, pdu.Body.ReplaceIfPresentFlag)
	dst = e.putByte(dst, pdu.Body.DataCoding)
	dst = e.putByte(dst, pdu.Body.SmDefaultMsgID)

	e.putOptionalParameters(dst, pdu.Body.OptionalParameters)

	return nil
}

// EncodeBroadcastSmResp encodes a broadcast_sm_resp PDU into dst, which must hold the complete frame.
func (e *Encoder) EncodeBroadcastSmResp(dst []byte, pdu *BroadcastSmRespPDU) error {
	dst, err := e.init(dst, pdu.Header, BroadcastSmResp)
	if err != nil {
		return err
	}

	if !pdu.Header.IsErrorResponse() {
		dst = e.putString(dst, pdu.Body.MessageID)
	}

	e.putOptionalParameters(dst, pdu.Body.OptionalParameters)

	return nil
}

// EncodeQueryBroadcastSm encodes a query_broadcast_sm PDU into dst, which must hold the complete frame.
func (e *Encoder) EncodeQueryBroadcastSm(dst []byte, pdu *QueryBroadcastSmPDU) error {
	dst, err := e.init(dst, pdu.Header, QueryBroadcastSm)
	if err != nil {
		return err
	}

	dst = e.putString(dst, pdu.Body.MessageID)
	dst = e.putByte(dst, pdu.Body.SourceAddrTon)
	dst = e.putByte(dst, pdu.Body.SourceAddrNpi)
	dst = e.putString(dst, pdu.Body.SourceAddr)

	e.putOptionalParameters(dst, pdu.Body.OptionalParameters)

	return nil
}

// EncodeQueryBroadcastSmResp encodes a query_broadcast_sm_resp PDU into dst, which must hold the complete frame.
func (e *Encoder) EncodeQueryBroadcastSmResp(dst []byte, pdu *QueryBroadcastSmRespPDU) error {
	dst, err := e.init(dst, pdu.Header, QueryBroadcastSmResp)
	if err != nil {
		return err
	}

	if !pdu.Header.IsErrorResponse() {
		dst = e.putString(dst, pdu.Body.MessageID)
	}

	e.putOptionalParameters(dst, pdu.Body.OptionalParameters)

	return nil
}

// EncodeCancelBroadcastSm encodes a cancel_broadcast_sm PDU into dst, which must hold the complete frame.
func (e *Encoder) EncodeCancelBroadcastSm(dst []byte, pdu *CancelBroadcastSmPDU) error {
	dst, err := e.init(dst, pdu.Header, CancelBroadcastSm)
	if err != nil {
		return err
	}

	dst = e.putString(dst, pdu.Body.ServiceType)
	dst = e.putString(dst, pdu.Body.MessageID)
	dst = e.putByte(dst, pdu.Body.SourceAddrTon)
	dst = e.putByte(dst, pdu.Body.SourceAddrNpi)
	dst = e.putString(dst, pdu.Body.SourceAddr)

	e.putOptionalParameters(dst, pdu.Body.OptionalParameters)

	return nil
}

// EncodeCancelBroadcastSmResp encodes a cancel_broadcast_sm_resp PDU into dst, which must hold the complete frame.
func (e *Encoder) EncodeCancelBroadcastSmResp(dst []byte, pdu *CancelBroadcastSmRespPDU) error {
	dst, err := e.init(dst, pdu.Header, CancelBroadcastSmResp)
	if err != nil {
		return err
	}

	e.putOptionalParameters(dst, pdu.Body.OptionalParameters)

	return nil
}
