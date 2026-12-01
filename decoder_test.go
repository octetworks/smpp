package smpp

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"
)

func testPDUHeader(pdu any) Header {
	switch pdu := pdu.(type) {
	case *GenericNackPDU:
		return pdu.Header
	case *BindReceiverPDU:
		return pdu.Header
	case *BindReceiverRespPDU:
		return pdu.Header
	case *BindTransmitterPDU:
		return pdu.Header
	case *BindTransmitterRespPDU:
		return pdu.Header
	case *QuerySmPDU:
		return pdu.Header
	case *QuerySmRespPDU:
		return pdu.Header
	case *SubmitSmPDU:
		return pdu.Header
	case *SubmitSmRespPDU:
		return pdu.Header
	case *DeliverSmPDU:
		return pdu.Header
	case *DeliverSmRespPDU:
		return pdu.Header
	case *UnbindPDU:
		return pdu.Header
	case *UnbindRespPDU:
		return pdu.Header
	case *ReplaceSmPDU:
		return pdu.Header
	case *ReplaceSmRespPDU:
		return pdu.Header
	case *CancelSmPDU:
		return pdu.Header
	case *CancelSmRespPDU:
		return pdu.Header
	case *BindTransceiverPDU:
		return pdu.Header
	case *BindTransceiverRespPDU:
		return pdu.Header
	case *OutbindPDU:
		return pdu.Header
	case *EnquireLinkPDU:
		return pdu.Header
	case *EnquireLinkRespPDU:
		return pdu.Header
	case *SubmitMultiPDU:
		return pdu.Header
	case *SubmitMultiRespPDU:
		return pdu.Header
	case *AlertNotificationPDU:
		return pdu.Header
	case *DataSmPDU:
		return pdu.Header
	case *DataSmRespPDU:
		return pdu.Header
	case *BroadcastSmPDU:
		return pdu.Header
	case *BroadcastSmRespPDU:
		return pdu.Header
	case *QueryBroadcastSmPDU:
		return pdu.Header
	case *QueryBroadcastSmRespPDU:
		return pdu.Header
	case *CancelBroadcastSmPDU:
		return pdu.Header
	case *CancelBroadcastSmRespPDU:
		return pdu.Header
	}

	return Header{}
}
func testPDUBody(pdu any) any {
	switch pdu := pdu.(type) {
	case *GenericNackPDU:
		return &pdu.Body
	case *BindReceiverPDU:
		return &pdu.Body
	case *BindReceiverRespPDU:
		return &pdu.Body
	case *BindTransmitterPDU:
		return &pdu.Body
	case *BindTransmitterRespPDU:
		return &pdu.Body
	case *QuerySmPDU:
		return &pdu.Body
	case *QuerySmRespPDU:
		return &pdu.Body
	case *SubmitSmPDU:
		return &pdu.Body
	case *SubmitSmRespPDU:
		return &pdu.Body
	case *DeliverSmPDU:
		return &pdu.Body
	case *DeliverSmRespPDU:
		return &pdu.Body
	case *UnbindPDU:
		return &pdu.Body
	case *UnbindRespPDU:
		return &pdu.Body
	case *ReplaceSmPDU:
		return &pdu.Body
	case *ReplaceSmRespPDU:
		return &pdu.Body
	case *CancelSmPDU:
		return &pdu.Body
	case *CancelSmRespPDU:
		return &pdu.Body
	case *BindTransceiverPDU:
		return &pdu.Body
	case *BindTransceiverRespPDU:
		return &pdu.Body
	case *OutbindPDU:
		return &pdu.Body
	case *EnquireLinkPDU:
		return &pdu.Body
	case *EnquireLinkRespPDU:
		return &pdu.Body
	case *SubmitMultiPDU:
		return &pdu.Body
	case *SubmitMultiRespPDU:
		return &pdu.Body
	case *AlertNotificationPDU:
		return &pdu.Body
	case *DataSmPDU:
		return &pdu.Body
	case *DataSmRespPDU:
		return &pdu.Body
	case *BroadcastSmPDU:
		return &pdu.Body
	case *BroadcastSmRespPDU:
		return &pdu.Body
	case *QueryBroadcastSmPDU:
		return &pdu.Body
	case *QueryBroadcastSmRespPDU:
		return &pdu.Body
	case *CancelBroadcastSmPDU:
		return &pdu.Body
	case *CancelBroadcastSmRespPDU:
		return &pdu.Body
	}

	return nil
}
func testOptionalParameters(body any) *OptionalParameters {
	switch body := body.(type) {
	case *GenericNackBody:
		return &body.OptionalParameters
	case *BindReceiverBody:
		return &body.OptionalParameters
	case *BindReceiverRespBody:
		return &body.OptionalParameters
	case *BindTransmitterBody:
		return &body.OptionalParameters
	case *BindTransmitterRespBody:
		return &body.OptionalParameters
	case *QuerySmBody:
		return &body.OptionalParameters
	case *QuerySmRespBody:
		return &body.OptionalParameters
	case *SubmitSmBody:
		return &body.OptionalParameters
	case *SubmitSmRespBody:
		return &body.OptionalParameters
	case *DeliverSmBody:
		return &body.OptionalParameters
	case *DeliverSmRespBody:
		return &body.OptionalParameters
	case *UnbindBody:
		return &body.OptionalParameters
	case *UnbindRespBody:
		return &body.OptionalParameters
	case *ReplaceSmBody:
		return &body.OptionalParameters
	case *ReplaceSmRespBody:
		return &body.OptionalParameters
	case *CancelSmBody:
		return &body.OptionalParameters
	case *CancelSmRespBody:
		return &body.OptionalParameters
	case *BindTransceiverBody:
		return &body.OptionalParameters
	case *BindTransceiverRespBody:
		return &body.OptionalParameters
	case *OutbindBody:
		return &body.OptionalParameters
	case *EnquireLinkBody:
		return &body.OptionalParameters
	case *EnquireLinkRespBody:
		return &body.OptionalParameters
	case *SubmitMultiBody:
		return &body.OptionalParameters
	case *SubmitMultiRespBody:
		return &body.OptionalParameters
	case *AlertNotificationBody:
		return &body.OptionalParameters
	case *DataSmBody:
		return &body.OptionalParameters
	case *DataSmRespBody:
		return &body.OptionalParameters
	case *BroadcastSmBody:
		return &body.OptionalParameters
	case *BroadcastSmRespBody:
		return &body.OptionalParameters
	case *QueryBroadcastSmBody:
		return &body.OptionalParameters
	case *QueryBroadcastSmRespBody:
		return &body.OptionalParameters
	case *CancelBroadcastSmBody:
		return &body.OptionalParameters
	case *CancelBroadcastSmRespBody:
		return &body.OptionalParameters
	}

	return nil
}
func decodeFrame(t *testing.T, decoder *Decoder, src []byte) (Header, any, error) {
	t.Helper()

	var header Header
	if err := decoder.DecodeHeader(&header, src); err != nil {
		return header, nil, err
	}

	switch header.CommandID {
	case GenericNack:
		var pdu GenericNackPDU
		err := decoder.DecodeGenericNack(&pdu, header, src)
		return header, &pdu.Body, err
	case BindReceiver:
		var pdu BindReceiverPDU
		err := decoder.DecodeBindReceiver(&pdu, header, src)
		return header, &pdu.Body, err
	case BindReceiverResp:
		var pdu BindReceiverRespPDU
		err := decoder.DecodeBindReceiverResp(&pdu, header, src)
		return header, &pdu.Body, err
	case BindTransmitter:
		var pdu BindTransmitterPDU
		err := decoder.DecodeBindTransmitter(&pdu, header, src)
		return header, &pdu.Body, err
	case BindTransmitterResp:
		var pdu BindTransmitterRespPDU
		err := decoder.DecodeBindTransmitterResp(&pdu, header, src)
		return header, &pdu.Body, err
	case QuerySm:
		var pdu QuerySmPDU
		err := decoder.DecodeQuerySm(&pdu, header, src)
		return header, &pdu.Body, err
	case QuerySmResp:
		var pdu QuerySmRespPDU
		err := decoder.DecodeQuerySmResp(&pdu, header, src)
		return header, &pdu.Body, err
	case SubmitSm:
		var pdu SubmitSmPDU
		err := decoder.DecodeSubmitSm(&pdu, header, src)
		return header, &pdu.Body, err
	case SubmitSmResp:
		var pdu SubmitSmRespPDU
		err := decoder.DecodeSubmitSmResp(&pdu, header, src)
		return header, &pdu.Body, err
	case DeliverSm:
		var pdu DeliverSmPDU
		err := decoder.DecodeDeliverSm(&pdu, header, src)
		return header, &pdu.Body, err
	case DeliverSmResp:
		var pdu DeliverSmRespPDU
		err := decoder.DecodeDeliverSmResp(&pdu, header, src)
		return header, &pdu.Body, err
	case Unbind:
		var pdu UnbindPDU
		err := decoder.DecodeUnbind(&pdu, header, src)
		return header, &pdu.Body, err
	case UnbindResp:
		var pdu UnbindRespPDU
		err := decoder.DecodeUnbindResp(&pdu, header, src)
		return header, &pdu.Body, err
	case ReplaceSm:
		var pdu ReplaceSmPDU
		err := decoder.DecodeReplaceSm(&pdu, header, src)
		return header, &pdu.Body, err
	case ReplaceSmResp:
		var pdu ReplaceSmRespPDU
		err := decoder.DecodeReplaceSmResp(&pdu, header, src)
		return header, &pdu.Body, err
	case CancelSm:
		var pdu CancelSmPDU
		err := decoder.DecodeCancelSm(&pdu, header, src)
		return header, &pdu.Body, err
	case CancelSmResp:
		var pdu CancelSmRespPDU
		err := decoder.DecodeCancelSmResp(&pdu, header, src)
		return header, &pdu.Body, err
	case BindTransceiver:
		var pdu BindTransceiverPDU
		err := decoder.DecodeBindTransceiver(&pdu, header, src)
		return header, &pdu.Body, err
	case BindTransceiverResp:
		var pdu BindTransceiverRespPDU
		err := decoder.DecodeBindTransceiverResp(&pdu, header, src)
		return header, &pdu.Body, err
	case Outbind:
		var pdu OutbindPDU
		err := decoder.DecodeOutbind(&pdu, header, src)
		return header, &pdu.Body, err
	case EnquireLink:
		var pdu EnquireLinkPDU
		err := decoder.DecodeEnquireLink(&pdu, header, src)
		return header, &pdu.Body, err
	case EnquireLinkResp:
		var pdu EnquireLinkRespPDU
		err := decoder.DecodeEnquireLinkResp(&pdu, header, src)
		return header, &pdu.Body, err
	case SubmitMulti:
		var pdu SubmitMultiPDU
		err := decoder.DecodeSubmitMulti(&pdu, header, src)
		return header, &pdu.Body, err
	case SubmitMultiResp:
		var pdu SubmitMultiRespPDU
		err := decoder.DecodeSubmitMultiResp(&pdu, header, src)
		return header, &pdu.Body, err
	case AlertNotification:
		var pdu AlertNotificationPDU
		err := decoder.DecodeAlertNotification(&pdu, header, src)
		return header, &pdu.Body, err
	case DataSm:
		var pdu DataSmPDU
		err := decoder.DecodeDataSm(&pdu, header, src)
		return header, &pdu.Body, err
	case DataSmResp:
		var pdu DataSmRespPDU
		err := decoder.DecodeDataSmResp(&pdu, header, src)
		return header, &pdu.Body, err
	case BroadcastSm:
		var pdu BroadcastSmPDU
		err := decoder.DecodeBroadcastSm(&pdu, header, src)
		return header, &pdu.Body, err
	case BroadcastSmResp:
		var pdu BroadcastSmRespPDU
		err := decoder.DecodeBroadcastSmResp(&pdu, header, src)
		return header, &pdu.Body, err
	case QueryBroadcastSm:
		var pdu QueryBroadcastSmPDU
		err := decoder.DecodeQueryBroadcastSm(&pdu, header, src)
		return header, &pdu.Body, err
	case QueryBroadcastSmResp:
		var pdu QueryBroadcastSmRespPDU
		err := decoder.DecodeQueryBroadcastSmResp(&pdu, header, src)
		return header, &pdu.Body, err
	case CancelBroadcastSm:
		var pdu CancelBroadcastSmPDU
		err := decoder.DecodeCancelBroadcastSm(&pdu, header, src)
		return header, &pdu.Body, err
	case CancelBroadcastSmResp:
		var pdu CancelBroadcastSmRespPDU
		err := decoder.DecodeCancelBroadcastSmResp(&pdu, header, src)
		return header, &pdu.Body, err
	default:
		return header, nil, fmt.Errorf("%w: command 0x%08X", ErrUnsupportedVersion, header.CommandID)
	}
}

func encodeTestPDU(t testing.TB, encoder *Encoder, dst []byte, pdu any) error {
	t.Helper()

	switch pdu := pdu.(type) {
	case *GenericNackPDU:
		return encoder.EncodeGenericNack(dst, pdu)
	case *BindReceiverPDU:
		return encoder.EncodeBindReceiver(dst, pdu)
	case *BindReceiverRespPDU:
		return encoder.EncodeBindReceiverResp(dst, pdu)
	case *BindTransmitterPDU:
		return encoder.EncodeBindTransmitter(dst, pdu)
	case *BindTransmitterRespPDU:
		return encoder.EncodeBindTransmitterResp(dst, pdu)
	case *QuerySmPDU:
		return encoder.EncodeQuerySm(dst, pdu)
	case *QuerySmRespPDU:
		return encoder.EncodeQuerySmResp(dst, pdu)
	case *SubmitSmPDU:
		return encoder.EncodeSubmitSm(dst, pdu)
	case *SubmitSmRespPDU:
		return encoder.EncodeSubmitSmResp(dst, pdu)
	case *DeliverSmPDU:
		return encoder.EncodeDeliverSm(dst, pdu)
	case *DeliverSmRespPDU:
		return encoder.EncodeDeliverSmResp(dst, pdu)
	case *UnbindPDU:
		return encoder.EncodeUnbind(dst, pdu)
	case *UnbindRespPDU:
		return encoder.EncodeUnbindResp(dst, pdu)
	case *ReplaceSmPDU:
		return encoder.EncodeReplaceSm(dst, pdu)
	case *ReplaceSmRespPDU:
		return encoder.EncodeReplaceSmResp(dst, pdu)
	case *CancelSmPDU:
		return encoder.EncodeCancelSm(dst, pdu)
	case *CancelSmRespPDU:
		return encoder.EncodeCancelSmResp(dst, pdu)
	case *BindTransceiverPDU:
		return encoder.EncodeBindTransceiver(dst, pdu)
	case *BindTransceiverRespPDU:
		return encoder.EncodeBindTransceiverResp(dst, pdu)
	case *OutbindPDU:
		return encoder.EncodeOutbind(dst, pdu)
	case *EnquireLinkPDU:
		return encoder.EncodeEnquireLink(dst, pdu)
	case *EnquireLinkRespPDU:
		return encoder.EncodeEnquireLinkResp(dst, pdu)
	case *SubmitMultiPDU:
		return encoder.EncodeSubmitMulti(dst, pdu)
	case *SubmitMultiRespPDU:
		return encoder.EncodeSubmitMultiResp(dst, pdu)
	case *AlertNotificationPDU:
		return encoder.EncodeAlertNotification(dst, pdu)
	case *DataSmPDU:
		return encoder.EncodeDataSm(dst, pdu)
	case *DataSmRespPDU:
		return encoder.EncodeDataSmResp(dst, pdu)
	case *BroadcastSmPDU:
		return encoder.EncodeBroadcastSm(dst, pdu)
	case *BroadcastSmRespPDU:
		return encoder.EncodeBroadcastSmResp(dst, pdu)
	case *QueryBroadcastSmPDU:
		return encoder.EncodeQueryBroadcastSm(dst, pdu)
	case *QueryBroadcastSmRespPDU:
		return encoder.EncodeQueryBroadcastSmResp(dst, pdu)
	case *CancelBroadcastSmPDU:
		return encoder.EncodeCancelBroadcastSm(dst, pdu)
	case *CancelBroadcastSmRespPDU:
		return encoder.EncodeCancelBroadcastSmResp(dst, pdu)
	default:
		return fmt.Errorf("smpp: unsupported PDU %T", pdu)
	}
}

func newTestPDU(header Header, body any) any {
	switch body := body.(type) {
	case *GenericNackBody:
		return &GenericNackPDU{Header: header, Body: *body}
	case *BindReceiverBody:
		return &BindReceiverPDU{Header: header, Body: *body}
	case *BindReceiverRespBody:
		return &BindReceiverRespPDU{Header: header, Body: *body}
	case *BindTransmitterBody:
		return &BindTransmitterPDU{Header: header, Body: *body}
	case *BindTransmitterRespBody:
		return &BindTransmitterRespPDU{Header: header, Body: *body}
	case *QuerySmBody:
		return &QuerySmPDU{Header: header, Body: *body}
	case *QuerySmRespBody:
		return &QuerySmRespPDU{Header: header, Body: *body}
	case *SubmitSmBody:
		return &SubmitSmPDU{Header: header, Body: *body}
	case *SubmitSmRespBody:
		return &SubmitSmRespPDU{Header: header, Body: *body}
	case *DeliverSmBody:
		return &DeliverSmPDU{Header: header, Body: *body}
	case *DeliverSmRespBody:
		return &DeliverSmRespPDU{Header: header, Body: *body}
	case *UnbindBody:
		return &UnbindPDU{Header: header, Body: *body}
	case *UnbindRespBody:
		return &UnbindRespPDU{Header: header, Body: *body}
	case *ReplaceSmBody:
		return &ReplaceSmPDU{Header: header, Body: *body}
	case *ReplaceSmRespBody:
		return &ReplaceSmRespPDU{Header: header, Body: *body}
	case *CancelSmBody:
		return &CancelSmPDU{Header: header, Body: *body}
	case *CancelSmRespBody:
		return &CancelSmRespPDU{Header: header, Body: *body}
	case *BindTransceiverBody:
		return &BindTransceiverPDU{Header: header, Body: *body}
	case *BindTransceiverRespBody:
		return &BindTransceiverRespPDU{Header: header, Body: *body}
	case *OutbindBody:
		return &OutbindPDU{Header: header, Body: *body}
	case *EnquireLinkBody:
		return &EnquireLinkPDU{Header: header, Body: *body}
	case *EnquireLinkRespBody:
		return &EnquireLinkRespPDU{Header: header, Body: *body}
	case *SubmitMultiBody:
		return &SubmitMultiPDU{Header: header, Body: *body}
	case *SubmitMultiRespBody:
		return &SubmitMultiRespPDU{Header: header, Body: *body}
	case *AlertNotificationBody:
		return &AlertNotificationPDU{Header: header, Body: *body}
	case *DataSmBody:
		return &DataSmPDU{Header: header, Body: *body}
	case *DataSmRespBody:
		return &DataSmRespPDU{Header: header, Body: *body}
	case *BroadcastSmBody:
		return &BroadcastSmPDU{Header: header, Body: *body}
	case *BroadcastSmRespBody:
		return &BroadcastSmRespPDU{Header: header, Body: *body}
	case *QueryBroadcastSmBody:
		return &QueryBroadcastSmPDU{Header: header, Body: *body}
	case *QueryBroadcastSmRespBody:
		return &QueryBroadcastSmRespPDU{Header: header, Body: *body}
	case *CancelBroadcastSmBody:
		return &CancelBroadcastSmPDU{Header: header, Body: *body}
	case *CancelBroadcastSmRespBody:
		return &CancelBroadcastSmRespPDU{Header: header, Body: *body}
	}

	return nil
}
func encodeFrame(t *testing.T, version Version, header Header, body any) []byte {
	t.Helper()

	frame := make([]byte, int(header.CommandLength))
	require.NoError(t, encodeTestPDU(t, NewEncoder(version), frame, newTestPDU(header, body)))

	return frame
}

func TestDecodeGoldenQuerySm(t *testing.T) {
	wire, err := hex.DecodeString("0000001f00000003000000000000002a69640001023132330004240002aabb")
	require.NoError(t, err)
	decoder := NewDecoder(V34)
	var header Header
	require.NoError(t, decoder.DecodeHeader(&header, wire[:HeaderLength]))
	require.Equal(t, uint32(31), header.CommandLength)
	require.Equal(t, QuerySm, header.CommandID)
	require.Equal(t, uint32(0), header.CommandStatus)
	require.Equal(t, uint32(42), header.SequenceNumber)
	_, body, err := decodeFrame(t, decoder, wire)
	require.NoError(t, err)
	require.Equal(t, &QuerySmBody{
		MessageID: "id", SourceAddrTon: 1, SourceAddrNpi: 2, SourceAddr: "123",
		OptionalParameters: OptionalParameters{{Tag: MessagePayloadTLV, Length: 2, Value: []byte{0xaa, 0xbb}}},
	}, body)
}

func TestDecodeBorrowsInput(t *testing.T) {
	body := SubmitSmBody{
		SourceAddr:      "12345",
		DestinationAddr: "79991234567",
		ShortMessage:    []byte{0xfe, 0xfd, 0xfc},
	}
	body.OptionalParameters = OptionalParameters{{Tag: MessagePayloadTLV, Value: []byte{0xde, 0xad, 0xbe, 0xef}}}
	source := NewSubmitSmPDU(EsmeROK, 0, body)
	wire := make([]byte, int(source.Header.CommandLength))
	require.NoError(t, NewEncoder(V34).EncodeSubmitSm(wire, source))
	_, decodedBody, err := decodeFrame(t, NewDecoder(V34), wire)
	require.NoError(t, err)
	decoded := decodedBody.(*SubmitSmBody)
	require.Same(t, &wire[bytes.Index(wire, []byte(body.SourceAddr))], unsafe.StringData(decoded.SourceAddr))
	require.Same(t, &wire[bytes.Index(wire, []byte(body.DestinationAddr))], unsafe.StringData(decoded.DestinationAddr))
	require.Same(t, &wire[bytes.Index(wire, body.ShortMessage)], &decoded.ShortMessage[0])
	require.Same(t, &wire[bytes.Index(wire, body.OptionalParameters[0].Value)], &decoded.OptionalParameters[0].Value[0])
	require.Equal(t, len(decoded.ShortMessage), cap(decoded.ShortMessage))
	require.Equal(t, len(decoded.OptionalParameters[0].Value), cap(decoded.OptionalParameters[0].Value))
}

func TestDecodeTruncatedFrame(t *testing.T) {
	source := NewQuerySmPDU(EsmeROK, 0, QuerySmBody{MessageID: "id", SourceAddrTon: 1, SourceAddrNpi: 2, SourceAddr: "123"})
	wire := make([]byte, int(source.Header.CommandLength))
	require.NoError(t, NewEncoder(V34).EncodeQuerySm(wire, source))
	decoder := NewDecoder(V34)
	for n := range len(wire) {
		_, _, err := decodeFrame(t, decoder, wire[:n])
		require.ErrorIs(t, err, io.ErrUnexpectedEOF, "length %d", n)
		if n >= HeaderLength {
			truncated := bytes.Clone(wire[:n])
			binary.BigEndian.PutUint32(truncated[:4], uint32(n))
			_, _, err = decodeFrame(t, decoder, truncated)
			require.ErrorIs(t, err, io.ErrUnexpectedEOF, "body length %d", n-HeaderLength)
		}
	}
}

func TestDecodeIgnoresTrailingBytes(t *testing.T) {
	source := NewUnbindPDU(EsmeROK, 7, UnbindBody{})
	wire := make([]byte, int(source.Header.CommandLength))
	require.NoError(t, NewEncoder(V34).EncodeUnbind(wire, source))
	header, _, err := decodeFrame(t, NewDecoder(V34), append(wire, 0xff))
	require.NoError(t, err)
	require.Equal(t, uint32(HeaderLength), header.CommandLength)
}

func TestDecodeClearsReusedFields(t *testing.T) {
	decoder := NewDecoder(V34)
	var decoded SubmitSmPDU

	decode := func(pdu any) {
		t.Helper()

		wire := make([]byte, int(testPDUHeader(pdu).CommandLength))
		require.NoError(t, encodeTestPDU(t, NewEncoder(V34), wire, pdu))

		var header Header
		require.NoError(t, decoder.DecodeHeader(&header, wire))
		require.NoError(t, decoder.DecodeSubmitSm(&decoded, header, wire))
	}

	decode(NewSubmitSmPDU(EsmeROK, 1, SubmitSmBody{
		ServiceType:          "svc",
		SourceAddr:           "12345",
		ScheduleDeliveryTime: "240101000000000R",
		ShortMessage:         []byte("hello"),
	}))
	require.Equal(t, "svc", decoded.Body.ServiceType)

	decode(NewSubmitSmPDU(EsmeROK, 2, SubmitSmBody{}))
	require.Empty(t, decoded.Body.ServiceType)
	require.Empty(t, decoded.Body.SourceAddr)
	require.Empty(t, decoded.Body.ScheduleDeliveryTime)
	require.Empty(t, decoded.Body.ShortMessage)
	require.Equal(t, uint8(0), decoded.Body.SmLength)

	var resp SubmitSmRespPDU
	decodeResp := func(pdu any) {
		t.Helper()

		wire := make([]byte, int(testPDUHeader(pdu).CommandLength))
		require.NoError(t, encodeTestPDU(t, NewEncoder(V34), wire, pdu))

		var header Header
		require.NoError(t, decoder.DecodeHeader(&header, wire))
		require.NoError(t, decoder.DecodeSubmitSmResp(&resp, header, wire))
	}

	decodeResp(NewSubmitSmRespPDU(EsmeROK, 3, SubmitSmRespBody{MessageID: "id"}))
	require.Equal(t, "id", resp.Body.MessageID)

	decodeResp(NewSubmitSmRespPDU(EsmeRSysErr, 4, SubmitSmRespBody{MessageID: "ignored"}))
	require.Empty(t, resp.Body.MessageID)
}

func TestDecodeClearsStaleTLVReferences(t *testing.T) {
	decoder := NewDecoder(V34)
	var decoded SubmitSmPDU

	tlvs := func(count int) OptionalParameters {
		params := make(OptionalParameters, count)
		for i := range params {
			params[i] = OptionalParameter{Tag: uint16(i) + 1, Value: []byte{byte(i)}}
		}

		return params
	}
	frame := func(params OptionalParameters) (Header, []byte) {
		t.Helper()

		source := NewSubmitSmPDU(EsmeROK, 1, SubmitSmBody{OptionalParameters: params})
		wire := make([]byte, int(source.Header.CommandLength))
		require.NoError(t, NewEncoder(V34).EncodeSubmitSm(wire, source))

		var header Header
		require.NoError(t, decoder.DecodeHeader(&header, wire))

		return header, wire
	}
	decode := func(params OptionalParameters) {
		t.Helper()

		header, wire := frame(params)
		require.NoError(t, decoder.DecodeSubmitSm(&decoded, header, wire))
	}
	requireUnusedCleared := func(length int) {
		t.Helper()

		params := decoded.Body.OptionalParameters
		require.Len(t, params, length)
		for i, stale := range params[:cap(params)][length:] {
			require.Zero(t, stale, "slot %d after %d TLVs", length+i, length)
		}
	}

	decode(tlvs(3))
	capacity := cap(decoded.Body.OptionalParameters)
	requireUnusedCleared(3)

	decode(tlvs(1))
	require.Equal(t, capacity, cap(decoded.Body.OptionalParameters))
	requireUnusedCleared(1)

	decode(tlvs(0))
	require.Equal(t, capacity, cap(decoded.Body.OptionalParameters))
	requireUnusedCleared(0)

	// A truncated TLV value fails after the earlier descriptors were filled.
	decode(tlvs(3))
	header, wire := frame(tlvs(1))
	bad := wire[:len(wire)-1]
	binary.BigEndian.PutUint32(bad[:4], uint32(len(bad)))
	require.NoError(t, decoder.DecodeHeader(&header, bad))
	require.ErrorIs(t, decoder.DecodeSubmitSm(&decoded, header, bad), io.ErrUnexpectedEOF)
	requireUnusedCleared(0)

	// A truncated mandatory field fails before the TLVs are decoded at all.
	decode(tlvs(3))
	header, wire = frame(nil)
	short := make([]byte, HeaderLength+5)
	copy(short, wire[:HeaderLength])
	binary.BigEndian.PutUint32(short[:4], uint32(len(short)))
	require.NoError(t, decoder.DecodeHeader(&header, short))
	require.ErrorIs(t, decoder.DecodeSubmitSm(&decoded, header, short), io.ErrUnexpectedEOF)
	requireUnusedCleared(0)
}

func TestDecodeReusedPDUAllocations(t *testing.T) {
	decoder := NewDecoder(V34)
	body := SubmitSmBody{
		SourceAddr:      "12345",
		DestinationAddr: "79991234567",
		ShortMessage:    []byte("hello"),
		OptionalParameters: OptionalParameters{
			{Tag: MessagePayloadTLV, Value: []byte{0xaa, 0xbb}},
			{Tag: 0x7ffe, Value: []byte{0xcc}},
		},
	}
	source := NewSubmitSmPDU(EsmeROK, 1, body)
	wire := make([]byte, int(source.Header.CommandLength))
	require.NoError(t, NewEncoder(V34).EncodeSubmitSm(wire, source))

	var header Header
	require.NoError(t, decoder.DecodeHeader(&header, wire))

	var decoded SubmitSmPDU
	require.NoError(t, decoder.DecodeSubmitSm(&decoded, header, wire))

	var err error
	allocs := testing.AllocsPerRun(100, func() {
		err = decoder.DecodeSubmitSm(&decoded, header, wire)
	})
	require.NoError(t, err)
	require.Equal(t, float64(0), allocs)

	multiSource := NewSubmitMultiPDU(EsmeROK, 1, SubmitMultiBody{
		SourceAddr:    "12345",
		DestAddresses: []DestAddress{{DestFlag: DestFlagSme, DestAddrTon: 1, DestAddrNpi: 2, DestinationAddr: "79991234567"}},
		ShortMessage:  []byte("hi"),
	})
	multiWire := make([]byte, int(multiSource.Header.CommandLength))
	require.NoError(t, NewEncoder(V34).EncodeSubmitMulti(multiWire, multiSource))

	var multiHeader Header
	require.NoError(t, decoder.DecodeHeader(&multiHeader, multiWire))

	var multiDecoded SubmitMultiPDU
	require.NoError(t, decoder.DecodeSubmitMulti(&multiDecoded, multiHeader, multiWire))

	allocs = testing.AllocsPerRun(100, func() {
		err = decoder.DecodeSubmitMulti(&multiDecoded, multiHeader, multiWire)
	})
	require.NoError(t, err)
	require.Equal(t, float64(0), allocs)

	multiRespSource := NewSubmitMultiRespPDU(EsmeROK, 1, SubmitMultiRespBody{
		MessageID:     "id",
		UnsuccessSmes: []UnsuccessSme{{DestAddrTon: 1, DestAddrNpi: 2, DestinationAddr: "79991234567", ErrorStatusCode: 3}},
	})
	multiRespWire := make([]byte, int(multiRespSource.Header.CommandLength))
	require.NoError(t, NewEncoder(V34).EncodeSubmitMultiResp(multiRespWire, multiRespSource))

	var multiRespHeader Header
	require.NoError(t, decoder.DecodeHeader(&multiRespHeader, multiRespWire))

	var multiRespDecoded SubmitMultiRespPDU
	require.NoError(t, decoder.DecodeSubmitMultiResp(&multiRespDecoded, multiRespHeader, multiRespWire))

	allocs = testing.AllocsPerRun(100, func() {
		err = decoder.DecodeSubmitMultiResp(&multiRespDecoded, multiRespHeader, multiRespWire)
	})
	require.NoError(t, err)
	require.Equal(t, float64(0), allocs)
}

func TestDecodeClearsUnusedDestAddresses(t *testing.T) {
	decoder := NewDecoder(V34)
	var decoded SubmitMultiPDU

	destinations := func(count int) []DestAddress {
		list := make([]DestAddress, count)
		for i := range list {
			if i%2 == 0 {
				list[i] = DestAddress{DestFlag: DestFlagSme, DestAddrTon: 1, DestAddrNpi: 2, DestinationAddr: fmt.Sprint(i)}
			} else {
				list[i] = DestAddress{DestFlag: DestFlagDistList, DlName: fmt.Sprint(i)}
			}
		}

		return list
	}
	frame := func(list []DestAddress) (Header, []byte) {
		t.Helper()

		source := NewSubmitMultiPDU(EsmeROK, 1, SubmitMultiBody{DestAddresses: list})
		wire := make([]byte, int(source.Header.CommandLength))
		require.NoError(t, NewEncoder(V34).EncodeSubmitMulti(wire, source))

		var header Header
		require.NoError(t, decoder.DecodeHeader(&header, wire))

		return header, wire
	}
	decode := func(list []DestAddress) {
		t.Helper()

		header, wire := frame(list)
		require.NoError(t, decoder.DecodeSubmitMulti(&decoded, header, wire))
	}
	requireUnusedCleared := func(length int) {
		t.Helper()

		list := decoded.Body.DestAddresses
		require.Len(t, list, length)
		for i, stale := range list[:cap(list)][length:] {
			require.Zero(t, stale, "slot %d after %d destinations", length+i, length)
		}
	}

	decode(destinations(3))
	capacity := cap(decoded.Body.DestAddresses)
	requireUnusedCleared(3)

	decode(destinations(1))
	require.Equal(t, capacity, cap(decoded.Body.DestAddresses))
	requireUnusedCleared(1)

	decode(destinations(0))
	require.Equal(t, capacity, cap(decoded.Body.DestAddresses))
	requireUnusedCleared(0)

	// A frame that ends inside the destination list must not keep earlier entries.
	decode(destinations(3))
	header, wire := frame(destinations(2))
	truncated := wire[:HeaderLength+8]
	binary.BigEndian.PutUint32(truncated[:4], uint32(len(truncated)))
	require.NoError(t, decoder.DecodeHeader(&header, truncated))
	require.ErrorIs(t, decoder.DecodeSubmitMulti(&decoded, header, truncated), io.ErrUnexpectedEOF)
	require.Equal(t, 2, len(decoded.Body.DestAddresses))
	requireUnusedCleared(2)
}

func TestDecodeClearsUnusedUnsuccessSmes(t *testing.T) {
	decoder := NewDecoder(V34)
	var decoded SubmitMultiRespPDU

	smes := func(count int) []UnsuccessSme {
		list := make([]UnsuccessSme, count)
		for i := range list {
			list[i] = UnsuccessSme{DestAddrTon: 1, DestAddrNpi: 2, DestinationAddr: fmt.Sprint(i), ErrorStatusCode: uint32(i) + 1}
		}

		return list
	}
	frame := func(status uint32, list []UnsuccessSme) (Header, []byte) {
		t.Helper()

		source := NewSubmitMultiRespPDU(status, 1, SubmitMultiRespBody{MessageID: "id", UnsuccessSmes: list})
		wire := make([]byte, int(source.Header.CommandLength))
		require.NoError(t, NewEncoder(V34).EncodeSubmitMultiResp(wire, source))

		var header Header
		require.NoError(t, decoder.DecodeHeader(&header, wire))

		return header, wire
	}
	decode := func(status uint32, list []UnsuccessSme) {
		t.Helper()

		header, wire := frame(status, list)
		require.NoError(t, decoder.DecodeSubmitMultiResp(&decoded, header, wire))
	}
	requireUnusedCleared := func(length int) {
		t.Helper()

		list := decoded.Body.UnsuccessSmes
		require.Len(t, list, length)
		for i, stale := range list[:cap(list)][length:] {
			require.Zero(t, stale, "slot %d after %d entries", length+i, length)
		}
	}

	decode(EsmeROK, smes(3))
	capacity := cap(decoded.Body.UnsuccessSmes)
	requireUnusedCleared(3)

	decode(EsmeROK, smes(1))
	require.Equal(t, capacity, cap(decoded.Body.UnsuccessSmes))
	requireUnusedCleared(1)

	decode(EsmeROK, smes(0))
	require.Equal(t, capacity, cap(decoded.Body.UnsuccessSmes))
	requireUnusedCleared(0)

	// An error response has no unsuccessful list at all.
	decode(EsmeROK, smes(3))
	decode(EsmeRSysErr, smes(3))
	require.Equal(t, capacity, cap(decoded.Body.UnsuccessSmes))
	requireUnusedCleared(0)
}

func TestDecodeMalformedBody(t *testing.T) {
	tests := []struct {
		CommandID uint32
		Body      []byte
		err       error
	}{
		{GenericNack, []byte{0x04}, io.ErrUnexpectedEOF},
		{GenericNack, []byte{0x04, 0x24, 0}, io.ErrUnexpectedEOF},
		{GenericNack, []byte{0x04, 0x24, 0, 2, 0xaa}, io.ErrUnexpectedEOF},
		{SubmitSm, append(make([]byte, 16), 2, 0xaa), io.ErrUnexpectedEOF},
		{SubmitMulti, []byte{0, 0, 0, 0, 1, 3}, ErrMalformedBody},
		{SubmitMulti, []byte{0, 0, 0, 0, 1}, io.ErrUnexpectedEOF},
		{SubmitMultiResp, []byte{0, 1, 1, 2, 0, 0, 0}, io.ErrUnexpectedEOF},
	}
	for _, tt := range tests {
		wire := make([]byte, HeaderLength+len(tt.Body))
		binary.BigEndian.PutUint32(wire[:4], uint32(len(wire)))
		binary.BigEndian.PutUint32(wire[4:8], tt.CommandID)
		copy(wire[HeaderLength:], tt.Body)
		_, _, err := decodeFrame(t, NewDecoder(V50), wire)
		require.ErrorIs(t, err, tt.err, "0x%08X: %x", tt.CommandID, wire)
	}
}

func TestDecodeCStringLimits(t *testing.T) {
	tests := []struct {
		Body SubmitSmBody
		err  error
	}{
		{SubmitSmBody{ServiceType: "svc"}, nil},
		{SubmitSmBody{ServiceType: strings.Repeat("a", 6)}, ErrMalformedBody},
		{SubmitSmBody{SourceAddr: strings.Repeat("1", 20)}, nil},
		{SubmitSmBody{SourceAddr: strings.Repeat("1", 21)}, ErrMalformedBody},
		{SubmitSmBody{ScheduleDeliveryTime: strings.Repeat("1", 16)}, nil},
		{SubmitSmBody{ScheduleDeliveryTime: strings.Repeat("1", 15)}, ErrMalformedBody},
		{SubmitSmBody{ScheduleDeliveryTime: strings.Repeat("1", 17)}, ErrMalformedBody},
		{SubmitSmBody{ValidityPeriod: strings.Repeat("1", 16)}, nil},
	}
	for _, tt := range tests {
		pdu := NewSubmitSmPDU(EsmeROK, 0, tt.Body)
		wire := make([]byte, int(testPDUHeader(pdu).CommandLength))
		require.NoError(t, NewEncoder(V34).EncodeSubmitSm(wire, pdu))
		_, _, err := decodeFrame(t, NewDecoder(V34), wire)
		if tt.err == nil {
			require.NoError(t, err, "%+v", tt.Body)
			continue
		}
		require.ErrorIs(t, err, tt.err, "%+v", tt.Body)
	}

	pdu := NewSubmitSmPDU(EsmeROK, 0, SubmitSmBody{ScheduleDeliveryTime: strings.Repeat("1", 16)})
	wire := make([]byte, int(testPDUHeader(pdu).CommandLength))
	require.NoError(t, NewEncoder(V34).EncodeSubmitSm(wire, pdu))
	wire = wire[:bytes.Index(wire, []byte(strings.Repeat("1", 16)))+16]
	binary.BigEndian.PutUint32(wire[:4], uint32(len(wire)))
	_, _, err := decodeFrame(t, NewDecoder(V34), wire)
	require.ErrorIs(t, err, io.ErrUnexpectedEOF)
}

func TestDecodeHeaderErrors(t *testing.T) {
	tests := []struct {
		version     Version
		Header      Header
		frameLength int
		err         error
	}{
		{V34, Header{CommandLength: 15, CommandID: QuerySm}, 16, ErrMalformedHeader},
		{V34, Header{CommandLength: 16, CommandID: 0}, 16, ErrUnsupportedVersion},
		{V34, Header{CommandLength: 16, CommandID: BroadcastSm}, 16, ErrUnsupportedVersion},
		{0, Header{CommandLength: 16, CommandID: QuerySm}, 16, ErrUnsupportedVersion},
		{V34, Header{CommandLength: 16, CommandID: QuerySm}, 17, io.ErrUnexpectedEOF},
		{V34, Header{CommandLength: 0xffffffff, CommandID: QuerySm}, 16, io.ErrUnexpectedEOF},
	}
	for _, tt := range tests {
		wire := make([]byte, tt.frameLength)
		NewEncoder(V50).EncodeHeader(wire, tt.Header)
		_, _, err := decodeFrame(t, NewDecoder(tt.version), wire)
		require.ErrorIs(t, err, tt.err)
	}
}

func allTestPDUs() []any {
	return []any{
		NewGenericNackPDU(EsmeROK, 1, GenericNackBody{}),
		NewBindReceiverPDU(EsmeROK, 1, BindReceiverBody{}),
		NewBindReceiverRespPDU(EsmeROK, 1, BindReceiverRespBody{}),
		NewBindTransmitterPDU(EsmeROK, 1, BindTransmitterBody{}),
		NewBindTransmitterRespPDU(EsmeROK, 1, BindTransmitterRespBody{}),
		NewQuerySmPDU(EsmeROK, 1, QuerySmBody{}),
		NewQuerySmRespPDU(EsmeROK, 1, QuerySmRespBody{}),
		NewSubmitSmPDU(EsmeROK, 1, SubmitSmBody{}),
		NewSubmitSmRespPDU(EsmeROK, 1, SubmitSmRespBody{}),
		NewDeliverSmPDU(EsmeROK, 1, DeliverSmBody{}),
		NewDeliverSmRespPDU(EsmeROK, 1, DeliverSmRespBody{}),
		NewUnbindPDU(EsmeROK, 1, UnbindBody{}),
		NewUnbindRespPDU(EsmeROK, 1, UnbindRespBody{}),
		NewReplaceSmPDU(EsmeROK, 1, ReplaceSmBody{}),
		NewReplaceSmRespPDU(EsmeROK, 1, ReplaceSmRespBody{}),
		NewCancelSmPDU(EsmeROK, 1, CancelSmBody{}),
		NewCancelSmRespPDU(EsmeROK, 1, CancelSmRespBody{}),
		NewBindTransceiverPDU(EsmeROK, 1, BindTransceiverBody{}),
		NewBindTransceiverRespPDU(EsmeROK, 1, BindTransceiverRespBody{}),
		NewOutbindPDU(EsmeROK, 1, OutbindBody{}),
		NewEnquireLinkPDU(EsmeROK, 1, EnquireLinkBody{}),
		NewEnquireLinkRespPDU(EsmeROK, 1, EnquireLinkRespBody{}),
		NewSubmitMultiPDU(EsmeROK, 1, SubmitMultiBody{}),
		NewSubmitMultiRespPDU(EsmeROK, 1, SubmitMultiRespBody{}),
		NewAlertNotificationPDU(EsmeROK, 1, AlertNotificationBody{}),
		NewDataSmPDU(EsmeROK, 1, DataSmBody{}),
		NewDataSmRespPDU(EsmeROK, 1, DataSmRespBody{}),
		NewBroadcastSmPDU(EsmeROK, 1, BroadcastSmBody{}),
		NewBroadcastSmRespPDU(EsmeROK, 1, BroadcastSmRespBody{}),
		NewQueryBroadcastSmPDU(EsmeROK, 1, QueryBroadcastSmBody{}),
		NewQueryBroadcastSmRespPDU(EsmeROK, 1, QueryBroadcastSmRespBody{}),
		NewCancelBroadcastSmPDU(EsmeROK, 1, CancelBroadcastSmBody{}),
		NewCancelBroadcastSmRespPDU(EsmeROK, 1, CancelBroadcastSmRespBody{}),
	}
}

func TestDecodeAllTruncatedBodies(t *testing.T) {
	for _, pdu := range allTestPDUs() {
		wire := make([]byte, int(testPDUHeader(pdu).CommandLength))
		require.NoError(t, encodeTestPDU(t, NewEncoder(V50), wire, pdu))

		for n := HeaderLength; n < len(wire); n++ {
			truncated := bytes.Clone(wire[:n])
			binary.BigEndian.PutUint32(truncated[:4], uint32(n))
			_, _, err := decodeFrame(t, NewDecoder(V50), truncated)
			require.ErrorIs(t, err, io.ErrUnexpectedEOF, "%T/%d", pdu, n)
		}
	}
}

// FuzzDecode is a fuzz target. It is skipped unless SMPP_FUZZ is set, so
// ordinary test runs do not replay the seed corpus.
func FuzzDecode(f *testing.F) {
	if os.Getenv("SMPP_FUZZ") == "" {
		f.Skip("fuzz target: set SMPP_FUZZ=1 to run")
	}

	for _, pdu := range allTestPDUs() {
		wire := make([]byte, int(testPDUHeader(pdu).CommandLength))
		require.NoError(f, encodeTestPDU(f, NewEncoder(V50), wire, pdu))
		f.Add(wire)
	}
	// An error response is a header-only frame with a non-zero status.
	f.Add([]byte{0x00, 0x00, 0x00, 0x10, 0x80, 0x00, 0x00, 0x04, 0x00, 0x00, 0x00, 0x08, 0x00, 0x00, 0x00, 0x2a})
	// An error response may declare a frame longer than its 16-byte header.
	declared, err := hex.DecodeString("000000308000002130303030303030303030000030300000303000003030000030300000303000003030000030300000")
	require.NoError(f, err)
	f.Add(declared)
	f.Fuzz(func(t *testing.T, src []byte) {
		header, body, err := decodeFrame(t, NewDecoder(V50), src)
		if err != nil {
			return
		}
		encoded := encodeFrame(t, V50, header, body)
		require.Equal(t, src[:header.CommandLength], encoded)
	})
}

func TestDecodeErrorResponseGolden(t *testing.T) {
	wire, err := hex.DecodeString("0000001080000004000000080000002a")
	require.NoError(t, err)
	for _, v := range []Version{V34, V50} {
		source := NewSubmitSmRespPDU(EsmeRSysErr, 42, SubmitSmRespBody{MessageID: "ignored"})
		encoded := make([]byte, int(source.Header.CommandLength))
		require.NoError(t, NewEncoder(v).EncodeSubmitSmResp(encoded, source))
		require.Equal(t, wire, encoded)
		header, body, err := decodeFrame(t, NewDecoder(v), wire)
		require.NoError(t, err)
		require.Equal(t, EsmeRSysErr, header.CommandStatus)
		require.Equal(t, uint32(42), header.SequenceNumber)
		require.Empty(t, body.(*SubmitSmRespBody).MessageID)
		require.Equal(t, wire, encodeFrame(t, v, header, body))
	}
}

func TestDecodeTLVFailure(t *testing.T) {
	wire, err := hex.DecodeString("000000178000010300000000000000010004240001aa00")
	require.NoError(t, err)
	decoder := NewDecoder(V34)
	_, _, err = decodeFrame(t, decoder, wire)
	require.ErrorIs(t, err, io.ErrUnexpectedEOF)

	valid, err := hex.DecodeString("0000001180000103000000000000000100")
	require.NoError(t, err)
	_, body, err := decodeFrame(t, decoder, valid)
	require.NoError(t, err)
	require.Empty(t, *testOptionalParameters(body))
}
