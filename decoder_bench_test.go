package smpp

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func BenchmarkDecodeSubmitSm(b *testing.B) {
	fixture := SubmitSmBody{
		SourceAddr:      "12345",
		DestinationAddr: "79991234567",
		ShortMessage:    make([]byte, 140),
	}
	fixture.OptionalParameters = OptionalParameters{{Tag: 0x0204, Value: []byte{0, 1}}}
	source := NewSubmitSmPDU(EsmeROK, 0, fixture)
	wire := make([]byte, int(source.Header.CommandLength))
	require.NoError(b, NewEncoder(V34).EncodeSubmitSm(wire, source))
	decoder := NewDecoder(V34)
	var header Header
	require.NoError(b, decoder.DecodeHeader(&header, wire))
	var decoded SubmitSmPDU
	var err error
	b.ReportAllocs()
	b.SetBytes(int64(len(wire)))
	for b.Loop() {
		err = decoder.DecodeSubmitSm(&decoded, header, wire)
	}
	require.NoError(b, err)
	require.Equal(b, fixture.ShortMessage, decoded.Body.ShortMessage)
}

func BenchmarkDecodeSubmitSmFreshPDU(b *testing.B) {
	fixture := SubmitSmBody{
		SourceAddr:      "12345",
		DestinationAddr: "79991234567",
		ShortMessage:    make([]byte, 140),
	}
	fixture.OptionalParameters = (OptionalParameters{{Tag: 0x0204, Value: []byte{0, 1}}})
	source := NewSubmitSmPDU(EsmeROK, 0, fixture)
	wire := make([]byte, int(source.Header.CommandLength))
	require.NoError(b, NewEncoder(V34).EncodeSubmitSm(wire, source))
	decoder := NewDecoder(V34)
	var header Header
	require.NoError(b, decoder.DecodeHeader(&header, wire))
	b.ReportAllocs()
	b.SetBytes(int64(len(wire)))
	var (
		decoded *SubmitSmPDU
		err     error
	)
	for b.Loop() {
		decoded = &SubmitSmPDU{}
		err = decoder.DecodeSubmitSm(decoded, header, wire)
	}
	require.NoError(b, err)
	require.Equal(b, fixture.ShortMessage, decoded.Body.ShortMessage)
}
