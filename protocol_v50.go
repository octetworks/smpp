package smpp

// SMPP v5.0 - 4.7.5 command_id.
const (
	// BroadcastSm - broadcast_sm request.
	BroadcastSm uint32 = 0x00000111
	// BroadcastSmResp - broadcast_sm response.
	BroadcastSmResp uint32 = 0x80000111
	// QueryBroadcastSm - query_broadcast_sm request.
	QueryBroadcastSm uint32 = 0x00000112
	// QueryBroadcastSmResp - query_broadcast_sm response.
	QueryBroadcastSmResp uint32 = 0x80000112
	// CancelBroadcastSm - cancel_broadcast_sm request.
	CancelBroadcastSm uint32 = 0x00000113
	// CancelBroadcastSmResp - cancel_broadcast_sm response.
	CancelBroadcastSmResp uint32 = 0x80000113
)

// supportedCommandsV50 lists the commands implemented for SMPP v5.0.
var supportedCommandsV50 = map[uint32]bool{
	GenericNack:           true,
	BindReceiver:          true,
	BindReceiverResp:      true,
	BindTransmitter:       true,
	BindTransmitterResp:   true,
	QuerySm:               true,
	QuerySmResp:           true,
	SubmitSm:              true,
	SubmitSmResp:          true,
	DeliverSm:             true,
	DeliverSmResp:         true,
	Unbind:                true,
	UnbindResp:            true,
	ReplaceSm:             true,
	ReplaceSmResp:         true,
	CancelSm:              true,
	CancelSmResp:          true,
	BindTransceiver:       true,
	BindTransceiverResp:   true,
	Outbind:               true,
	EnquireLink:           true,
	EnquireLinkResp:       true,
	SubmitMulti:           true,
	SubmitMultiResp:       true,
	AlertNotification:     true,
	DataSm:                true,
	DataSmResp:            true,
	BroadcastSm:           true,
	BroadcastSmResp:       true,
	QueryBroadcastSm:      true,
	QueryBroadcastSmResp:  true,
	CancelBroadcastSm:     true,
	CancelBroadcastSmResp: true,
}

// SMPP v5.0 - 4.7.6 command_status.
const (
	// EsmeRSerTypUnauth - ESME is not authorized to use the specified service_type.
	EsmeRSerTypUnauth uint32 = 0x00000100
	// EsmeRProhibited - ESME is prohibited from using the specified operation.
	EsmeRProhibited uint32 = 0x00000101
	// EsmeRSerTypUnavail - The specified service_type is unavailable.
	EsmeRSerTypUnavail uint32 = 0x00000102
	// EsmeRSerTypDenied - The specified service_type is denied.
	EsmeRSerTypDenied uint32 = 0x00000103
	// EsmeRInvDCS - Invalid data coding scheme.
	EsmeRInvDCS uint32 = 0x00000104
	// EsmeRInvSrcAdrSubunit - Source address subunit is invalid.
	EsmeRInvSrcAdrSubunit uint32 = 0x00000105
	// EsmeRInvDstAdrSubunit - Destination address subunit is invalid.
	EsmeRInvDstAdrSubunit uint32 = 0x00000106
	// EsmeRInvBroadcastFrequencyInterval - Broadcast frequency interval is invalid.
	EsmeRInvBroadcastFrequencyInterval uint32 = 0x00000107
	// EsmeRInvBroadcastAliasName - Broadcast alias name is invalid.
	EsmeRInvBroadcastAliasName uint32 = 0x00000108
	// EsmeRInvBroadcastAreaFormat - Broadcast area format is invalid.
	EsmeRInvBroadcastAreaFormat uint32 = 0x00000109
	// EsmeRInvNumBroadcastAreas - Number of broadcast areas is invalid.
	EsmeRInvNumBroadcastAreas uint32 = 0x0000010A
	// EsmeRInvBroadcastContentType - Broadcast content type is invalid.
	EsmeRInvBroadcastContentType uint32 = 0x0000010B
	// EsmeRInvBroadcastMessageClass - Broadcast message class is invalid.
	EsmeRInvBroadcastMessageClass uint32 = 0x0000010C
	// EsmeRBroadcastFail - broadcast_sm operation failed.
	EsmeRBroadcastFail uint32 = 0x0000010D
	// EsmeRBroadcastQueryFail - query_broadcast_sm operation failed.
	EsmeRBroadcastQueryFail uint32 = 0x0000010E
	// EsmeRBroadcastCancelFail - cancel_broadcast_sm operation failed.
	EsmeRBroadcastCancelFail uint32 = 0x0000010F
	// EsmeRInvBroadcastRep - Number of repeated broadcasts is invalid.
	EsmeRInvBroadcastRep uint32 = 0x00000110
	// EsmeRInvBroadcastServiceGroup - Broadcast service group is invalid.
	EsmeRInvBroadcastServiceGroup uint32 = 0x00000111
	// EsmeRInvBroadcastChannelIndicator - Broadcast channel indicator is invalid.
	EsmeRInvBroadcastChannelIndicator uint32 = 0x00000112
)

// SMPP v5.0 - 4.8.1 TLV tags.
const (
	// CongestionStateTLV - congestion_state TLV.
	CongestionStateTLV uint16 = 0x0428
	// BroadcastChannelIndicatorTLV - broadcast_channel_indicator TLV.
	BroadcastChannelIndicatorTLV uint16 = 0x0600
	// BroadcastContentTypeTLV - broadcast_content_type TLV.
	BroadcastContentTypeTLV uint16 = 0x0601
	// BroadcastContentTypeInfoTLV - broadcast_content_type_info TLV.
	BroadcastContentTypeInfoTLV uint16 = 0x0602
	// BroadcastMessageClassTLV - broadcast_message_class TLV.
	BroadcastMessageClassTLV uint16 = 0x0603
	// BroadcastRepNumTLV - broadcast_rep_num TLV.
	BroadcastRepNumTLV uint16 = 0x0604
	// BroadcastFrequencyIntervalTLV - broadcast_frequency_interval TLV.
	BroadcastFrequencyIntervalTLV uint16 = 0x0605
	// BroadcastAreaIdentifierTLV - broadcast_area_identifier TLV.
	BroadcastAreaIdentifierTLV uint16 = 0x0606
	// BroadcastErrorStatusTLV - broadcast_error_status TLV.
	BroadcastErrorStatusTLV uint16 = 0x0607
	// BroadcastAreaSuccessTLV - broadcast_area_success TLV.
	BroadcastAreaSuccessTLV uint16 = 0x0608
	// BroadcastEndTimeTLV - broadcast_end_time TLV.
	BroadcastEndTimeTLV uint16 = 0x0609
	// BroadcastServiceGroupTLV - broadcast_service_group TLV.
	BroadcastServiceGroupTLV uint16 = 0x060A
	// BillingIdentificationTLV - billing_identification TLV.
	BillingIdentificationTLV uint16 = 0x060B
	// SourceNetworkIDTLV - source_network_id TLV.
	SourceNetworkIDTLV uint16 = 0x060D
	// DestNetworkIDTLV - dest_network_id TLV.
	DestNetworkIDTLV uint16 = 0x060E
	// SourceNodeIDTLV - source_node_id TLV.
	SourceNodeIDTLV uint16 = 0x060F
	// DestNodeIDTLV - dest_node_id TLV.
	DestNodeIDTLV uint16 = 0x0610
	// DestAddrNPResolutionTLV - dest_addr_np_resolution TLV.
	DestAddrNPResolutionTLV uint16 = 0x0611
	// DestAddrNPInformationTLV - dest_addr_np_information TLV.
	DestAddrNPInformationTLV uint16 = 0x0612
	// DestAddrNPCountryTLV - dest_addr_np_country TLV.
	DestAddrNPCountryTLV uint16 = 0x0613
)

// SMPP v5.0 - 4.7.15 message_state.
const (
	// StateScheduled - The message is scheduled.
	StateScheduled uint32 = 0
	// StateSkipped - The message was accepted but not transmitted.
	StateSkipped uint32 = 9
)

// SMPP v5.0 - 4.7.19 priority_flag.
const (
	// PriorityFlag4 - Background priority (GSM cell broadcast).
	PriorityFlag4 uint32 = 0x04
)

// SMPP v5.0 - 4.7.21 registered_delivery.
const (
	// RegDeliverySmscSuccess - MC delivery receipt requested only on success.
	RegDeliverySmscSuccess uint32 = 0x03
)

// SMPP v5.0 renames of SMPP v3.4 constants.
const (
	// EsmeRInvTLVStream - v5.0 name for EsmeRInvOptParStream.
	EsmeRInvTLVStream = EsmeRInvOptParStream
	// EsmeRTLVNotAllwd - v5.0 name for EsmeROptParNotAllwd.
	EsmeRTLVNotAllwd = EsmeROptParNotAllwd
	// EsmeRInvTLVLen - v5.0 name for EsmeRInvParLen.
	EsmeRInvTLVLen = EsmeRInvParLen
	// EsmeRMissingTLV - v5.0 name for EsmeRMissingOptParam.
	EsmeRMissingTLV = EsmeRMissingOptParam
	// EsmeRInvTLVVal - v5.0 name for EsmeRInvOptParamVal.
	EsmeRInvTLVVal = EsmeRInvOptParamVal
	// DestPortTLV - v5.0 name for DestinationPortTLV.
	DestPortTLV = DestinationPortTLV
)
