package metrics

import "time"

type Recorder interface {
	HTTPRequestServed(group RouteGroup, method Method, status int, elapsed time.Duration)
	RouteServed(route Route, status int, elapsed time.Duration)
	QueryExecuted(method RepositoryMethod, outcome CallOutcome, elapsed time.Duration)
	LoginAttempted(outcome LoginOutcome)
	PushSent(outcome PushOutcome)
	SyncFinished(trigger SyncTrigger, outcome SyncOutcome)
	ScheduledSyncFinished(accounts, failures int, elapsed time.Duration)
	CalendarProviderRequested(operation ProviderOperation, outcome CallOutcome)
	EventWritten(operation EventWriteOperation, outcome EventWriteOutcome)
	OAuthTokenRequested(grantType OAuthGrantType, outcome OAuthOutcome)
	OAuthClientRegistered(source ClientSource, outcome OAuthOutcome)
	OAuthConsentDecided(decision ConsentDecision)
	MCPToolCalled(tool MCPTool, outcome ToolOutcome, elapsed time.Duration)
}

type Prometheus struct{}

func (Prometheus) HTTPRequestServed(group RouteGroup, method Method, status int, elapsed time.Duration) {
	httpRequestsTotal.WithLabelValues(group.String(), method.String(), statusClassOf(status).String()).Inc()
	httpRequestDuration.WithLabelValues(group.String(), method.String()).Observe(elapsed.Seconds())
}

func (Prometheus) RouteServed(route Route, status int, elapsed time.Duration) {
	httpRouteRequestsTotal.WithLabelValues(route.String(), statusClassOf(status).String()).Inc()
	httpRouteDuration.WithLabelValues(route.String()).Observe(elapsed.Seconds())
}

func (Prometheus) QueryExecuted(method RepositoryMethod, outcome CallOutcome, elapsed time.Duration) {
	dbQueriesTotal.WithLabelValues(method.String(), outcome.String()).Inc()
	dbQueryDuration.WithLabelValues(method.String()).Observe(elapsed.Seconds())
}

func (Prometheus) LoginAttempted(outcome LoginOutcome) {
	loginsTotal.WithLabelValues(outcome.String()).Inc()
}

func (Prometheus) PushSent(outcome PushOutcome) {
	pushDeliveriesTotal.WithLabelValues(outcome.String()).Inc()
}

func (Prometheus) SyncFinished(trigger SyncTrigger, outcome SyncOutcome) {
	syncsTotal.WithLabelValues(trigger.String(), outcome.String()).Inc()
}

func (Prometheus) ScheduledSyncFinished(accounts, failures int, elapsed time.Duration) {
	scheduledSyncLastRun.SetToCurrentTime()
	scheduledSyncAccounts.Set(float64(accounts))
	scheduledSyncFailures.Set(float64(failures))
	scheduledSyncDuration.Set(elapsed.Seconds())
}

func (Prometheus) CalendarProviderRequested(operation ProviderOperation, outcome CallOutcome) {
	calendarProviderRequestsTotal.WithLabelValues(operation.String(), outcome.String()).Inc()
}

func (Prometheus) EventWritten(operation EventWriteOperation, outcome EventWriteOutcome) {
	eventWritesTotal.WithLabelValues(operation.String(), outcome.String()).Inc()
}

func (Prometheus) OAuthTokenRequested(grantType OAuthGrantType, outcome OAuthOutcome) {
	oauthTokenRequestsTotal.WithLabelValues(grantType.String(), outcome.String()).Inc()
}

func (Prometheus) OAuthClientRegistered(source ClientSource, outcome OAuthOutcome) {
	oauthClientRegistrationsTotal.WithLabelValues(source.String(), outcome.String()).Inc()
}

func (Prometheus) OAuthConsentDecided(decision ConsentDecision) {
	oauthConsentsTotal.WithLabelValues(decision.String()).Inc()
}

func (Prometheus) MCPToolCalled(tool MCPTool, outcome ToolOutcome, elapsed time.Duration) {
	mcpToolCallsTotal.WithLabelValues(tool.String(), outcome.String()).Inc()
	mcpToolDuration.WithLabelValues(tool.String()).Observe(elapsed.Seconds())
}

type Noop struct{}

func (Noop) HTTPRequestServed(RouteGroup, Method, int, time.Duration) {}

func (Noop) RouteServed(Route, int, time.Duration) {}

func (Noop) QueryExecuted(RepositoryMethod, CallOutcome, time.Duration) {}

func (Noop) LoginAttempted(LoginOutcome) {}

func (Noop) PushSent(PushOutcome) {}

func (Noop) SyncFinished(SyncTrigger, SyncOutcome) {}

func (Noop) ScheduledSyncFinished(int, int, time.Duration) {}

func (Noop) CalendarProviderRequested(ProviderOperation, CallOutcome) {}

func (Noop) EventWritten(EventWriteOperation, EventWriteOutcome) {}

func (Noop) OAuthTokenRequested(OAuthGrantType, OAuthOutcome) {}

func (Noop) OAuthClientRegistered(ClientSource, OAuthOutcome) {}

func (Noop) OAuthConsentDecided(ConsentDecision) {}

func (Noop) MCPToolCalled(MCPTool, ToolOutcome, time.Duration) {}
