package smpp_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/octetworks/smpp"
)

func TestTypedCodecAPI(t *testing.T) {
	body := smpp.SubmitSmBody{ShortMessage: []byte("hello")}
	pdu := smpp.NewSubmitSmPDU(smpp.EsmeROK, 1, body)

	wire := make([]byte, int(pdu.Header.CommandLength))
	require.NoError(t, smpp.NewEncoder(smpp.V34).EncodeSubmitSm(wire, pdu))

	var header smpp.Header
	decoder := smpp.NewDecoder(smpp.V34)
	require.NoError(t, decoder.DecodeHeader(&header, wire))

	var decoded smpp.SubmitSmPDU
	require.NoError(t, decoder.DecodeSubmitSm(&decoded, header, wire))
	require.Equal(t, header, decoded.Header)
	require.Equal(t, body.ShortMessage, decoded.Body.ShortMessage)
}
