package smpp

import (
	"encoding/hex"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestCodecWireFixtures checks hand-written wire examples against the codec.
// The bytes are derived from the SMPP specifications, not from the encoder, so
// a mistake shared by the builder, encoder and decoder cannot hide.
func TestCodecWireFixtures(t *testing.T) {
	tests := []struct {
		name    string
		version Version
		hex     string
		source  any
	}{
		{
			name:    "generic_nack",
			version: V34,
			hex:     "00000017800000000000000300000001001d0003657272",
			source: NewGenericNackPDU(EsmeRInvCmdID, 1, GenericNackBody{OptionalParameters: OptionalParameters{
				{Tag: AdditionalStatusInfoTextTLV, Length: 3, Value: []byte("err")},
			}}),
		},
		{
			name:    "bind_receiver",
			version: V34,
			hex:     "0000001b0000000100000000000000026964007077000034010100",
			source: NewBindReceiverPDU(EsmeROK, 2, BindReceiverBody{
				SystemID:         "id",
				Password:         "pw",
				InterfaceVersion: 0x34,
				AddrTon:          1,
				AddrNpi:          1,
			}),
		},
		{
			name:    "bind_receiver_resp",
			version: V34,
			hex:     "00000017800000010000000000000003636c69656e7400",
			source:  NewBindReceiverRespPDU(EsmeROK, 3, BindReceiverRespBody{SystemID: "client"}),
		},
		{
			name:    "bind_transmitter",
			version: V34,
			hex:     "0000001b0000000200000000000000046964007077000034010100",
			source: NewBindTransmitterPDU(EsmeROK, 4, BindTransmitterBody{
				SystemID:         "id",
				Password:         "pw",
				InterfaceVersion: 0x34,
				AddrTon:          1,
				AddrNpi:          1,
			}),
		},
		{
			name:    "bind_transmitter_resp",
			version: V34,
			hex:     "00000017800000020000000000000005636c69656e7400",
			source:  NewBindTransmitterRespPDU(EsmeROK, 5, BindTransmitterRespBody{SystemID: "client"}),
		},
		{
			name:    "bind_transceiver",
			version: V34,
			hex:     "0000001b0000000900000000000000066964007077000034010100",
			source: NewBindTransceiverPDU(EsmeROK, 6, BindTransceiverBody{
				SystemID:         "id",
				Password:         "pw",
				InterfaceVersion: 0x34,
				AddrTon:          1,
				AddrNpi:          1,
			}),
		},
		{
			name:    "bind_transceiver_resp",
			version: V34,
			hex:     "00000017800000090000000000000007636c69656e7400",
			source:  NewBindTransceiverRespPDU(EsmeROK, 7, BindTransceiverRespBody{SystemID: "client"}),
		},
		{
			name:    "outbind",
			version: V34,
			hex:     "000000160000000b0000000000000008696400707700",
			source:  NewOutbindPDU(EsmeROK, 8, OutbindBody{SystemID: "id", Password: "pw"}),
		},
		{
			name:    "unbind",
			version: V34,
			hex:     "00000010000000060000000000000009",
			source:  NewUnbindPDU(EsmeROK, 9, UnbindBody{}),
		},
		{
			name:    "unbind_resp",
			version: V34,
			hex:     "0000001080000006000000000000000a",
			source:  NewUnbindRespPDU(EsmeROK, 10, UnbindRespBody{}),
		},
		{
			name:    "enquire_link",
			version: V34,
			hex:     "0000001000000015000000000000000b",
			source:  NewEnquireLinkPDU(EsmeROK, 11, EnquireLinkBody{}),
		},
		{
			name:    "enquire_link_resp",
			version: V34,
			hex:     "0000001080000015000000000000000c",
			source:  NewEnquireLinkRespPDU(EsmeROK, 12, EnquireLinkRespBody{}),
		},
		{
			name:    "submit_sm",
			version: V34,
			hex:     "0000003a00000004000000000000000d00010131323334350001013739393931323334353637000000000000000000000368692102040002002a",
			source: NewSubmitSmPDU(EsmeROK, 13, SubmitSmBody{
				SourceAddrTon:   1,
				SourceAddrNpi:   1,
				SourceAddr:      "12345",
				DestAddrTon:     1,
				DestAddrNpi:     1,
				DestinationAddr: "79991234567",
				SmLength:        3,
				ShortMessage:    []byte("hi!"),
				OptionalParameters: OptionalParameters{
					{Tag: UserMessageReferenceTLV, Length: 2, Value: []byte{0x00, 0x2a}},
				},
			}),
		},
		{
			name:    "submit_sm_resp",
			version: V34,
			hex:     "0000001780000004000000000000000e6d73672d343200",
			source:  NewSubmitSmRespPDU(EsmeROK, 14, SubmitSmRespBody{MessageID: "msg-42"}),
		},
		{
			name:    "submit_sm_resp_error",
			version: V34,
			hex:     "0000001a80000004000000080000000f1401000201027ffe0000",
			source: NewSubmitSmRespPDU(EsmeRSysErr, 15, SubmitSmRespBody{OptionalParameters: OptionalParameters{
				{Tag: 0x1401, Length: 2, Value: []byte{0x01, 0x02}},
				{Tag: 0x7ffe, Value: []byte{}},
			}}),
		},
		{
			name:    "deliver_sm",
			version: V34,
			hex:     "000000330000000500000000000000100001013132333435000101373939393132333435363700000000000000000000026f6b",
			source: NewDeliverSmPDU(EsmeROK, 16, DeliverSmBody{
				SourceAddrTon:   1,
				SourceAddrNpi:   1,
				SourceAddr:      "12345",
				DestAddrTon:     1,
				DestAddrNpi:     1,
				DestinationAddr: "79991234567",
				SmLength:        2,
				ShortMessage:    []byte("ok"),
			}),
		},
		{
			name:    "deliver_sm_resp",
			version: V34,
			hex:     "000000178000000500000000000000116d73672d343200",
			source:  NewDeliverSmRespPDU(EsmeROK, 17, DeliverSmRespBody{MessageID: "msg-42"}),
		},
		{
			name:    "deliver_sm_resp_error",
			version: V34,
			hex:     "00000010800000050000000800000023",
			source:  NewDeliverSmRespPDU(EsmeRSysErr, 35, DeliverSmRespBody{}),
		},
		{
			name:    "data_sm",
			version: V34,
			hex:     "00000031000001030000000000000012000101313233343500010137393939313233343536370000000004240003616263",
			source: NewDataSmPDU(EsmeROK, 18, DataSmBody{
				SourceAddrTon:   1,
				SourceAddrNpi:   1,
				SourceAddr:      "12345",
				DestAddrTon:     1,
				DestAddrNpi:     1,
				DestinationAddr: "79991234567",
				OptionalParameters: OptionalParameters{
					{Tag: MessagePayloadTLV, Length: 3, Value: []byte("abc")},
				},
			}),
		},
		{
			name:    "data_sm_resp",
			version: V34,
			hex:     "000000178000010300000000000000136d73672d343200",
			source:  NewDataSmRespPDU(EsmeROK, 19, DataSmRespBody{MessageID: "msg-42"}),
		},
		{
			name:    "query_sm",
			version: V34,
			hex:     "0000001f0000000300000000000000146d73672d3432000101313233343500",
			source: NewQuerySmPDU(EsmeROK, 20, QuerySmBody{
				MessageID:     "msg-42",
				SourceAddrTon: 1,
				SourceAddrNpi: 1,
				SourceAddr:    "12345",
			}),
		},
		{
			name:    "query_sm_resp",
			version: V34,
			hex:     "0000002a8000000300000000000000156d73672d3432003236313132393132303030303030302b000200",
			source: NewQuerySmRespPDU(EsmeROK, 21, QuerySmRespBody{
				MessageID:    "msg-42",
				FinalDate:    "261129120000000+",
				MessageState: 2,
			}),
		},
		{
			name:    "replace_sm",
			version: V34,
			hex:     "000000260000000700000000000000166d73672d343200010131323334350000000000026869",
			source: NewReplaceSmPDU(EsmeROK, 22, ReplaceSmBody{
				MessageID:     "msg-42",
				SourceAddrTon: 1,
				SourceAddrNpi: 1,
				SourceAddr:    "12345",
				SmLength:      2,
				ShortMessage:  []byte("hi"),
			}),
		},
		{
			name:    "replace_sm_resp",
			version: V34,
			hex:     "00000010800000070000000000000017",
			source:  NewReplaceSmRespPDU(EsmeROK, 23, ReplaceSmRespBody{}),
		},
		{
			name:    "cancel_sm",
			version: V34,
			hex:     "0000002e000000080000000000000018006d73672d34320001013132333435000101373939393132333435363700",
			source: NewCancelSmPDU(EsmeROK, 24, CancelSmBody{
				MessageID:       "msg-42",
				SourceAddrTon:   1,
				SourceAddrNpi:   1,
				SourceAddr:      "12345",
				DestAddrTon:     1,
				DestAddrNpi:     1,
				DestinationAddr: "79991234567",
			}),
		},
		{
			name:    "cancel_sm_resp",
			version: V34,
			hex:     "00000010800000080000000000000019",
			source:  NewCancelSmRespPDU(EsmeROK, 25, CancelSmRespBody{}),
		},
		{
			name:    "submit_multi",
			version: V34,
			hex:     "0000003400000021000000000000001a0001013132333435000201010131323300026c6973740000000000000000000003686921",
			source: NewSubmitMultiPDU(EsmeROK, 26, SubmitMultiBody{
				SourceAddrTon: 1,
				SourceAddrNpi: 1,
				SourceAddr:    "12345",
				NumberOfDests: 2,
				DestAddresses: []DestAddress{
					{DestFlag: DestFlagSme, DestAddrTon: 1, DestAddrNpi: 1, DestinationAddr: "123"},
					{DestFlag: DestFlagDistList, DlName: "list"},
				},
				SmLength:     3,
				ShortMessage: []byte("hi!"),
			}),
		},
		{
			name:    "submit_multi_resp",
			version: V34,
			hex:     "0000002a80000021000000000000001b6d73672d34320001010137393939313233343536370000000011",
			source: NewSubmitMultiRespPDU(EsmeROK, 27, SubmitMultiRespBody{
				MessageID:   "msg-42",
				NoUnsuccess: 1,
				UnsuccessSmes: []UnsuccessSme{
					{DestAddrTon: 1, DestAddrNpi: 1, DestinationAddr: "79991234567", ErrorStatusCode: 0x11},
				},
			}),
		},
		{
			name:    "alert_notification",
			version: V34,
			hex:     "0000002000000102000000000000001c01023132333435000405353433323100",
			source: NewAlertNotificationPDU(EsmeROK, 28, AlertNotificationBody{
				SourceAddrTon: 1,
				SourceAddrNpi: 2,
				SourceAddr:    "12345",
				EsmeAddrTon:   4,
				EsmeAddrNpi:   5,
				EsmeAddr:      "54321",
			}),
		},
		{
			name:    "broadcast_sm",
			version: V50,
			hex:     "0000002800000111000000000000001d737663000101313233343500000000000000000606000101",
			source: NewBroadcastSmPDU(EsmeROK, 29, BroadcastSmBody{
				ServiceType:   "svc",
				SourceAddrTon: 1,
				SourceAddrNpi: 1,
				SourceAddr:    "12345",
				OptionalParameters: OptionalParameters{
					{Tag: BroadcastAreaIdentifierTLV, Length: 1, Value: []byte{0x01}},
				},
			}),
		},
		{
			name:    "broadcast_sm_resp",
			version: V50,
			hex:     "0000001780000111000000000000001e6d73672d343200",
			source:  NewBroadcastSmRespPDU(EsmeROK, 30, BroadcastSmRespBody{MessageID: "msg-42"}),
		},
		{
			name:    "query_broadcast_sm",
			version: V50,
			hex:     "0000001f00000112000000000000001f6d73672d3432000101313233343500",
			source: NewQueryBroadcastSmPDU(EsmeROK, 31, QueryBroadcastSmBody{
				MessageID:     "msg-42",
				SourceAddrTon: 1,
				SourceAddrNpi: 1,
				SourceAddr:    "12345",
			}),
		},
		{
			name:    "query_broadcast_sm_resp",
			version: V50,
			hex:     "000000178000011200000000000000206d73672d343200",
			source:  NewQueryBroadcastSmRespPDU(EsmeROK, 32, QueryBroadcastSmRespBody{MessageID: "msg-42"}),
		},
		{
			name:    "cancel_broadcast_sm",
			version: V50,
			hex:     "00000020000001130000000000000021006d73672d3432000101313233343500",
			source: NewCancelBroadcastSmPDU(EsmeROK, 33, CancelBroadcastSmBody{
				MessageID:     "msg-42",
				SourceAddrTon: 1,
				SourceAddrNpi: 1,
				SourceAddr:    "12345",
			}),
		},
		{
			name:    "cancel_broadcast_sm_resp",
			version: V50,
			hex:     "00000010800001130000000000000022",
			source:  NewCancelBroadcastSmRespPDU(EsmeROK, 34, CancelBroadcastSmRespBody{}),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			wire, err := hex.DecodeString(tt.hex)
			require.NoError(t, err)

			header, body, err := decodeFrame(t, NewDecoder(tt.version), wire)
			require.NoError(t, err)
			require.Equal(t, uint32(len(wire)), header.CommandLength)
			require.Equal(t, testPDUHeader(tt.source), header)
			require.Equal(t, testPDUBody(tt.source), body)
			require.Equal(t, wire, encodeFrame(t, tt.version, header, body))

			encoded := make([]byte, header.CommandLength)
			require.NoError(t, encodeTestPDU(t, NewEncoder(tt.version), encoded, tt.source))
			require.Equal(t, wire, encoded)
		})
	}
}
