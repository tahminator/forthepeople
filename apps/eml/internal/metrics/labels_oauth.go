package metrics

type OAuthGrantType int

const (
	OAuthGrantAuthorizationCode OAuthGrantType = iota
	OAuthGrantRefreshToken
)

func (g OAuthGrantType) String() string {
	switch g {
	case OAuthGrantAuthorizationCode:
		return "authorization_code"
	case OAuthGrantRefreshToken:
		return "refresh_token"
	}

	return "unknown"
}

func allOAuthGrantTypes() []OAuthGrantType {
	return []OAuthGrantType{OAuthGrantAuthorizationCode, OAuthGrantRefreshToken}
}

type OAuthOutcome int

const (
	OAuthOutcomeSuccess OAuthOutcome = iota
	OAuthOutcomeInvalidRequest
	OAuthOutcomeInvalidClient
	OAuthOutcomeInvalidGrant
	OAuthOutcomeReuseDetected
	OAuthOutcomeError
)

func (o OAuthOutcome) String() string {
	switch o {
	case OAuthOutcomeSuccess:
		return "success"
	case OAuthOutcomeInvalidRequest:
		return "invalid_request"
	case OAuthOutcomeInvalidClient:
		return "invalid_client"
	case OAuthOutcomeInvalidGrant:
		return "invalid_grant"
	case OAuthOutcomeReuseDetected:
		return "reuse_detected"
	case OAuthOutcomeError:
		return "error"
	}

	return "unknown"
}

func allOAuthOutcomes() []OAuthOutcome {
	return []OAuthOutcome{
		OAuthOutcomeSuccess,
		OAuthOutcomeInvalidRequest,
		OAuthOutcomeInvalidClient,
		OAuthOutcomeInvalidGrant,
		OAuthOutcomeReuseDetected,
		OAuthOutcomeError,
	}
}

type ClientSource int

const (
	ClientSourceMetadataDocument ClientSource = iota
	ClientSourceRegistered
)

func (c ClientSource) String() string {
	switch c {
	case ClientSourceMetadataDocument:
		return "metadata_document"
	case ClientSourceRegistered:
		return "registered"
	}

	return "unknown"
}

func allClientSources() []ClientSource {
	return []ClientSource{ClientSourceMetadataDocument, ClientSourceRegistered}
}

type ConsentDecision int

const (
	ConsentApproved ConsentDecision = iota
	ConsentDenied
)

func (d ConsentDecision) String() string {
	switch d {
	case ConsentApproved:
		return "approved"
	case ConsentDenied:
		return "denied"
	}

	return "unknown"
}

func allConsentDecisions() []ConsentDecision {
	return []ConsentDecision{ConsentApproved, ConsentDenied}
}

type MCPTool int

const (
	ToolListMailboxes MCPTool = iota
	ToolSearchMessages
	ToolGetThread
	ToolUnreadCounts
	ToolCreateDraft
	ToolUpdateDraft
	ToolSendEmail
	ToolSendDraft
)

func (t MCPTool) String() string {
	switch t {
	case ToolListMailboxes:
		return "list_mailboxes"
	case ToolSearchMessages:
		return "search_messages"
	case ToolGetThread:
		return "get_thread"
	case ToolUnreadCounts:
		return "unread_counts"
	case ToolCreateDraft:
		return "create_draft"
	case ToolUpdateDraft:
		return "update_draft"
	case ToolSendEmail:
		return "send_email"
	case ToolSendDraft:
		return "send_draft"
	}

	return "unknown"
}

func AllMCPTools() []MCPTool {
	return []MCPTool{
		ToolListMailboxes,
		ToolSearchMessages,
		ToolGetThread,
		ToolUnreadCounts,
		ToolCreateDraft,
		ToolUpdateDraft,
		ToolSendEmail,
		ToolSendDraft,
	}
}

type ToolOutcome int

const (
	ToolOutcomeSuccess ToolOutcome = iota
	ToolOutcomeInvalidParams
	ToolOutcomeNotFound
	ToolOutcomeError
)

func (o ToolOutcome) String() string {
	switch o {
	case ToolOutcomeSuccess:
		return "success"
	case ToolOutcomeInvalidParams:
		return "invalid_params"
	case ToolOutcomeNotFound:
		return "not_found"
	case ToolOutcomeError:
		return "error"
	}

	return "unknown"
}

func allToolOutcomes() []ToolOutcome {
	return []ToolOutcome{ToolOutcomeSuccess, ToolOutcomeInvalidParams, ToolOutcomeNotFound, ToolOutcomeError}
}
