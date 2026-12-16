package metrics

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

func allCallOutcomes() []CallOutcome {
	return []CallOutcome{CallSuccess, CallError}
}

type RouteGroup int

const (
	RouteGroupAPI RouteGroup = iota
	RouteGroupAuth
	RouteGroupDocs
	RouteGroupStatic
	RouteGroupMCP
	RouteGroupOAuth
	RouteGroupEmbed
)

func (g RouteGroup) String() string {
	switch g {
	case RouteGroupAPI:
		return "api"
	case RouteGroupAuth:
		return "auth"
	case RouteGroupDocs:
		return "docs"
	case RouteGroupStatic:
		return "static"
	case RouteGroupMCP:
		return "mcp"
	case RouteGroupOAuth:
		return "oauth"
	case RouteGroupEmbed:
		return "embed"
	}

	return "unknown"
}

func allRouteGroups() []RouteGroup {
	return []RouteGroup{RouteGroupAPI, RouteGroupAuth, RouteGroupDocs, RouteGroupStatic, RouteGroupMCP, RouteGroupOAuth, RouteGroupEmbed}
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
