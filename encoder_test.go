package smpp

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestEncodeCommands(t *testing.T) {
	tests := []struct {
		pdu        any
		command    uint32
		BodyLength int
		v50Only    bool
	}{
		{NewGenericNackPDU(EsmeROK, 0, GenericNackBody{}), GenericNack, 0, false},
		{NewBindReceiverPDU(EsmeROK, 0, BindReceiverBody{}), BindReceiver, 7, false},
		{NewBindReceiverRespPDU(EsmeROK, 0, BindReceiverRespBody{}), BindReceiverResp, 1, false},
		{NewBindTransmitterPDU(EsmeROK, 0, BindTransmitterBody{}), BindTransmitter, 7, false},
		{NewBindTransmitterRespPDU(EsmeROK, 0, BindTransmitterRespBody{}), BindTransmitterResp, 1, false},
		{NewQuerySmPDU(EsmeROK, 0, QuerySmBody{}), QuerySm, 4, false},
		{NewQuerySmRespPDU(EsmeROK, 0, QuerySmRespBody{}), QuerySmResp, 4, false},
		{NewSubmitSmPDU(EsmeROK, 0, SubmitSmBody{}), SubmitSm, 17, false},
		{NewSubmitSmRespPDU(EsmeROK, 0, SubmitSmRespBody{}), SubmitSmResp, 1, false},
		{NewDeliverSmPDU(EsmeROK, 0, DeliverSmBody{}), DeliverSm, 17, false},
		{NewDeliverSmRespPDU(EsmeROK, 0, DeliverSmRespBody{}), DeliverSmResp, 1, false},
		{NewUnbindPDU(EsmeROK, 0, UnbindBody{}), Unbind, 0, false},
		{NewUnbindRespPDU(EsmeROK, 0, UnbindRespBody{}), UnbindResp, 0, false},
		{NewReplaceSmPDU(EsmeROK, 0, ReplaceSmBody{}), ReplaceSm, 9, false},
		{NewReplaceSmRespPDU(EsmeROK, 0, ReplaceSmRespBody{}), ReplaceSmResp, 0, false},
		{NewCancelSmPDU(EsmeROK, 0, CancelSmBody{}), CancelSm, 8, false},
		{NewCancelSmRespPDU(EsmeROK, 0, CancelSmRespBody{}), CancelSmResp, 0, false},
		{NewBindTransceiverPDU(EsmeROK, 0, BindTransceiverBody{}), BindTransceiver, 7, false},
		{NewBindTransceiverRespPDU(EsmeROK, 0, BindTransceiverRespBody{}), BindTransceiverResp, 1, false},
		{NewOutbindPDU(EsmeROK, 0, OutbindBody{}), Outbind, 2, false},
		{NewEnquireLinkPDU(EsmeROK, 0, EnquireLinkBody{}), EnquireLink, 0, false},
		{NewEnquireLinkRespPDU(EsmeROK, 0, EnquireLinkRespBody{}), EnquireLinkResp, 0, false},
		{NewSubmitMultiPDU(EsmeROK, 0, SubmitMultiBody{}), SubmitMulti, 15, false},
		{NewSubmitMultiRespPDU(EsmeROK, 0, SubmitMultiRespBody{}), SubmitMultiResp, 2, false},
		{NewAlertNotificationPDU(EsmeROK, 0, AlertNotificationBody{}), AlertNotification, 6, false},
		{NewDataSmPDU(EsmeROK, 0, DataSmBody{}), DataSm, 10, false},
		{NewDataSmRespPDU(EsmeROK, 0, DataSmRespBody{}), DataSmResp, 1, false},
		{NewBroadcastSmPDU(EsmeROK, 0, BroadcastSmBody{}), BroadcastSm, 11, true},
		{NewBroadcastSmRespPDU(EsmeROK, 0, BroadcastSmRespBody{}), BroadcastSmResp, 1, true},
		{NewQueryBroadcastSmPDU(EsmeROK, 0, QueryBroadcastSmBody{}), QueryBroadcastSm, 4, true},
		{NewQueryBroadcastSmRespPDU(EsmeROK, 0, QueryBroadcastSmRespBody{}), QueryBroadcastSmResp, 1, true},
		{NewCancelBroadcastSmPDU(EsmeROK, 0, CancelBroadcastSmBody{}), CancelBroadcastSm, 5, true},
		{NewCancelBroadcastSmRespPDU(EsmeROK, 0, CancelBroadcastSmRespBody{}), CancelBroadcastSmResp, 0, true},
	}
	for _, version := range []Version{V34, V50} {
		encoder := NewEncoder(version)
		for _, tt := range tests {
			require.Equal(t, tt.command, testPDUHeader(tt.pdu).CommandID, "%T", tt.pdu)
			require.Equal(t, uint32(HeaderLength+tt.BodyLength), testPDUHeader(tt.pdu).CommandLength, "%T", tt.pdu)
			header := testPDUHeader(tt.pdu)
			got := make([]byte, int(testPDUHeader(tt.pdu).CommandLength))
			err := encodeTestPDU(t, encoder, got, tt.pdu)
			if tt.v50Only && version == V34 {
				require.ErrorIs(t, err, ErrUnsupportedVersion, "%T version %x", tt.pdu, version)
				continue
			}
			require.NoError(t, err, "%T version %x", tt.pdu, version)
			want := make([]byte, 16+tt.BodyLength)
			binary.BigEndian.PutUint32(want[0:4], uint32(len(want)))
			binary.BigEndian.PutUint32(want[4:8], tt.command)
			binary.BigEndian.PutUint32(want[8:12], header.CommandStatus)
			binary.BigEndian.PutUint32(want[12:16], header.SequenceNumber)
			require.Equal(t, want, got, "%T version %x", tt.pdu, version)
			require.Equal(t, tt.command, header.CommandID, "%T", tt.pdu)
			require.Equal(t, uint32(len(got)), header.CommandLength, "%T", tt.pdu)

			allocs := testing.AllocsPerRun(100, func() {
				err = encodeTestPDU(t, encoder, got, tt.pdu)
			})
			require.NoError(t, err)
			require.Equal(t, want, got, "%T", tt.pdu)
			require.Equal(t, float64(0), allocs, "%T", tt.pdu)

			head := make([]byte, HeaderLength)
			encoder.EncodeHeader(head, header)
			require.Equal(t, got[:HeaderLength], head, "%T", tt.pdu)

			*testOptionalParameters(testPDUBody(tt.pdu)) = OptionalParameters{{Tag: 0x0424, Value: []byte{0xaa, 0xbb}}}
			withTLV := make([]byte, len(got)+6)
			require.NoError(t, encodeTestPDU(t, encoder, withTLV, tt.pdu), "%T with TLV", tt.pdu)
			require.Equal(t, []byte{0x04, 0x24, 0x00, 0x02, 0xaa, 0xbb}, withTLV[len(got):], "%T with TLV", tt.pdu)
			*testOptionalParameters(testPDUBody(tt.pdu)) = nil
		}
	}
}

func TestEncodeQuerySmWithTLV(t *testing.T) {
	body := QuerySmBody{MessageID: "id", SourceAddrTon: 1, SourceAddrNpi: 2, SourceAddr: "123"}
	body.OptionalParameters = OptionalParameters{{Tag: 0x0424, Length: 99, Value: []byte{0xaa, 0xbb}}}
	pdu := NewQuerySmPDU(EsmeROK, 42, body)
	want, err := hex.DecodeString("0000001f00000003000000000000002a69640001023132330004240002aabb")
	require.NoError(t, err)
	encoder := NewEncoder(V34)
	got := make([]byte, int(pdu.Header.CommandLength))
	for range 2 {
		require.NoError(t, encoder.EncodeQuerySm(got, pdu))
		require.Equal(t, want, got)
	}
}

func TestEncodeSubmitMultiDestinations(t *testing.T) {
	pdu := NewSubmitMultiPDU(EsmeROK, 0, SubmitMultiBody{
		DestAddresses: []DestAddress{
			{DestFlag: DestFlagSme, DestAddrTon: 1, DestAddrNpi: 2, DestinationAddr: "123"},
			{DestFlag: DestFlagDistList, DlName: "list"},
		},
		ShortMessage: []byte("hi"),
	})
	want, err := hex.DecodeString("000000000201010231323300026c69737400000000000000000000026869")
	require.NoError(t, err)
	encoder := NewEncoder(V34)
	got := make([]byte, int(pdu.Header.CommandLength))
	require.NoError(t, encoder.EncodeSubmitMulti(got, pdu))
	require.Equal(t, want, got[16:])
	require.Equal(t, uint32(16+len(want)), binary.BigEndian.Uint32(got[:4]))
	require.Equal(t, uint32(len(want)), pdu.Header.CommandLength-HeaderLength)
	pdu.Body.DestAddresses[0].DestFlag = 3
	require.Error(t, encoder.EncodeSubmitMulti(make([]byte, pdu.Header.CommandLength), pdu))
}

func TestEncodeUnsupportedCommandVersion(t *testing.T) {
	tests := []struct {
		version Version
		command uint32
	}{
		{V34, 0},
		{V50, 0},
		{V34, 0xffffffff},
		{V50, 0xffffffff},
		{0, SubmitSm},
		{0x35, SubmitSm},
		{0x51, BroadcastSm},
	}
	for _, tt := range tests {
		pdu := &SubmitSmPDU{Header: Header{CommandID: tt.command, CommandLength: 123, CommandStatus: 8, SequenceNumber: 42}}
		before := pdu.Header
		err := NewEncoder(tt.version).EncodeSubmitSm(make([]byte, HeaderLength), pdu)
		require.ErrorIs(t, err, ErrUnsupportedVersion, "version %x, command %x", tt.version, tt.command)
		require.Equal(t, before, pdu.Header, "version %x, command %x", tt.version, tt.command)
	}
}

func TestEncodeBufferReuse(t *testing.T) {
	pdu := NewQuerySmPDU(EsmeROK, 42, QuerySmBody{MessageID: "id", SourceAddrTon: 1, SourceAddrNpi: 2, SourceAddr: "123"})
	want, err := hex.DecodeString("0000001900000003000000000000002a696400010231323300")
	require.NoError(t, err)
	encoder := NewEncoder(V34)
	buf := bytes.Repeat([]byte{0xff}, 64)
	require.NoError(t, encoder.EncodeQuerySm(buf[:len(want)], pdu))
	require.Equal(t, want, buf[:len(want)])
	require.Equal(t, bytes.Repeat([]byte{0xff}, 64-len(want)), buf[len(want):])

	short := NewQuerySmPDU(EsmeROK, 42, QuerySmBody{MessageID: "id", SourceAddrTon: 1, SourceAddrNpi: 2, SourceAddr: "1"})
	shorter := buf[:int(short.Header.CommandLength)]
	require.NoError(t, encoder.EncodeQuerySm(shorter, short))
	require.Equal(t, uint32(len(shorter)), binary.BigEndian.Uint32(shorter[:4]))
	require.Equal(t, []byte("id\x00\x01\x021\x00"), shorter[HeaderLength:])
}
