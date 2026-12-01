package smpp

import (
	"encoding/binary"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCodecRoundTrip(t *testing.T) {
	tests := []struct {
		source any
	}{
		{source: NewGenericNackPDU(EsmeROK, 0x12345678, GenericNackBody{})},
		{source: NewBindReceiverPDU(EsmeROK, 0x12345678, BindReceiverBody{
			SystemID:         "client",
			Password:         "secret",
			SystemType:       "test",
			InterfaceVersion: V34.Uint8(),
			AddrTon:          5,
			AddrNpi:          6,
			AddressRange:     "123",
		})},
		{source: NewBindReceiverRespPDU(EsmeROK, 0x12345678, BindReceiverRespBody{
			SystemID: "client",
		})},
		{source: NewBindTransmitterPDU(EsmeROK, 0x12345678, BindTransmitterBody{
			SystemID:         "client",
			Password:         "secret",
			SystemType:       "test",
			InterfaceVersion: V34.Uint8(),
			AddrTon:          5,
			AddrNpi:          6,
			AddressRange:     "123",
		})},
		{source: NewBindTransmitterRespPDU(EsmeROK, 0x12345678, BindTransmitterRespBody{
			SystemID: "client",
		})},
		{source: NewQuerySmPDU(EsmeROK, 0x12345678, QuerySmBody{
			MessageID:     "msg-42",
			SourceAddrTon: 2,
			SourceAddrNpi: 3,
			SourceAddr:    "12345",
		})},
		{source: NewQuerySmRespPDU(EsmeROK, 0x12345678, QuerySmRespBody{
			MessageID:    "msg-42",
			FinalDate:    "261129120000000+",
			MessageState: 3,
			ErrorCode:    4,
		})},
		{source: NewSubmitSmPDU(EsmeROK, 0x12345678, SubmitSmBody{
			ServiceType:          "svc",
			SourceAddrTon:        2,
			SourceAddrNpi:        3,
			SourceAddr:           "12345",
			DestAddrTon:          5,
			DestAddrNpi:          6,
			DestinationAddr:      "79991234567",
			EsmClass:             8,
			ProtocolID:           9,
			PriorityFlag:         10,
			ScheduleDeliveryTime: "261129120000000+",
			ValidityPeriod:       "000001000000000R",
			RegisteredDelivery:   13,
			ReplaceIfPresentFlag: 14,
			DataCoding:           15,
			SmDefaultMsgID:       16,
			SmLength:             3,
			ShortMessage:         []byte{0x00, 0x80, 0xff},
		})},
		{source: NewSubmitSmRespPDU(EsmeROK, 0x12345678, SubmitSmRespBody{
			MessageID: "msg-42",
		})},
		{source: NewDeliverSmPDU(EsmeROK, 0x12345678, DeliverSmBody{
			ServiceType:          "svc",
			SourceAddrTon:        2,
			SourceAddrNpi:        3,
			SourceAddr:           "12345",
			DestAddrTon:          5,
			DestAddrNpi:          6,
			DestinationAddr:      "79991234567",
			EsmClass:             8,
			ProtocolID:           9,
			PriorityFlag:         10,
			ScheduleDeliveryTime: "261129120000000+",
			ValidityPeriod:       "000001000000000R",
			RegisteredDelivery:   13,
			ReplaceIfPresentFlag: 14,
			DataCoding:           15,
			SmDefaultMsgID:       16,
			SmLength:             3,
			ShortMessage:         []byte{0x00, 0x80, 0xff},
		})},
		{source: NewDeliverSmRespPDU(EsmeROK, 0x12345678, DeliverSmRespBody{
			MessageID: "msg-42",
		})},
		{source: NewUnbindPDU(EsmeROK, 0x12345678, UnbindBody{})},
		{source: NewUnbindRespPDU(EsmeROK, 0x12345678, UnbindRespBody{})},
		{source: NewReplaceSmPDU(EsmeROK, 0x12345678, ReplaceSmBody{
			MessageID:            "msg-42",
			SourceAddrTon:        2,
			SourceAddrNpi:        3,
			SourceAddr:           "12345",
			ScheduleDeliveryTime: "261129120000000+",
			ValidityPeriod:       "000001000000000R",
			RegisteredDelivery:   7,
			SmDefaultMsgID:       8,
			SmLength:             3,
			ShortMessage:         []byte{0x00, 0x80, 0xff},
		})},
		{source: NewReplaceSmRespPDU(EsmeROK, 0x12345678, ReplaceSmRespBody{})},
		{source: NewCancelSmPDU(EsmeROK, 0x12345678, CancelSmBody{
			ServiceType:     "svc",
			MessageID:       "msg-42",
			SourceAddrTon:   3,
			SourceAddrNpi:   4,
			SourceAddr:      "12345",
			DestAddrTon:     6,
			DestAddrNpi:     7,
			DestinationAddr: "79991234567",
		})},
		{source: NewCancelSmRespPDU(EsmeROK, 0x12345678, CancelSmRespBody{})},
		{source: NewBindTransceiverPDU(EsmeROK, 0x12345678, BindTransceiverBody{
			SystemID:         "client",
			Password:         "secret",
			SystemType:       "test",
			InterfaceVersion: V34.Uint8(),
			AddrTon:          5,
			AddrNpi:          6,
			AddressRange:     "123",
		})},
		{source: NewBindTransceiverRespPDU(EsmeROK, 0x12345678, BindTransceiverRespBody{
			SystemID: "client",
		})},
		{source: NewOutbindPDU(EsmeROK, 0x12345678, OutbindBody{
			SystemID: "client",
			Password: "secret",
		})},
		{source: NewEnquireLinkPDU(EsmeROK, 0x12345678, EnquireLinkBody{})},
		{source: NewEnquireLinkRespPDU(EsmeROK, 0x12345678, EnquireLinkRespBody{})},
		{source: NewSubmitMultiPDU(EsmeROK, 0x12345678, SubmitMultiBody{
			ServiceType:          "svc",
			SourceAddrTon:        2,
			SourceAddrNpi:        3,
			SourceAddr:           "12345",
			NumberOfDests:        2,
			DestAddresses:        []DestAddress{{DestFlag: DestFlagSme, DestAddrTon: 1, DestAddrNpi: 2, DestinationAddr: "79991234567"}, {DestFlag: DestFlagDistList, DlName: "list"}},
			EsmClass:             6,
			ProtocolID:           7,
			PriorityFlag:         8,
			ScheduleDeliveryTime: "261129120000000+",
			ValidityPeriod:       "000001000000000R",
			RegisteredDelivery:   11,
			ReplaceIfPresentFlag: 12,
			DataCoding:           13,
			SmDefaultMsgID:       14,
			SmLength:             3,
			ShortMessage:         []byte{0x00, 0x80, 0xff},
		})},
		{source: NewSubmitMultiRespPDU(EsmeROK, 0x12345678, SubmitMultiRespBody{
			MessageID:     "msg-42",
			NoUnsuccess:   1,
			UnsuccessSmes: []UnsuccessSme{{DestAddrTon: 1, DestAddrNpi: 2, DestinationAddr: "79991234567", ErrorStatusCode: 0x12345678}},
		})},
		{source: NewAlertNotificationPDU(EsmeROK, 0x12345678, AlertNotificationBody{
			SourceAddrTon: 1,
			SourceAddrNpi: 2,
			SourceAddr:    "12345",
			EsmeAddrTon:   4,
			EsmeAddrNpi:   5,
			EsmeAddr:      "54321",
		})},
		{source: NewDataSmPDU(EsmeROK, 0x12345678, DataSmBody{
			ServiceType:        "svc",
			SourceAddrTon:      2,
			SourceAddrNpi:      3,
			SourceAddr:         "12345",
			DestAddrTon:        5,
			DestAddrNpi:        6,
			DestinationAddr:    "79991234567",
			EsmClass:           8,
			RegisteredDelivery: 9,
			DataCoding:         10,
		})},
		{source: NewDataSmRespPDU(EsmeROK, 0x12345678, DataSmRespBody{
			MessageID: "msg-42",
		})},
		{source: NewBroadcastSmPDU(EsmeROK, 0x12345678, BroadcastSmBody{
			ServiceType:          "svc",
			SourceAddrTon:        2,
			SourceAddrNpi:        3,
			SourceAddr:           "12345",
			MessageID:            "msg-42",
			PriorityFlag:         6,
			ScheduleDeliveryTime: "261129120000000+",
			ValidityPeriod:       "000001000000000R",
			ReplaceIfPresentFlag: 9,
			DataCoding:           10,
			SmDefaultMsgID:       11,
		})},
		{source: NewBroadcastSmRespPDU(EsmeROK, 0x12345678, BroadcastSmRespBody{
			MessageID: "msg-42",
		})},
		{source: NewQueryBroadcastSmPDU(EsmeROK, 0x12345678, QueryBroadcastSmBody{
			MessageID:     "msg-42",
			SourceAddrTon: 2,
			SourceAddrNpi: 3,
			SourceAddr:    "12345",
		})},
		{source: NewQueryBroadcastSmRespPDU(EsmeROK, 0x12345678, QueryBroadcastSmRespBody{
			MessageID: "msg-42",
		})},
		{source: NewCancelBroadcastSmPDU(EsmeROK, 0x12345678, CancelBroadcastSmBody{
			ServiceType:   "svc",
			MessageID:     "msg-42",
			SourceAddrTon: 3,
			SourceAddrNpi: 4,
			SourceAddr:    "12345",
		})},
		{source: NewCancelBroadcastSmRespPDU(EsmeROK, 0x12345678, CancelBroadcastSmRespBody{})},
	}
	for _, tt := range tests {
		require.Equal(t, EsmeROK, testPDUHeader(tt.source).CommandStatus)
		require.Equal(t, uint32(0x12345678), testPDUHeader(tt.source).SequenceNumber)
		length := int(testPDUHeader(tt.source).CommandLength)
		wire := make([]byte, length)
		require.NoError(t, encodeTestPDU(t, NewEncoder(V50), wire, tt.source))
		require.Len(t, wire, length, "%T", tt.source)
		for _, version := range []Version{V34, V50} {
			t.Run(fmt.Sprintf("%T/v%x", tt.source, version), func(t *testing.T) {
				decoder := NewDecoder(version)
				header, body, err := decodeFrame(t, decoder, wire)
				if version == V34 && !version.SupportsCommand(testPDUHeader(tt.source).CommandID) {
					require.ErrorIs(t, err, ErrUnsupportedVersion)
					return
				}
				require.NoError(t, err)
				expectedHeader := testPDUHeader(tt.source)
				expectedHeader.CommandLength = uint32(len(wire))
				require.Equal(t, expectedHeader, header)
				require.Equal(t, testPDUBody(tt.source), body)
				require.Equal(t, wire, encodeFrame(t, version, header, body))
				if testPDUHeader(tt.source).CommandID&ResponseMask != 0 {
					errorHeader := testPDUHeader(tt.source)
					errorHeader.CommandStatus = EsmeRSysErr
					errorHeader.CommandLength = HeaderLength

					failure := make([]byte, HeaderLength)
					NewEncoder(version).EncodeHeader(failure, errorHeader)

					expected := make([]byte, HeaderLength)
					binary.BigEndian.PutUint32(expected[:4], HeaderLength)
					binary.BigEndian.PutUint32(expected[4:8], testPDUHeader(tt.source).CommandID)
					binary.BigEndian.PutUint32(expected[8:12], EsmeRSysErr)
					binary.BigEndian.PutUint32(expected[12:16], 0x12345678)
					require.Equal(t, expected, failure)
					failureHeader, failureBody, err := decodeFrame(t, decoder, failure)
					require.NoError(t, err)
					require.Equal(t, failure, encodeFrame(t, version, failureHeader, failureBody))
					// An error response may still carry optional parameters.
					failure = append(failure, 0x00, 0x1d, 0x00, 0x01, 0x01)
					binary.BigEndian.PutUint32(failure[:4], uint32(len(failure)))
					failureHeader, failureBody, err = decodeFrame(t, decoder, failure)
					require.NoError(t, err)
					require.Equal(t, uint32(len(failure)), failureHeader.CommandLength)
					require.Equal(t,
						OptionalParameters{{Tag: AdditionalStatusInfoTextTLV, Length: 1, Value: []byte{0x01}}},
						*testOptionalParameters(failureBody))
					// Operator SMSCs attach vendor TLVs to error responses:
					// re-encoding must keep them and their length.
					require.Equal(t, failure, encodeFrame(t, version, failureHeader, failureBody))
				}
			})
		}
	}
}
