package smpp

func commandLength(header Header, bodyLen int) uint32 {
	if header.IsErrorResponse() {
		return HeaderLength
	}

	return uint32(HeaderLength + bodyLen)
}

func optionalParametersLen(params OptionalParameters) int {
	n := 0

	for _, p := range params {
		n += 4 + len(p.Value)
	}

	return n
}

// NewGenericNackPDU returns a PDU with the given status, sequence number and body.
func NewGenericNackPDU(commandStatus, sequenceNumber uint32, body GenericNackBody) *GenericNackPDU {
	pdu := &GenericNackPDU{
		Header: Header{
			CommandID:      GenericNack,
			CommandStatus:  commandStatus,
			SequenceNumber: sequenceNumber,
		},
		Body: body,
	}
	pdu.Header.CommandLength = commandLength(
		pdu.Header,
		optionalParametersLen(body.OptionalParameters),
	)

	return pdu
}

// NewBindReceiverPDU returns a PDU with the given status, sequence number and body.
func NewBindReceiverPDU(commandStatus, sequenceNumber uint32, body BindReceiverBody) *BindReceiverPDU {
	pdu := &BindReceiverPDU{
		Header: Header{
			CommandID:      BindReceiver,
			CommandStatus:  commandStatus,
			SequenceNumber: sequenceNumber,
		},
		Body: body,
	}

	bodyLen := len(body.SystemID) +
		len(body.Password) +
		len(body.SystemType) +
		len(body.AddressRange) + 7 +
		optionalParametersLen(body.OptionalParameters)
	pdu.Header.CommandLength = commandLength(pdu.Header, bodyLen)

	return pdu
}

// NewBindReceiverRespPDU returns a PDU with the given status, sequence number and body.
func NewBindReceiverRespPDU(commandStatus, sequenceNumber uint32, body BindReceiverRespBody) *BindReceiverRespPDU {
	pdu := &BindReceiverRespPDU{
		Header: Header{
			CommandID:      BindReceiverResp,
			CommandStatus:  commandStatus,
			SequenceNumber: sequenceNumber,
		},
		Body: body,
	}

	bodyLen := len(body.SystemID) + 1 +
		optionalParametersLen(body.OptionalParameters)
	pdu.Header.CommandLength = commandLength(pdu.Header, bodyLen)

	return pdu
}

// NewBindTransmitterPDU returns a PDU with the given status, sequence number and body.
func NewBindTransmitterPDU(commandStatus, sequenceNumber uint32, body BindTransmitterBody) *BindTransmitterPDU {
	pdu := &BindTransmitterPDU{
		Header: Header{
			CommandID:      BindTransmitter,
			CommandStatus:  commandStatus,
			SequenceNumber: sequenceNumber,
		},
		Body: body,
	}

	bodyLen := len(body.SystemID) +
		len(body.Password) +
		len(body.SystemType) +
		len(body.AddressRange) + 7 +
		optionalParametersLen(body.OptionalParameters)
	pdu.Header.CommandLength = commandLength(pdu.Header, bodyLen)

	return pdu
}

// NewBindTransmitterRespPDU returns a PDU with the given status, sequence number and body.
func NewBindTransmitterRespPDU(commandStatus, sequenceNumber uint32, body BindTransmitterRespBody) *BindTransmitterRespPDU {
	pdu := &BindTransmitterRespPDU{
		Header: Header{
			CommandID:      BindTransmitterResp,
			CommandStatus:  commandStatus,
			SequenceNumber: sequenceNumber,
		},
		Body: body,
	}

	bodyLen := len(body.SystemID) + 1 +
		optionalParametersLen(body.OptionalParameters)
	pdu.Header.CommandLength = commandLength(pdu.Header, bodyLen)

	return pdu
}

// NewQuerySmPDU returns a PDU with the given status, sequence number and body.
func NewQuerySmPDU(commandStatus, sequenceNumber uint32, body QuerySmBody) *QuerySmPDU {
	pdu := &QuerySmPDU{
		Header: Header{
			CommandID:      QuerySm,
			CommandStatus:  commandStatus,
			SequenceNumber: sequenceNumber,
		},
		Body: body,
	}

	bodyLen := len(body.MessageID) +
		len(body.SourceAddr) + 4 +
		optionalParametersLen(body.OptionalParameters)
	pdu.Header.CommandLength = commandLength(pdu.Header, bodyLen)

	return pdu
}

// NewQuerySmRespPDU returns a PDU with the given status, sequence number and body.
func NewQuerySmRespPDU(commandStatus, sequenceNumber uint32, body QuerySmRespBody) *QuerySmRespPDU {
	pdu := &QuerySmRespPDU{
		Header: Header{
			CommandID:      QuerySmResp,
			CommandStatus:  commandStatus,
			SequenceNumber: sequenceNumber,
		},
		Body: body,
	}

	bodyLen := len(body.MessageID) +
		len(body.FinalDate) + 4 +
		optionalParametersLen(body.OptionalParameters)
	pdu.Header.CommandLength = commandLength(pdu.Header, bodyLen)

	return pdu
}

// NewSubmitSmPDU returns a PDU with the given status, sequence number and body.
func NewSubmitSmPDU(commandStatus, sequenceNumber uint32, body SubmitSmBody) *SubmitSmPDU {
	body.SmLength = uint8(len(body.ShortMessage))

	pdu := &SubmitSmPDU{
		Header: Header{
			CommandID:      SubmitSm,
			CommandStatus:  commandStatus,
			SequenceNumber: sequenceNumber,
		},
		Body: body,
	}

	bodyLen := len(body.ServiceType) +
		len(body.SourceAddr) +
		len(body.DestinationAddr) +
		len(body.ScheduleDeliveryTime) +
		len(body.ValidityPeriod) +
		len(body.ShortMessage) + 17 +
		optionalParametersLen(body.OptionalParameters)
	pdu.Header.CommandLength = commandLength(pdu.Header, bodyLen)

	return pdu
}

// NewSubmitSmRespPDU returns a PDU with the given status, sequence number and body.
func NewSubmitSmRespPDU(commandStatus, sequenceNumber uint32, body SubmitSmRespBody) *SubmitSmRespPDU {
	pdu := &SubmitSmRespPDU{
		Header: Header{
			CommandID:      SubmitSmResp,
			CommandStatus:  commandStatus,
			SequenceNumber: sequenceNumber,
		},
		Body: body,
	}

	bodyLen := len(body.MessageID) + 1 +
		optionalParametersLen(body.OptionalParameters)
	pdu.Header.CommandLength = commandLength(pdu.Header, bodyLen)

	return pdu
}

// NewDeliverSmPDU returns a PDU with the given status, sequence number and body.
func NewDeliverSmPDU(commandStatus, sequenceNumber uint32, body DeliverSmBody) *DeliverSmPDU {
	body.SmLength = uint8(len(body.ShortMessage))

	pdu := &DeliverSmPDU{
		Header: Header{
			CommandID:      DeliverSm,
			CommandStatus:  commandStatus,
			SequenceNumber: sequenceNumber,
		},
		Body: body,
	}

	bodyLen := len(body.ServiceType) +
		len(body.SourceAddr) +
		len(body.DestinationAddr) +
		len(body.ScheduleDeliveryTime) +
		len(body.ValidityPeriod) +
		len(body.ShortMessage) + 17 +
		optionalParametersLen(body.OptionalParameters)
	pdu.Header.CommandLength = commandLength(pdu.Header, bodyLen)

	return pdu
}

// NewDeliverSmRespPDU returns a PDU with the given status, sequence number and body.
func NewDeliverSmRespPDU(commandStatus, sequenceNumber uint32, body DeliverSmRespBody) *DeliverSmRespPDU {
	pdu := &DeliverSmRespPDU{
		Header: Header{
			CommandID:      DeliverSmResp,
			CommandStatus:  commandStatus,
			SequenceNumber: sequenceNumber,
		},
		Body: body,
	}

	bodyLen := len(body.MessageID) + 1 +
		optionalParametersLen(body.OptionalParameters)
	pdu.Header.CommandLength = commandLength(pdu.Header, bodyLen)

	return pdu
}

// NewUnbindPDU returns a PDU with the given status, sequence number and body.
func NewUnbindPDU(commandStatus, sequenceNumber uint32, body UnbindBody) *UnbindPDU {
	pdu := &UnbindPDU{
		Header: Header{
			CommandID:      Unbind,
			CommandStatus:  commandStatus,
			SequenceNumber: sequenceNumber,
		},
		Body: body,
	}
	pdu.Header.CommandLength = commandLength(pdu.Header, optionalParametersLen(body.OptionalParameters))

	return pdu
}

// NewUnbindRespPDU returns a PDU with the given status, sequence number and body.
func NewUnbindRespPDU(commandStatus, sequenceNumber uint32, body UnbindRespBody) *UnbindRespPDU {
	pdu := &UnbindRespPDU{
		Header: Header{
			CommandID:      UnbindResp,
			CommandStatus:  commandStatus,
			SequenceNumber: sequenceNumber,
		},
		Body: body,
	}

	pdu.Header.CommandLength = commandLength(
		pdu.Header,
		optionalParametersLen(body.OptionalParameters),
	)

	return pdu
}

// NewReplaceSmPDU returns a PDU with the given status, sequence number and body.
func NewReplaceSmPDU(commandStatus, sequenceNumber uint32, body ReplaceSmBody) *ReplaceSmPDU {
	body.SmLength = uint8(len(body.ShortMessage))

	pdu := &ReplaceSmPDU{
		Header: Header{
			CommandID:      ReplaceSm,
			CommandStatus:  commandStatus,
			SequenceNumber: sequenceNumber,
		},
		Body: body,
	}

	bodyLen := len(body.MessageID) +
		len(body.SourceAddr) +
		len(body.ScheduleDeliveryTime) +
		len(body.ValidityPeriod) +
		len(body.ShortMessage) + 9 +
		optionalParametersLen(body.OptionalParameters)
	pdu.Header.CommandLength = commandLength(pdu.Header, bodyLen)

	return pdu
}

// NewReplaceSmRespPDU returns a PDU with the given status, sequence number and body.
func NewReplaceSmRespPDU(commandStatus, sequenceNumber uint32, body ReplaceSmRespBody) *ReplaceSmRespPDU {
	pdu := &ReplaceSmRespPDU{
		Header: Header{
			CommandID:      ReplaceSmResp,
			CommandStatus:  commandStatus,
			SequenceNumber: sequenceNumber,
		},
		Body: body,
	}
	pdu.Header.CommandLength = commandLength(
		pdu.Header,
		optionalParametersLen(body.OptionalParameters),
	)

	return pdu
}

// NewCancelSmPDU returns a PDU with the given status, sequence number and body.
func NewCancelSmPDU(commandStatus, sequenceNumber uint32, body CancelSmBody) *CancelSmPDU {
	pdu := &CancelSmPDU{
		Header: Header{
			CommandID:      CancelSm,
			CommandStatus:  commandStatus,
			SequenceNumber: sequenceNumber,
		},
		Body: body,
	}

	bodyLen := len(body.ServiceType) +
		len(body.MessageID) +
		len(body.SourceAddr) +
		len(body.DestinationAddr) + 8 +
		optionalParametersLen(body.OptionalParameters)
	pdu.Header.CommandLength = commandLength(pdu.Header, bodyLen)

	return pdu
}

// NewCancelSmRespPDU returns a PDU with the given status, sequence number and body.
func NewCancelSmRespPDU(commandStatus, sequenceNumber uint32, body CancelSmRespBody) *CancelSmRespPDU {
	pdu := &CancelSmRespPDU{
		Header: Header{
			CommandID:      CancelSmResp,
			CommandStatus:  commandStatus,
			SequenceNumber: sequenceNumber,
		},
		Body: body,
	}

	pdu.Header.CommandLength = commandLength(
		pdu.Header,
		optionalParametersLen(body.OptionalParameters),
	)

	return pdu
}

// NewBindTransceiverPDU returns a PDU with the given status, sequence number and body.
func NewBindTransceiverPDU(commandStatus, sequenceNumber uint32, body BindTransceiverBody) *BindTransceiverPDU {
	pdu := &BindTransceiverPDU{
		Header: Header{
			CommandID:      BindTransceiver,
			CommandStatus:  commandStatus,
			SequenceNumber: sequenceNumber,
		},
		Body: body,
	}

	bodyLen := len(body.SystemID) +
		len(body.Password) +
		len(body.SystemType) +
		len(body.AddressRange) + 7 +
		optionalParametersLen(body.OptionalParameters)
	pdu.Header.CommandLength = commandLength(pdu.Header, bodyLen)

	return pdu
}

// NewBindTransceiverRespPDU returns a PDU with the given status, sequence number and body.
func NewBindTransceiverRespPDU(commandStatus, sequenceNumber uint32, body BindTransceiverRespBody) *BindTransceiverRespPDU {
	pdu := &BindTransceiverRespPDU{
		Header: Header{
			CommandID:      BindTransceiverResp,
			CommandStatus:  commandStatus,
			SequenceNumber: sequenceNumber,
		},
		Body: body,
	}

	bodyLen := len(body.SystemID) + 1 +
		optionalParametersLen(body.OptionalParameters)
	pdu.Header.CommandLength = commandLength(pdu.Header, bodyLen)

	return pdu
}

// NewOutbindPDU returns a PDU with the given status, sequence number and body.
func NewOutbindPDU(commandStatus, sequenceNumber uint32, body OutbindBody) *OutbindPDU {
	pdu := &OutbindPDU{
		Header: Header{
			CommandID:      Outbind,
			CommandStatus:  commandStatus,
			SequenceNumber: sequenceNumber,
		},
		Body: body,
	}

	bodyLen := len(body.SystemID) +
		len(body.Password) + 2 +
		optionalParametersLen(body.OptionalParameters)
	pdu.Header.CommandLength = commandLength(pdu.Header, bodyLen)

	return pdu
}

// NewEnquireLinkPDU returns a PDU with the given status, sequence number and body.
func NewEnquireLinkPDU(commandStatus, sequenceNumber uint32, body EnquireLinkBody) *EnquireLinkPDU {
	pdu := &EnquireLinkPDU{
		Header: Header{
			CommandID:      EnquireLink,
			CommandStatus:  commandStatus,
			SequenceNumber: sequenceNumber,
		},
		Body: body,
	}

	pdu.Header.CommandLength = commandLength(
		pdu.Header,
		optionalParametersLen(body.OptionalParameters),
	)

	return pdu
}

// NewEnquireLinkRespPDU returns a PDU with the given status, sequence number and body.
func NewEnquireLinkRespPDU(commandStatus, sequenceNumber uint32, body EnquireLinkRespBody) *EnquireLinkRespPDU {
	pdu := &EnquireLinkRespPDU{
		Header: Header{
			CommandID:      EnquireLinkResp,
			CommandStatus:  commandStatus,
			SequenceNumber: sequenceNumber,
		},
		Body: body,
	}

	pdu.Header.CommandLength = commandLength(
		pdu.Header,
		optionalParametersLen(body.OptionalParameters),
	)

	return pdu
}

// NewSubmitMultiPDU returns a PDU with the given status, sequence number and body.
func NewSubmitMultiPDU(commandStatus, sequenceNumber uint32, body SubmitMultiBody) *SubmitMultiPDU {
	body.NumberOfDests = uint8(len(body.DestAddresses))
	body.SmLength = uint8(len(body.ShortMessage))

	pdu := &SubmitMultiPDU{
		Header: Header{
			CommandID:      SubmitMulti,
			CommandStatus:  commandStatus,
			SequenceNumber: sequenceNumber,
		},
		Body: body,
	}

	bodyLen := len(body.ServiceType) +
		len(body.SourceAddr) +
		len(body.ScheduleDeliveryTime) +
		len(body.ValidityPeriod) +
		len(body.ShortMessage) + 15 +
		optionalParametersLen(body.OptionalParameters)

	for _, d := range body.DestAddresses {
		bodyLen++

		switch d.DestFlag {
		case DestFlagSme:
			bodyLen += 3 + len(d.DestinationAddr)
		case DestFlagDistList:
			bodyLen += 1 + len(d.DlName)
		}
	}
	pdu.Header.CommandLength = commandLength(pdu.Header, bodyLen)

	return pdu
}

// NewSubmitMultiRespPDU returns a PDU with the given status, sequence number and body.
func NewSubmitMultiRespPDU(commandStatus, sequenceNumber uint32, body SubmitMultiRespBody) *SubmitMultiRespPDU {
	body.NoUnsuccess = uint8(len(body.UnsuccessSmes))

	pdu := &SubmitMultiRespPDU{
		Header: Header{
			CommandID:      SubmitMultiResp,
			CommandStatus:  commandStatus,
			SequenceNumber: sequenceNumber,
		},
		Body: body,
	}

	bodyLen := len(body.MessageID) + 2 +
		optionalParametersLen(body.OptionalParameters)

	for _, u := range body.UnsuccessSmes {
		bodyLen += 7 + len(u.DestinationAddr)
	}

	pdu.Header.CommandLength = commandLength(pdu.Header, bodyLen)

	return pdu
}

// NewAlertNotificationPDU returns a PDU with the given status, sequence number and body.
func NewAlertNotificationPDU(commandStatus, sequenceNumber uint32, body AlertNotificationBody) *AlertNotificationPDU {
	pdu := &AlertNotificationPDU{
		Header: Header{
			CommandID:      AlertNotification,
			CommandStatus:  commandStatus,
			SequenceNumber: sequenceNumber,
		},
		Body: body,
	}

	bodyLen := len(body.SourceAddr) +
		len(body.EsmeAddr) + 6 +
		optionalParametersLen(body.OptionalParameters)
	pdu.Header.CommandLength = commandLength(pdu.Header, bodyLen)

	return pdu
}

// NewDataSmPDU returns a PDU with the given status, sequence number and body.
func NewDataSmPDU(commandStatus, sequenceNumber uint32, body DataSmBody) *DataSmPDU {
	pdu := &DataSmPDU{
		Header: Header{
			CommandID:      DataSm,
			CommandStatus:  commandStatus,
			SequenceNumber: sequenceNumber,
		},
		Body: body,
	}

	bodyLen := len(body.ServiceType) +
		len(body.SourceAddr) +
		len(body.DestinationAddr) + 10 +
		optionalParametersLen(body.OptionalParameters)
	pdu.Header.CommandLength = commandLength(pdu.Header, bodyLen)

	return pdu
}

// NewDataSmRespPDU returns a PDU with the given status, sequence number and body.
func NewDataSmRespPDU(commandStatus, sequenceNumber uint32, body DataSmRespBody) *DataSmRespPDU {
	pdu := &DataSmRespPDU{
		Header: Header{
			CommandID:      DataSmResp,
			CommandStatus:  commandStatus,
			SequenceNumber: sequenceNumber,
		},
		Body: body,
	}

	bodyLen := len(body.MessageID) + 1 +
		optionalParametersLen(body.OptionalParameters)
	pdu.Header.CommandLength = commandLength(pdu.Header, bodyLen)

	return pdu
}

// NewBroadcastSmPDU returns a PDU with the given status, sequence number and body.
func NewBroadcastSmPDU(commandStatus, sequenceNumber uint32, body BroadcastSmBody) *BroadcastSmPDU {
	pdu := &BroadcastSmPDU{
		Header: Header{
			CommandID:      BroadcastSm,
			CommandStatus:  commandStatus,
			SequenceNumber: sequenceNumber,
		},
		Body: body,
	}

	bodyLen := len(body.ServiceType) +
		len(body.SourceAddr) +
		len(body.MessageID) +
		len(body.ScheduleDeliveryTime) +
		len(body.ValidityPeriod) + 11 +
		optionalParametersLen(body.OptionalParameters)
	pdu.Header.CommandLength = commandLength(pdu.Header, bodyLen)

	return pdu
}

// NewBroadcastSmRespPDU returns a PDU with the given status, sequence number and body.
func NewBroadcastSmRespPDU(commandStatus, sequenceNumber uint32, body BroadcastSmRespBody) *BroadcastSmRespPDU {
	pdu := &BroadcastSmRespPDU{
		Header: Header{
			CommandID:      BroadcastSmResp,
			CommandStatus:  commandStatus,
			SequenceNumber: sequenceNumber,
		},
		Body: body,
	}

	bodyLen := len(body.MessageID) + 1 +
		optionalParametersLen(body.OptionalParameters)
	pdu.Header.CommandLength = commandLength(pdu.Header, bodyLen)

	return pdu
}

// NewQueryBroadcastSmPDU returns a PDU with the given status, sequence number and body.
func NewQueryBroadcastSmPDU(commandStatus, sequenceNumber uint32, body QueryBroadcastSmBody) *QueryBroadcastSmPDU {
	pdu := &QueryBroadcastSmPDU{
		Header: Header{
			CommandID:      QueryBroadcastSm,
			CommandStatus:  commandStatus,
			SequenceNumber: sequenceNumber,
		},
		Body: body,
	}

	bodyLen := len(body.MessageID) +
		len(body.SourceAddr) + 4 +
		optionalParametersLen(body.OptionalParameters)
	pdu.Header.CommandLength = commandLength(pdu.Header, bodyLen)

	return pdu
}

// NewQueryBroadcastSmRespPDU returns a PDU with the given status, sequence number and body.
func NewQueryBroadcastSmRespPDU(commandStatus, sequenceNumber uint32, body QueryBroadcastSmRespBody) *QueryBroadcastSmRespPDU {
	pdu := &QueryBroadcastSmRespPDU{
		Header: Header{
			CommandID:      QueryBroadcastSmResp,
			CommandStatus:  commandStatus,
			SequenceNumber: sequenceNumber,
		},
		Body: body,
	}

	bodyLen := len(body.MessageID) + 1 +
		optionalParametersLen(body.OptionalParameters)
	pdu.Header.CommandLength = commandLength(pdu.Header, bodyLen)

	return pdu
}

// NewCancelBroadcastSmPDU returns a PDU with the given status, sequence number and body.
func NewCancelBroadcastSmPDU(commandStatus, sequenceNumber uint32, body CancelBroadcastSmBody) *CancelBroadcastSmPDU {
	pdu := &CancelBroadcastSmPDU{
		Header: Header{
			CommandID:      CancelBroadcastSm,
			CommandStatus:  commandStatus,
			SequenceNumber: sequenceNumber,
		},
		Body: body,
	}

	bodyLen := len(body.ServiceType) +
		len(body.MessageID) +
		len(body.SourceAddr) + 5 +
		optionalParametersLen(body.OptionalParameters)
	pdu.Header.CommandLength = commandLength(pdu.Header, bodyLen)

	return pdu
}

// NewCancelBroadcastSmRespPDU returns a PDU with the given status, sequence number and body.
func NewCancelBroadcastSmRespPDU(commandStatus, sequenceNumber uint32, body CancelBroadcastSmRespBody) *CancelBroadcastSmRespPDU {
	pdu := &CancelBroadcastSmRespPDU{
		Header: Header{
			CommandID:      CancelBroadcastSmResp,
			CommandStatus:  commandStatus,
			SequenceNumber: sequenceNumber,
		},
		Body: body,
	}

	pdu.Header.CommandLength = commandLength(
		pdu.Header,
		optionalParametersLen(body.OptionalParameters),
	)

	return pdu
}
