package smpp

// Command ids - SMPP v3.4 - 5.1.2.1 page 110-111.
const (
	GenericNack         uint32 = 0x80000000
	BindReceiver        uint32 = 0x00000001
	BindReceiverResp    uint32 = 0x80000001
	BindTransmitter     uint32 = 0x00000002
	BindTransmitterResp uint32 = 0x80000002
	QuerySm             uint32 = 0x00000003
	QuerySmResp         uint32 = 0x80000003
	SubmitSm            uint32 = 0x00000004
	SubmitSmResp        uint32 = 0x80000004
	DeliverSm           uint32 = 0x00000005
	DeliverSmResp       uint32 = 0x80000005
	Unbind              uint32 = 0x00000006
	UnbindResp          uint32 = 0x80000006
	ReplaceSm                  = 0x00000007
	ReplaceSmResp              = 0x80000007
	CancelSm            uint32 = 0x00000008
	CancelSmResp        uint32 = 0x80000008
	BindTransceiver     uint32 = 0x00000009
	BindTransceiverResp uint32 = 0x80000009
	Outbind             uint32 = 0x0000000B
	EnquireLink         uint32 = 0x00000015
	EnquireLinkResp     uint32 = 0x80000015
	SubmitMulti         uint32 = 0x00000021
	SubmitMultiResp     uint32 = 0x80000021
	AlertNotification   uint32 = 0x00000102
	DataSm              uint32 = 0x00000103
	DataSmResp          uint32 = 0x80000103
)

// supportedCommandsV34 lists the commands implemented for SMPP v3.4.
var supportedCommandsV34 = map[uint32]bool{
	GenericNack:         true,
	BindReceiver:        true,
	BindReceiverResp:    true,
	BindTransmitter:     true,
	BindTransmitterResp: true,
	QuerySm:             true,
	QuerySmResp:         true,
	SubmitSm:            true,
	SubmitSmResp:        true,
	DeliverSm:           true,
	DeliverSmResp:       true,
	Unbind:              true,
	UnbindResp:          true,
	ReplaceSm:           true,
	ReplaceSmResp:       true,
	CancelSm:            true,
	CancelSmResp:        true,
	BindTransceiver:     true,
	BindTransceiverResp: true,
	Outbind:             true,
	EnquireLink:         true,
	EnquireLinkResp:     true,
	SubmitMulti:         true,
	SubmitMultiResp:     true,
	AlertNotification:   true,
	DataSm:              true,
	DataSmResp:          true,
}

// Command status - SMPP v3.4 - 5.1.3 page 112-114.
const (
	// EsmeROK - No Error.
	EsmeROK uint32 = 0x00000000
	// EsmeRInvMsgLen - Message Length is invalid.
	EsmeRInvMsgLen uint32 = 0x00000001
	// EsmeRInvCmdLen - Command Length is invalid.
	EsmeRInvCmdLen uint32 = 0x00000002
	// EsmeRInvCmdID - Invalid Command ID.
	EsmeRInvCmdID uint32 = 0x00000003
	// EsmeRInvBndSts - Incorrect BIND Status for given command.
	EsmeRInvBndSts uint32 = 0x00000004
	// EsmeRAlyBnd - ESME Already in Bound State.
	EsmeRAlyBnd uint32 = 0x00000005
	// EsmeRInvPrtFlg - Invalid Priority Flag.
	EsmeRInvPrtFlg uint32 = 0x00000006
	// EsmeRInvRegDlvFlg - Invalid Registered Delivery Flag.
	EsmeRInvRegDlvFlg uint32 = 0x00000007
	// EsmeRSysErr - System Error.
	EsmeRSysErr uint32 = 0x00000008
	// EsmeRInvSrcAdr - Invalid Source Address.
	EsmeRInvSrcAdr uint32 = 0x0000000A
	// EsmeRInvDstAdr - Invalid Dest Addr.
	EsmeRInvDstAdr uint32 = 0x0000000B
	// EsmeRInvMsgID - Message ID is invalid.
	EsmeRInvMsgID uint32 = 0x0000000C
	// EsmeRBindFail - Bind Failed.
	EsmeRBindFail uint32 = 0x0000000D
	// EsmeRInvPaswd - Invalid Password.
	EsmeRInvPaswd uint32 = 0x0000000E
	// EsmeRInvSysID - Invalid System ID.
	EsmeRInvSysID uint32 = 0x0000000F
	// EsmeRCancelFail - Cancel SM Failed.
	EsmeRCancelFail uint32 = 0x00000011
	// EsmeRReplaceFail - Replace SM Failed.
	EsmeRReplaceFail uint32 = 0x00000013
	// EsmeRMsgQFul - Message Queue Full.
	EsmeRMsgQFul uint32 = 0x00000014
	// EsmeRInvSerTyp - Invalid Service Type.
	EsmeRInvSerTyp uint32 = 0x00000015
	// EsmeRInvNumDests - Invalid number of destinations.
	EsmeRInvNumDests uint32 = 0x00000033
	// EsmeRInvDlName - Invalid Distribution List name.
	EsmeRInvDlName uint32 = 0x00000034
	// EsmeRInvDestFlag - Destination flag (submit_multi).
	EsmeRInvDestFlag uint32 = 0x00000040
	// EsmeRInvSubRep - Invalid ‘submit with replace’ request (i.e. submit_sm with replace_if_present_flag set).
	EsmeRInvSubRep uint32 = 0x00000042
	// EsmeRInvEsmClass - Invalid esm_class field data.
	EsmeRInvEsmClass uint32 = 0x00000043
	// EsmeRCntSubDl - Cannot Submit to Distribution List.
	EsmeRCntSubDl uint32 = 0x00000044
	// EsmeRSubmitFail - submit_sm or submit_multi failed.
	EsmeRSubmitFail uint32 = 0x00000045
	// EsmeRInvSrcTon - Invalid Source address TON.
	EsmeRInvSrcTon uint32 = 0x00000048
	// EsmeRInvSrcNpi - Invalid Source address NPI.
	EsmeRInvSrcNpi uint32 = 0x00000049
	// EsmeRInvDstTon - Invalid Destination address TON.
	EsmeRInvDstTon uint32 = 0x00000050
	// EsmeRInvDstNpi - Invalid Destination address NPI.
	EsmeRInvDstNpi uint32 = 0x00000051
	// EsmeRInvSysTyp - Invalid system_type field.
	EsmeRInvSysTyp uint32 = 0x00000053
	// EsmeRInvRepFlag - Invalid replace_if_present flag.
	EsmeRInvRepFlag uint32 = 0x00000054
	// EsmeRInvNumMsgs - Invalid number of messages.
	EsmeRInvNumMsgs uint32 = 0x00000055
	// EsmeRThrottled - Throttling error (ESME has exceeded allowed message limits).
	EsmeRThrottled uint32 = 0x00000058
	// EsmeRInvSched - Invalid Scheduled Delivery Time.
	EsmeRInvSched uint32 = 0x00000061
	// EsmeRInvExpiry - Invalid message (Expiry time).
	EsmeRInvExpiry uint32 = 0x00000062
	// EsmeRInvDftMsgID - Predefined Message Invalid or Not Found.
	EsmeRInvDftMsgID uint32 = 0x00000063
	// EsmeRxTAPPN - ESME Receiver Temporary App Error Code.
	EsmeRxTAPPN uint32 = 0x00000064
	// EsmeRxPAPPN - ESME Receiver Permanent App Error Code.
	EsmeRxPAPPN uint32 = 0x00000065
	// EsmeRxRAPPN - ESME Receiver Reject Message Error Code.
	EsmeRxRAPPN uint32 = 0x00000066
	// EsmeRQueryFail - query_sm request failed.
	EsmeRQueryFail uint32 = 0x00000067
	// EsmeRInvOptParStream - Error in the optional part of the PDU Body.
	EsmeRInvOptParStream uint32 = 0x000000C0
	// EsmeROptParNotAllwd - Optional Parameter not allowed.
	EsmeROptParNotAllwd uint32 = 0x000000C1
	// EsmeRInvParLen - Invalid Parameter Length.
	EsmeRInvParLen uint32 = 0x000000C2
	// EsmeRMissingOptParam - Expected Optional Parameter missing.
	EsmeRMissingOptParam uint32 = 0x000000C3
	// EsmeRInvOptParamVal - Invalid Optional Parameter Value.
	EsmeRInvOptParamVal uint32 = 0x000000C4
	// EsmeRDeliveryFailure - Delivery Failure (data_sm_resp).
	EsmeRDeliveryFailure uint32 = 0x000000FE
	// EsmeRUnknownErr - Unknown Error.
	EsmeRUnknownErr uint32 = 0x000000FF
)

// EsmeRInvEsmSubmit is a deprecated alias for EsmeRInvEsmClass.
// Deprecated: use EsmeRInvEsmClass.
const EsmeRInvEsmSubmit = EsmeRInvEsmClass

// EsmeRUnknownMo Command status - Vendor specific.
const (
	EsmeRUnknownMo uint32 = 0x553
)

// SMPP v3.4 - 5.2.5 page 117.
const (
	TonUnknown          = 0x00
	TonInternational    = 0x01
	TonNational         = 0x02
	TonNetworkSpecific  = 0x03
	TonSubscriberNumber = 0x04
	TonAlphanumeric     = 0x05
	TonAbbreviated      = 0x06
)

// SMPP v3.4 - 5.2.6 page 118.
const (
	NpiUnknown   = 0x00
	NpiE164      = 0x01
	NpiData      = 0x03
	NpiTelex     = 0x04
	NpiE212      = 0x06
	NpiNational  = 0x08
	NpiPrivate   = 0x09
	NpiErmes     = 0x0a
	NpiInternet  = 0x0e
	NpiWapClient = 0x12
)

// ESM bits 1-0 - SMPP v3.4 - 5.2.12 page 121-122.
const (
	EsmSubmitModeDatagram        = 0x01
	EsmSubmitModeForward         = 0x02
	EsmSubmitModeStoreAndForward = 0x03
)

// ESM bits 5-2.
const (
	EsmSubmitDefault = 0x00
	// EsmSubmitBinary is a deprecated constant; 0x04 is not a valid submit_sm message type.
	// Deprecated: use EsmDeliverSmscReceipt for deliver_sm.
	EsmSubmitBinary       = 0x04
	EsmSubmitTypeEsmeDAck = 0x08
	EsmSubmitTypeEsmeUAck = 0x10
	EsmDeliverSmscReceipt = 0x04
	EsmDeliverSmeAck      = 0x08
	EsmDeliverUAck        = 0x10
	EsmDeliverConvAbort   = 0x18
	// EsmDeliverIdn - Intermediate delivery notification.
	EsmDeliverIdn = 0x20
)

// ESM bits 7-6.
const (
	EsmUDHINone = 0x00
	EsmUDHI     = 0x40
	// EsmUDHIDLR is a deprecated constant; 0x04 is the SMSC delivery receipt type, not a UDHI value.
	// Deprecated: use EsmDeliverSmscReceipt or EsmUDHI.
	EsmUDHIDLR   = 0x04
	EsmReplyPath = 0x80
	// EsmUDHIAndReplyPath - UDHI and Reply Path are both set.
	EsmUDHIAndReplyPath = 0xC0
)

// SMPP v3.4 - 5.2.14 page 123.
const (
	PriorityFlag0 = 0x00
	PriorityFlag1 = 0x01
	PriorityFlag2 = 0x02
	PriorityFlag3 = 0x03
)

// SMPP v3.4 - 5.2.17 page 124.
const (
	RegDeliveryNo = 0x00
	// RegDeliverySmscBoth - Both success and failure.
	RegDeliverySmscBoth   = 0x01
	RegDeliverySmscFailed = 0x02
	RegDeliverySmeDAck    = 0x04
	RegDeliverySmeUAck    = 0x08
	// RegDeliverySmeBoth - Both SME delivery and manual/user acknowledgement requested.
	RegDeliverySmeBoth = 0x0C
	// RegDeliveryIdn - Intermediate notification.
	RegDeliveryIdn = 0x10
)

// SMPP v3.4 - 5.2.18 page 125.
const (
	ReplaceNo  = 0x00
	ReplaceYes = 0x01
)

// SMPP v3.4 - 5.2.19 page 126.
const (
	// DataCodingDefault - SMSC default alphabet (MC-specific in SMPP v5.0).
	DataCodingDefault = 0
	// DataCodingIA5 - IA5 (CCITT T.50)/ASCII (ANSI X3.4).
	DataCodingIA5         = 1
	DataCodingBinaryAlias = 2
	// DataCodingISO88591 - Latin 1.
	DataCodingISO88591 = 3
	DataCodingBinary   = 4
	DataCodingJIS      = 5
	// DataCodingISO88595 - Cyrillic.
	DataCodingISO88595 = 6
	// DataCodingISO88598 - Latin/Hebrew.
	DataCodingISO88598 = 7
	// DataCodingUCS2 - UCS-2BE (Big Endian).
	DataCodingUCS2      = 8
	DataCodingPictogram = 9
	// DataCodingISO2022JP - Music codes.
	DataCodingISO2022JP = 10
	// DataCodingKanji - Extended Kanji JIS.
	DataCodingKanji   = 13
	DataCodingKSC5601 = 14
	// DataCodingUTF16BE is a non-standard value; 0x0F is reserved in SMPP v3.4 and v5.0.
	DataCodingUTF16BE = 15
)

// NoUserDataSm SMPP v3.4 - 5.2.21 page 128.
const (
	NoUserDataSm = 0x00
)

// SMPP v3.4 - 5.2.25 page 129.
const (
	DestFlagSme      = 1
	DestFlagDistList = 2
)

// SMPP v3.4 - 5.2.28 page 130.
const (
	StateEnroute       = 1
	StateDelivered     = 2
	StateExpired       = 3
	StateDeleted       = 4
	StateUndeliverable = 5
	StateAccepted      = 6
	StateUnknown       = 7
	StateRejected      = 8
)

// SMPP v3.4 - 5.2.28 page 132.
const (
	DestAddrSubunitTLV          uint16 = 0x0005
	DestNetworkTypeTLV          uint16 = 0x0006
	DestBearerTypeTLV           uint16 = 0x0007
	DestTelematicsIDTLV         uint16 = 0x0008
	SourceAddrSubunitTLV        uint16 = 0x000D
	SourceNetworkTypeTLV        uint16 = 0x000E
	SourceBearerTypeTLV         uint16 = 0x000F
	SourceTelematicsIDTLV       uint16 = 0x0010
	QosTimeToLiveTLV            uint16 = 0x0017
	PayloadTypeTLV              uint16 = 0x0019
	AdditionalStatusInfoTextTLV uint16 = 0x001D
	ReceiptedMessageIDTLV       uint16 = 0x001E
	MsMsgWaitFacilitiesTLV      uint16 = 0x0030
	PrivacyIndicatorTLV         uint16 = 0x0201
	SourceSubaddressTLV         uint16 = 0x0202
	DestSubaddressTLV           uint16 = 0x0203
	UserMessageReferenceTLV     uint16 = 0x0204
	UserResponseCodeTLV         uint16 = 0x0205
	SourcePortTLV               uint16 = 0x020A
	DestinationPortTLV          uint16 = 0x020B
	SarMsgRefNumTLV             uint16 = 0x020C
	LanguageIndicatorTLV        uint16 = 0x020D
	SarTotalSegmentsTLV         uint16 = 0x020E
	SarSegmentSeqNumTLV         uint16 = 0x020F
	ScInterfaceVersionTLV       uint16 = 0x0210
	CallbackNumPresIndTLV       uint16 = 0x0302
	CallbackNumATagTLV          uint16 = 0x0303
	NumberOfMessagesTLV         uint16 = 0x0304
	CallbackNumTLV              uint16 = 0x0381
	DpfResultTLV                uint16 = 0x0420
	SetDpfTLV                   uint16 = 0x0421
	MsAvailabilityStatusTLV     uint16 = 0x0422
	NetworkErrorCodeTLV         uint16 = 0x0423
	MessagePayloadTLV           uint16 = 0x0424
	DeliveryFailureReasonTLV    uint16 = 0x0425
	MoreMessagesToSendTLV       uint16 = 0x0426
	MessageStateTLV             uint16 = 0x0427
	UssdServiceOpTLV            uint16 = 0x0501
	DisplayTimeTLV              uint16 = 0x1201
	SmsSignalTLV                uint16 = 0x1203
	MsValidityTLV               uint16 = 0x1204
	AlertOnMessageDeliveryTLV   uint16 = 0x130C
	ItsReplyTypeTLV             uint16 = 0x1380
	ItsSessionInfoTLV           uint16 = 0x1383
)
