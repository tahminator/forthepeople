package telemetry

type LoginOutcome int

const (
	LoginSuccess LoginOutcome = iota
	LoginNotAllowed
	LoginInvalidState
	LoginError
)

func (o LoginOutcome) String() string {
	switch o {
	case LoginSuccess:
		return "success"
	case LoginNotAllowed:
		return "not_allowed"
	case LoginInvalidState:
		return "invalid_state"
	case LoginError:
		return "error"
	}

	return "unknown"
}

func allLoginOutcomes() []LoginOutcome {
	return []LoginOutcome{LoginSuccess, LoginNotAllowed, LoginInvalidState, LoginError}
}

type CallOutcome int

const (
	CallSuccess CallOutcome = iota
	CallError
)

func (o CallOutcome) String() string {
	switch o {
	case CallSuccess:
		return "success"
	case CallError:
		return "error"
	}

	return "unknown"
}

func AllCallOutcomes() []CallOutcome {
	return []CallOutcome{CallSuccess, CallError}
}

type RouteGroup string

const (
	RouteGroupAPI    RouteGroup = "api"
	RouteGroupAuth   RouteGroup = "auth"
	RouteGroupDocs   RouteGroup = "docs"
	RouteGroupStatic RouteGroup = "static"
	RouteGroupMCP    RouteGroup = "mcp"
	RouteGroupOAuth  RouteGroup = "oauth"
)

func (g RouteGroup) String() string {
	return string(g)
}

func StandardRouteGroups() []RouteGroup {
	return []RouteGroup{RouteGroupAPI, RouteGroupAuth, RouteGroupDocs, RouteGroupStatic, RouteGroupMCP, RouteGroupOAuth}
}

type Method int

const (
	MethodGet Method = iota
	MethodPost
	MethodPut
	MethodPatch
	MethodDelete
	MethodOther
)

func (m Method) String() string {
	switch m {
	case MethodGet:
		return "get"
	case MethodPost:
		return "post"
	case MethodPut:
		return "put"
	case MethodPatch:
		return "patch"
	case MethodDelete:
		return "delete"
	case MethodOther:
		return "other"
	}

	return "unknown"
}

func allMethods() []Method {
	return []Method{MethodGet, MethodPost, MethodPut, MethodPatch, MethodDelete, MethodOther}
}

type StatusClass int

const (
	StatusClass1xx StatusClass = iota
	StatusClass2xx
	StatusClass3xx
	StatusClass4xx
	StatusClass5xx
)

func (c StatusClass) String() string {
	switch c {
	case StatusClass1xx:
		return "1xx"
	case StatusClass2xx:
		return "2xx"
	case StatusClass3xx:
		return "3xx"
	case StatusClass4xx:
		return "4xx"
	case StatusClass5xx:
		return "5xx"
	}

	return "unknown"
}

func allStatusClasses() []StatusClass {
	return []StatusClass{StatusClass1xx, StatusClass2xx, StatusClass3xx, StatusClass4xx, StatusClass5xx}
}

type PushOutcome int

const (
	PushOutcomeSuccess PushOutcome = iota
	PushOutcomeGone
	PushOutcomeError
)

func (o PushOutcome) String() string {
	switch o {
	case PushOutcomeSuccess:
		return "success"
	case PushOutcomeGone:
		return "gone"
	case PushOutcomeError:
		return "error"
	}

	return "unknown"
}

func allPushOutcomes() []PushOutcome {
	return []PushOutcome{PushOutcomeSuccess, PushOutcomeGone, PushOutcomeError}
}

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

func AllToolOutcomes() []ToolOutcome {
	return []ToolOutcome{ToolOutcomeSuccess, ToolOutcomeInvalidParams, ToolOutcomeNotFound, ToolOutcomeError}
}
