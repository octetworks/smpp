package smpp

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCodecTLVLengthBoundaries(t *testing.T) {
	for _, size := range []int{0, 1, 255, 256, 65535} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			payload := make([]byte, size)
			for i := range payload {
				payload[i] = byte(i)
			}
			body := DataSmBody{}
			body.OptionalParameters = OptionalParameters{
				{Tag: 0x7ffe, Value: payload},
				{Tag: MessagePayloadTLV, Value: []byte{0, 0xff}},
				{Tag: 0x7ffe, Value: []byte{}},
			}
			source := NewDataSmPDU(EsmeROK, 0x7fffffff, body)
			encoder := NewEncoder(V50)
			wire := make([]byte, int(source.Header.CommandLength))
			require.NoError(t, encoder.EncodeDataSm(wire, source))
			// data_sm has ten mandatory octets when all fields are empty.
			require.Equal(t, uint16(size), binary.BigEndian.Uint16(wire[28:30]))
			require.Len(t, wire, 40+size)
			header, decoded, err := decodeFrame(t, NewDecoder(V50), wire)
			require.NoError(t, err)
			params := *testOptionalParameters(decoded)
			require.Len(t, params, 3)
			require.Equal(t, uint16(0x7ffe), params[0].Tag)
			require.Equal(t, uint16(size), params[0].Length)
			require.Equal(t, payload, params[0].Value)
			require.Equal(t, MessagePayloadTLV, params[1].Tag)
			require.Equal(t, []byte{0, 0xff}, params[1].Value)
			require.Equal(t, uint16(0x7ffe), params[2].Tag)
			require.Empty(t, params[2].Value)
			if size != 0 {
				require.Same(t, &wire[30], &params[0].Value[0])
			}
			require.Equal(t, wire, encodeFrame(t, V50, header, decoded))
		})
	}
}

func TestCodecShortMessageBoundaries(t *testing.T) {
	for _, size := range []int{0, 1, 253, 254} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			payload := make([]byte, size)
			for i := range payload {
				payload[i] = byte(i)
			}
			tests := []struct {
				source       any
				lengthOffset int
			}{
				{NewSubmitSmPDU(EsmeROK, 1, SubmitSmBody{ShortMessage: payload}), 32},
				{NewDeliverSmPDU(EsmeROK, 1, DeliverSmBody{ShortMessage: payload}), 32},
				{NewReplaceSmPDU(EsmeROK, 1, ReplaceSmBody{ShortMessage: payload}), 24},
				{NewSubmitMultiPDU(EsmeROK, 1, SubmitMultiBody{ShortMessage: payload}), 30},
			}
			for _, tt := range tests {
				wire := make([]byte, int(testPDUHeader(tt.source).CommandLength))
				err := encodeTestPDU(t, NewEncoder(V34), wire, tt.source)
				require.NoError(t, err)
				require.Equal(t, byte(size), wire[tt.lengthOffset], "%T", tt.source)
				require.Equal(t, payload, wire[tt.lengthOffset+1:])
				header, body, err := decodeFrame(t, NewDecoder(V34), wire)
				require.NoError(t, err)
				require.Equal(t, wire, encodeFrame(t, V34, header, body))
			}
		})
	}
}

func TestDecodeUnsuccessfulList(t *testing.T) {
	encoder := NewEncoder(V34)
	for _, count := range []int{0, 1, 255, 1, 0, 255} {
		entries := make([]UnsuccessSme, count)
		for i := range entries {
			entries[i] = UnsuccessSme{DestAddrTon: 1, DestAddrNpi: 2, DestinationAddr: fmt.Sprint(i), ErrorStatusCode: uint32(i) + 0x01020300}
		}
		source := NewSubmitMultiRespPDU(EsmeROK, 7, SubmitMultiRespBody{MessageID: "id", UnsuccessSmes: entries})
		wire := make([]byte, int(source.Header.CommandLength))
		require.NoError(t, encoder.EncodeSubmitMultiResp(wire, source))
		require.Equal(t, byte(count), wire[19])
		header, decodedBody, err := decodeFrame(t, NewDecoder(V34), wire)
		require.NoError(t, err)
		body := decodedBody.(*SubmitMultiRespBody)
		require.Len(t, body.UnsuccessSmes, count)
		for i := range entries {
			require.Equal(t, entries[i], body.UnsuccessSmes[i])
		}
		require.Equal(t, wire, encodeFrame(t, V34, header, decodedBody))
	}
}

func TestCodecIndependentWireExamples(t *testing.T) {
	tests := []struct {
		name, hex string
		source    any
	}{
		{"bind_receiver", "0000001b0000000100000000000000016964007077000034010100",
			NewBindReceiverPDU(EsmeROK, 1, BindReceiverBody{SystemID: "id", Password: "pw", InterfaceVersion: 0x34, AddrTon: 1, AddrNpi: 1})},
		{"submit_multi_resp", "0000001c800000210000000000000007696400010102310001020304",
			NewSubmitMultiRespPDU(EsmeROK, 7, SubmitMultiRespBody{MessageID: "id", NoUnsuccess: 1, UnsuccessSmes: []UnsuccessSme{{DestAddrTon: 1, DestAddrNpi: 2, DestinationAddr: "1", ErrorStatusCode: 0x01020304}}})},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			wire, err := hex.DecodeString(tt.hex)
			require.NoError(t, err)
			encoded := make([]byte, int(testPDUHeader(tt.source).CommandLength))
			err = encodeTestPDU(t, NewEncoder(V34), encoded, tt.source)
			require.NoError(t, err)
			require.Equal(t, wire, encoded)
			header, body, err := decodeFrame(t, NewDecoder(V34), wire)
			require.NoError(t, err)
			require.Equal(t, testPDUHeader(tt.source), header)
			require.Equal(t, testPDUBody(tt.source), body)
		})
	}
}

func TestCodecSharedInstances(t *testing.T) {
	encoder := NewEncoder(V34)
	decoder := NewDecoder(V34)
	for worker := range 16 {
		t.Run(fmt.Sprint(worker), func(t *testing.T) {
			t.Parallel()
			source := NewSubmitSmPDU(EsmeROK, uint32(worker+1), SubmitSmBody{SourceAddr: fmt.Sprint(worker), ShortMessage: bytes.Repeat([]byte{byte(worker)}, 140)})
			for range 50 {
				wire := make([]byte, int(source.Header.CommandLength))
				require.NoError(t, encoder.EncodeSubmitSm(wire, source))
				header, body, err := decodeFrame(t, decoder, wire)
				require.NoError(t, err)
				require.Equal(t, source.Header, header)
				require.Equal(t, source.Body.ShortMessage, body.(*SubmitSmBody).ShortMessage)
				require.Equal(t, source.Body.SourceAddr, body.(*SubmitSmBody).SourceAddr)
			}
		})
	}
}

func TestDecodeDestinationList(t *testing.T) {
	encoder := NewEncoder(V34)
	for _, count := range []int{1, 255, 1, 255} {
		entries := make([]DestAddress, count)
		for i := range entries {
			if i%2 == 0 {
				entries[i] = DestAddress{DestFlag: DestFlagSme, DestAddrTon: 1, DestAddrNpi: 2, DestinationAddr: fmt.Sprint(i)}
			} else {
				entries[i] = DestAddress{DestFlag: DestFlagDistList, DlName: fmt.Sprint(i)}
			}
		}
		source := NewSubmitMultiPDU(EsmeROK, 7, SubmitMultiBody{DestAddresses: entries})
		wire := make([]byte, int(source.Header.CommandLength))
		require.NoError(t, encoder.EncodeSubmitMulti(wire, source))
		require.Equal(t, byte(count), wire[20])
		header, body, err := decodeFrame(t, NewDecoder(V34), wire)
		require.NoError(t, err)
		require.Equal(t, entries, body.(*SubmitMultiBody).DestAddresses)
		require.Equal(t, wire, encodeFrame(t, V34, header, body))
	}
}
