package smpp

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPDUCommandLength(t *testing.T) {
	request := NewSubmitSmPDU(EsmeROK, 1, SubmitSmBody{ShortMessage: []byte("hi")})
	require.Equal(t, uint32(35), request.Header.CommandLength)
	// The constructor stores a snapshot; later body changes do not update it.
	request.Body.OptionalParameters = OptionalParameters{{Tag: MessagePayloadTLV, Value: []byte{1, 2, 3}}}
	request.Body.ShortMessage = []byte("hey")
	require.Equal(t, uint32(35), request.Header.CommandLength)

	// A non-zero status does not suppress a request body.
	request = NewSubmitSmPDU(EsmeRSysErr, 1, SubmitSmBody{ShortMessage: []byte("hi")})
	require.Equal(t, uint32(35), request.Header.CommandLength)

	response := NewSubmitSmRespPDU(EsmeROK, 1, SubmitSmRespBody{MessageID: "id"})
	require.Equal(t, uint32(19), response.Header.CommandLength)
	response.Body.OptionalParameters = OptionalParameters{{Tag: AdditionalStatusInfoTextTLV, Value: []byte("ok\x00")}}
	require.Equal(t, uint32(19), response.Header.CommandLength)

	// Error responses omit mandatory fields. TLVs still count: operator SMSCs
	// attach vendor-specific diagnostics there even though the specification
	// defines no body for such responses.
	errorResponse := NewSubmitSmRespPDU(EsmeRSysErr, 1, SubmitSmRespBody{MessageID: "id"})
	require.Equal(t, uint32(HeaderLength), errorResponse.Header.CommandLength)

	errorBody := SubmitSmRespBody{MessageID: "id"}
	errorBody.OptionalParameters = OptionalParameters{{Tag: AdditionalStatusInfoTextTLV, Value: []byte("ok\x00")}}
	errorResponse = NewSubmitSmRespPDU(EsmeRSysErr, 1, errorBody)
	require.Equal(t, uint32(HeaderLength+7), errorResponse.Header.CommandLength)
	errorResponse.Body.OptionalParameters = nil
	require.Equal(t, uint32(HeaderLength+7), errorResponse.Header.CommandLength)
}

func TestPDUConstructorStoresBody(t *testing.T) {
	submit := SubmitSmBody{ShortMessage: []byte("hi"), SmLength: 42}
	require.Equal(t, submit, NewSubmitSmPDU(EsmeROK, 1, submit).Body)

	deliver := DeliverSmBody{ShortMessage: []byte("hi"), SmLength: 42}
	require.Equal(t, deliver, NewDeliverSmPDU(EsmeROK, 1, deliver).Body)

	replace := ReplaceSmBody{ShortMessage: []byte("hi"), SmLength: 42}
	require.Equal(t, replace, NewReplaceSmPDU(EsmeROK, 1, replace).Body)

	multi := SubmitMultiBody{ShortMessage: []byte("hi"), NumberOfDests: 42, SmLength: 43}
	require.Equal(t, multi, NewSubmitMultiPDU(EsmeROK, 1, multi).Body)

	multiResp := SubmitMultiRespBody{NoUnsuccess: 42}
	require.Equal(t, multiResp, NewSubmitMultiRespPDU(EsmeROK, 1, multiResp).Body)
}

func TestHeaderIsErrorResponse(t *testing.T) {
	tests := []struct {
		command, status uint32
		want            bool
	}{
		{SubmitSm, EsmeROK, false},
		{SubmitSm, EsmeRSysErr, false},
		{SubmitSmResp, EsmeROK, false},
		{SubmitSmResp, EsmeRSysErr, true},
		{GenericNack, EsmeRSysErr, true},
		{GenericNack, EsmeROK, false},
		{BroadcastSmResp, EsmeRInvMsgLen, true},
	}
	for _, tt := range tests {
		header := Header{CommandID: tt.command, CommandStatus: tt.status}
		require.Equal(t, tt.want, header.IsErrorResponse(), "command %x status %x", tt.command, tt.status)
	}
}
