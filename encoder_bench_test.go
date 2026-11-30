package smpp

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func BenchmarkEncodeSubmitSm(b *testing.B) {
	body := SubmitSmBody{
		SourceAddr:      "12345",
		DestinationAddr: "79991234567",
		ShortMessage:    make([]byte, 140),
	}
	body.OptionalParameters = OptionalParameters{{Tag: 0x0204, Value: []byte{0, 1}}}
	pdu := NewSubmitSmPDU(EsmeROK, 0, body)
	encoder := NewEncoder(V34)
	packet := make([]byte, int(pdu.Header.CommandLength))
	var err error
	b.ReportAllocs()
	b.SetBytes(int64(pdu.Header.CommandLength))
	for b.Loop() {
		err = encoder.EncodeSubmitSm(packet, pdu)
	}
	require.NoError(b, err)
	require.Len(b, packet, int(pdu.Header.CommandLength))
}

func BenchmarkEncodeHeader(b *testing.B) {
	header := Header{
		CommandLength:  195,
		CommandID:      SubmitSm,
		SequenceNumber: 42,
	}
	encoder := NewEncoder(V34)
	packet := make([]byte, HeaderLength)
	b.ReportAllocs()
	b.SetBytes(HeaderLength)
	for b.Loop() {
		encoder.EncodeHeader(packet, header)
	}
	require.Len(b, packet, HeaderLength)
}
