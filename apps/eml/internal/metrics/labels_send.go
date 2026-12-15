package metrics

type SendKind int

const (
	SendKindNew SendKind = iota
	SendKindReply
	SendKindReplyAll
	SendKindForward
)

func (k SendKind) String() string {
	switch k {
	case SendKindNew:
		return "new"
	case SendKindReply:
		return "reply"
	case SendKindReplyAll:
		return "reply_all"
	case SendKindForward:
		return "forward"
	}

	return "unknown"
}

func allSendKinds() []SendKind {
	return []SendKind{SendKindNew, SendKindReply, SendKindReplyAll, SendKindForward}
}

type SendOutcome int

const (
	SendOutcomeSuccess SendOutcome = iota
	SendOutcomeError
)

func (o SendOutcome) String() string {
	switch o {
	case SendOutcomeSuccess:
		return "success"
	case SendOutcomeError:
		return "error"
	}

	return "unknown"
}

func allSendOutcomes() []SendOutcome {
	return []SendOutcome{SendOutcomeSuccess, SendOutcomeError}
}
