package smpp

// HeaderLength is the size of the SMPP PDU header in bytes.
const HeaderLength = 16

// ResponseMask identifies the response bit in an SMPP command ID.
const ResponseMask uint32 = 0x80000000

// Header is the fixed 16-byte SMPP PDU header.
type Header struct {
	CommandLength  uint32
	CommandID      uint32
	CommandStatus  uint32
	SequenceNumber uint32
}

// IsErrorResponse reports whether the header belongs to a response with a non-zero status.
func (h Header) IsErrorResponse() bool {
	return h.CommandID&ResponseMask != 0 && h.CommandStatus != EsmeROK
}

// OptionalParameter is an SMPP optional parameter (TLV).
type OptionalParameter struct {
	Tag    uint16
	Length uint16
	Value  []byte
}

// OptionalParameters is a list of SMPP optional parameters.
type OptionalParameters []OptionalParameter

// BindTransmitterBody is a PDU body.
type BindTransmitterBody struct {
	SystemID         string
	Password         string
	SystemType       string
	InterfaceVersion uint8
	AddrTon          uint8
	AddrNpi          uint8
	AddressRange     string

	OptionalParameters OptionalParameters
}

// BindTransmitterRespBody is a PDU body.
type BindTransmitterRespBody struct {
	SystemID string

	OptionalParameters OptionalParameters
}

// BindReceiverBody is a PDU body.
type BindReceiverBody struct {
	SystemID         string
	Password         string
	SystemType       string
	InterfaceVersion uint8
	AddrTon          uint8
	AddrNpi          uint8
	AddressRange     string

	OptionalParameters OptionalParameters
}

// BindReceiverRespBody is a PDU body.
type BindReceiverRespBody struct {
	SystemID string

	OptionalParameters OptionalParameters
}

// BindTransceiverBody is a PDU body.
type BindTransceiverBody struct {
	SystemID         string
	Password         string
	SystemType       string
	InterfaceVersion uint8
	AddrTon          uint8
	AddrNpi          uint8
	AddressRange     string

	OptionalParameters OptionalParameters
}

// BindTransceiverRespBody is a PDU body.
type BindTransceiverRespBody struct {
	SystemID string

	OptionalParameters OptionalParameters
}

// OutbindBody is a PDU body.
type OutbindBody struct {
	SystemID string
	Password string

	OptionalParameters OptionalParameters
}

// UnbindBody is a PDU body.
type UnbindBody struct {
	OptionalParameters OptionalParameters
}

// UnbindRespBody is a PDU body.
type UnbindRespBody struct {
	OptionalParameters OptionalParameters
}

// GenericNackBody is a PDU body.
type GenericNackBody struct {
	OptionalParameters OptionalParameters
}

// EnquireLinkBody is a PDU body.
type EnquireLinkBody struct {
	OptionalParameters OptionalParameters
}

// EnquireLinkRespBody is a PDU body.
type EnquireLinkRespBody struct {
	OptionalParameters OptionalParameters
}

// SubmitSmBody is a PDU body.
type SubmitSmBody struct {
	ServiceType          string
	SourceAddrTon        uint8
	SourceAddrNpi        uint8
	SourceAddr           string
	DestAddrTon          uint8
	DestAddrNpi          uint8
	DestinationAddr      string
	EsmClass             uint8
	ProtocolID           uint8
	PriorityFlag         uint8
	ScheduleDeliveryTime string
	ValidityPeriod       string
	RegisteredDelivery   uint8
	ReplaceIfPresentFlag uint8
	DataCoding           uint8
	SmDefaultMsgID       uint8
	SmLength             uint8
	ShortMessage         []byte

	OptionalParameters OptionalParameters
}

// SubmitSmRespBody is a PDU body.
type SubmitSmRespBody struct {
	MessageID string

	OptionalParameters OptionalParameters
}

// SubmitMultiBody is a PDU body.
type SubmitMultiBody struct {
	ServiceType          string
	SourceAddrTon        uint8
	SourceAddrNpi        uint8
	SourceAddr           string
	NumberOfDests        uint8
	DestAddresses        []DestAddress
	EsmClass             uint8
	ProtocolID           uint8
	PriorityFlag         uint8
	ScheduleDeliveryTime string
	ValidityPeriod       string
	RegisteredDelivery   uint8
	ReplaceIfPresentFlag uint8
	DataCoding           uint8
	SmDefaultMsgID       uint8
	SmLength             uint8
	ShortMessage         []byte

	OptionalParameters OptionalParameters
}

// DestAddress is a destination address used by submit_multi.
type DestAddress struct {
	DestFlag        uint8
	DestAddrTon     uint8
	DestAddrNpi     uint8
	DestinationAddr string
	DlName          string
}

// SubmitMultiRespBody is a PDU body.
type SubmitMultiRespBody struct {
	MessageID     string
	NoUnsuccess   uint8
	UnsuccessSmes []UnsuccessSme

	OptionalParameters OptionalParameters
}

// UnsuccessSme is an unsuccessful submit_multi destination.
type UnsuccessSme struct {
	DestAddrTon     uint8
	DestAddrNpi     uint8
	DestinationAddr string
	ErrorStatusCode uint32
}

// DeliverSmBody is a PDU body.
type DeliverSmBody struct {
	ServiceType          string
	SourceAddrTon        uint8
	SourceAddrNpi        uint8
	SourceAddr           string
	DestAddrTon          uint8
	DestAddrNpi          uint8
	DestinationAddr      string
	EsmClass             uint8
	ProtocolID           uint8
	PriorityFlag         uint8
	ScheduleDeliveryTime string
	ValidityPeriod       string
	RegisteredDelivery   uint8
	ReplaceIfPresentFlag uint8
	DataCoding           uint8
	SmDefaultMsgID       uint8
	SmLength             uint8
	ShortMessage         []byte

	OptionalParameters OptionalParameters
}

// DeliverSmRespBody is a PDU body.
type DeliverSmRespBody struct {
	MessageID string

	OptionalParameters OptionalParameters
}

// DataSmBody is a PDU body.
type DataSmBody struct {
	ServiceType        string
	SourceAddrTon      uint8
	SourceAddrNpi      uint8
	SourceAddr         string
	DestAddrTon        uint8
	DestAddrNpi        uint8
	DestinationAddr    string
	EsmClass           uint8
	RegisteredDelivery uint8
	DataCoding         uint8

	OptionalParameters OptionalParameters
}

// DataSmRespBody is a PDU body.
type DataSmRespBody struct {
	MessageID string

	OptionalParameters OptionalParameters
}

// QuerySmBody is a PDU body.
type QuerySmBody struct {
	MessageID     string
	SourceAddrTon uint8
	SourceAddrNpi uint8
	SourceAddr    string

	OptionalParameters OptionalParameters
}

// QuerySmRespBody is a PDU body.
type QuerySmRespBody struct {
	MessageID    string
	FinalDate    string
	MessageState uint8
	ErrorCode    uint8

	OptionalParameters OptionalParameters
}

// CancelSmBody is a PDU body.
type CancelSmBody struct {
	ServiceType     string
	MessageID       string
	SourceAddrTon   uint8
	SourceAddrNpi   uint8
	SourceAddr      string
	DestAddrTon     uint8
	DestAddrNpi     uint8
	DestinationAddr string

	OptionalParameters OptionalParameters
}

// CancelSmRespBody is a PDU body.
type CancelSmRespBody struct {
	OptionalParameters OptionalParameters
}

// ReplaceSmBody is a PDU body.
type ReplaceSmBody struct {
	MessageID            string
	SourceAddrTon        uint8
	SourceAddrNpi        uint8
	SourceAddr           string
	ScheduleDeliveryTime string
	ValidityPeriod       string
	RegisteredDelivery   uint8
	SmDefaultMsgID       uint8
	SmLength             uint8
	ShortMessage         []byte

	OptionalParameters OptionalParameters
}

// ReplaceSmRespBody is a PDU body.
type ReplaceSmRespBody struct {
	OptionalParameters OptionalParameters
}

// AlertNotificationBody is a PDU body.
type AlertNotificationBody struct {
	SourceAddrTon uint8
	SourceAddrNpi uint8
	SourceAddr    string
	EsmeAddrTon   uint8
	EsmeAddrNpi   uint8
	EsmeAddr      string

	OptionalParameters OptionalParameters
}

// BroadcastSmBody is a PDU body.
type BroadcastSmBody struct {
	ServiceType          string
	SourceAddrTon        uint8
	SourceAddrNpi        uint8
	SourceAddr           string
	MessageID            string
	PriorityFlag         uint8
	ScheduleDeliveryTime string
	ValidityPeriod       string
	ReplaceIfPresentFlag uint8
	DataCoding           uint8
	SmDefaultMsgID       uint8

	OptionalParameters OptionalParameters
}

// BroadcastSmRespBody is a PDU body.
type BroadcastSmRespBody struct {
	MessageID string

	OptionalParameters OptionalParameters
}

// QueryBroadcastSmBody is a PDU body.
type QueryBroadcastSmBody struct {
	MessageID     string
	SourceAddrTon uint8
	SourceAddrNpi uint8
	SourceAddr    string

	OptionalParameters OptionalParameters
}

// QueryBroadcastSmRespBody is a PDU body.
type QueryBroadcastSmRespBody struct {
	MessageID string

	OptionalParameters OptionalParameters
}

// CancelBroadcastSmBody is a PDU body.
type CancelBroadcastSmBody struct {
	ServiceType   string
	MessageID     string
	SourceAddrTon uint8
	SourceAddrNpi uint8
	SourceAddr    string

	OptionalParameters OptionalParameters
}

// CancelBroadcastSmRespBody is a PDU body.
type CancelBroadcastSmRespBody struct {
	OptionalParameters OptionalParameters
}

// GenericNackPDU is a generic_nack PDU.
type GenericNackPDU struct {
	Header Header
	Body   GenericNackBody
}

// BindReceiverPDU is a bind_receiver PDU.
type BindReceiverPDU struct {
	Header Header
	Body   BindReceiverBody
}

// BindReceiverRespPDU is a bind_receiver_resp PDU.
type BindReceiverRespPDU struct {
	Header Header
	Body   BindReceiverRespBody
}

// BindTransmitterPDU is a bind_transmitter PDU.
type BindTransmitterPDU struct {
	Header Header
	Body   BindTransmitterBody
}

// BindTransmitterRespPDU is a bind_transmitter_resp PDU.
type BindTransmitterRespPDU struct {
	Header Header
	Body   BindTransmitterRespBody
}

// QuerySmPDU is a query_sm PDU.
type QuerySmPDU struct {
	Header Header
	Body   QuerySmBody
}

// QuerySmRespPDU is a query_sm_resp PDU.
type QuerySmRespPDU struct {
	Header Header
	Body   QuerySmRespBody
}

// SubmitSmPDU is a submit_sm PDU.
type SubmitSmPDU struct {
	Header Header
	Body   SubmitSmBody
}

// SubmitSmRespPDU is a submit_sm_resp PDU.
type SubmitSmRespPDU struct {
	Header Header
	Body   SubmitSmRespBody
}

// DeliverSmPDU is a deliver_sm PDU.
type DeliverSmPDU struct {
	Header Header
	Body   DeliverSmBody
}

// DeliverSmRespPDU is a deliver_sm_resp PDU.
type DeliverSmRespPDU struct {
	Header Header
	Body   DeliverSmRespBody
}

// UnbindPDU is an unbind PDU.
type UnbindPDU struct {
	Header Header
	Body   UnbindBody
}

// UnbindRespPDU is an unbind_resp PDU.
type UnbindRespPDU struct {
	Header Header
	Body   UnbindRespBody
}

// ReplaceSmPDU is a replace_sm PDU.
type ReplaceSmPDU struct {
	Header Header
	Body   ReplaceSmBody
}

// ReplaceSmRespPDU is a replace_sm_resp PDU.
type ReplaceSmRespPDU struct {
	Header Header
	Body   ReplaceSmRespBody
}

// CancelSmPDU is a cancel_sm PDU.
type CancelSmPDU struct {
	Header Header
	Body   CancelSmBody
}

// CancelSmRespPDU is a cancel_sm_resp PDU.
type CancelSmRespPDU struct {
	Header Header
	Body   CancelSmRespBody
}

// BindTransceiverPDU is a bind_transceiver PDU.
type BindTransceiverPDU struct {
	Header Header
	Body   BindTransceiverBody
}

// BindTransceiverRespPDU is a bind_transceiver_resp PDU.
type BindTransceiverRespPDU struct {
	Header Header
	Body   BindTransceiverRespBody
}

// OutbindPDU is an outbind PDU.
type OutbindPDU struct {
	Header Header
	Body   OutbindBody
}

// EnquireLinkPDU is an enquire_link PDU.
type EnquireLinkPDU struct {
	Header Header
	Body   EnquireLinkBody
}

// EnquireLinkRespPDU is an enquire_link_resp PDU.
type EnquireLinkRespPDU struct {
	Header Header
	Body   EnquireLinkRespBody
}

// SubmitMultiPDU is a submit_multi PDU.
type SubmitMultiPDU struct {
	Header Header
	Body   SubmitMultiBody
}

// SubmitMultiRespPDU is a submit_multi_resp PDU.
type SubmitMultiRespPDU struct {
	Header Header
	Body   SubmitMultiRespBody
}

// AlertNotificationPDU is an alert_notification PDU.
type AlertNotificationPDU struct {
	Header Header
	Body   AlertNotificationBody
}

// DataSmPDU is a data_sm PDU.
type DataSmPDU struct {
	Header Header
	Body   DataSmBody
}

// DataSmRespPDU is a data_sm_resp PDU.
type DataSmRespPDU struct {
	Header Header
	Body   DataSmRespBody
}

// BroadcastSmPDU is an SMPP v5.0 broadcast_sm PDU.
type BroadcastSmPDU struct {
	Header Header
	Body   BroadcastSmBody
}

// BroadcastSmRespPDU is an SMPP v5.0 broadcast_sm_resp PDU.
type BroadcastSmRespPDU struct {
	Header Header
	Body   BroadcastSmRespBody
}

// QueryBroadcastSmPDU is an SMPP v5.0 query_broadcast_sm PDU.
type QueryBroadcastSmPDU struct {
	Header Header
	Body   QueryBroadcastSmBody
}

// QueryBroadcastSmRespPDU is an SMPP v5.0 query_broadcast_sm_resp PDU.
type QueryBroadcastSmRespPDU struct {
	Header Header
	Body   QueryBroadcastSmRespBody
}

// CancelBroadcastSmPDU is an SMPP v5.0 cancel_broadcast_sm PDU.
type CancelBroadcastSmPDU struct {
	Header Header
	Body   CancelBroadcastSmBody
}

// CancelBroadcastSmRespPDU is an SMPP v5.0 cancel_broadcast_sm_resp PDU.
type CancelBroadcastSmRespPDU struct {
	Header Header
	Body   CancelBroadcastSmRespBody
}
