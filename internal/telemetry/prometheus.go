package telemetry

import (
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

type Recorder interface {
	QueryRecorder
	HTTPRequestServed(group RouteGroup, method Method, status int, elapsed time.Duration)
	RouteServed(route Route, status int, elapsed time.Duration)
	LoginAttempted(outcome LoginOutcome)
	PushSent(outcome PushOutcome)
	OAuthTokenRequested(grantType OAuthGrantType, outcome OAuthOutcome)
	OAuthClientRegistered(source ClientSource, outcome OAuthOutcome)
	OAuthConsentDecided(decision ConsentDecision)
}

type instruments struct {
	httpRequestsTotal             *prometheus.CounterVec
	httpRequestDuration           *prometheus.HistogramVec
	httpRouteRequestsTotal        *prometheus.CounterVec
	httpRouteDuration             *prometheus.HistogramVec
	dbQueriesTotal                *prometheus.CounterVec
	dbQueryDuration               *prometheus.HistogramVec
	loginsTotal                   *prometheus.CounterVec
	pushDeliveriesTotal           *prometheus.CounterVec
	oauthTokenRequestsTotal       *prometheus.CounterVec
	oauthClientRegistrationsTotal *prometheus.CounterVec
	oauthConsentsTotal            *prometheus.CounterVec
}

type Prometheus struct {
	instruments *instruments
}

func NewPrometheus(namespace string, routeGroups []RouteGroup) Prometheus {
	return Prometheus{instruments: &instruments{
		httpRequestsTotal: NewCounterVec(
			namespace+"_http_requests_total",
			"HTTP requests served, by route group, method and status class.",
			[]string{"group", "method", "status_class"},
			LabelValues(routeGroups),
			LabelValues(allMethods()),
			LabelValues(allStatusClasses()),
		),
		httpRequestDuration: NewHistogramVec(
			namespace+"_http_request_duration_seconds",
			"HTTP request latency, by route group and method.",
			[]string{"group", "method"},
			LabelValues(routeGroups),
			LabelValues(allMethods()),
		),
		httpRouteRequestsTotal: NewDynamicCounterVec(
			namespace+"_http_route_requests_total",
			"HTTP requests served, by matched route pattern and status class.",
			[]string{"route", "status_class"},
		),
		httpRouteDuration: NewDynamicHistogramVec(
			namespace+"_http_route_duration_seconds",
			"HTTP request latency, by matched route pattern.",
			[]string{"route"},
		),
		dbQueriesTotal: NewDynamicCounterVec(
			namespace+"_db_queries_total",
			"Database queries and batches, by the repository method that issued them and outcome.",
			[]string{"method", "outcome"},
		),
		dbQueryDuration: NewDynamicHistogramVec(
			namespace+"_db_query_duration_seconds",
			"Database query and batch latency, by the repository method that issued them.",
			[]string{"method"},
		),
		loginsTotal: NewCounterVec(
			namespace+"_logins_total",
			"Google login attempts, by outcome.",
			[]string{"outcome"},
			LabelValues(allLoginOutcomes()),
		),
		pushDeliveriesTotal: NewCounterVec(
			namespace+"_push_deliveries_total",
			"Web Push deliveries, by outcome.",
			[]string{"outcome"},
			LabelValues(allPushOutcomes()),
		),
		oauthTokenRequestsTotal: NewCounterVec(
			namespace+"_oauth_token_requests_total",
			"OAuth token endpoint requests, by grant type and outcome.",
			[]string{"grant_type", "outcome"},
			LabelValues(allOAuthGrantTypes()),
			LabelValues(allOAuthOutcomes()),
		),
		oauthClientRegistrationsTotal: NewCounterVec(
			namespace+"_oauth_client_registrations_total",
			"OAuth client registrations and metadata document fetches, by source and outcome.",
			[]string{"source", "outcome"},
			LabelValues(allClientSources()),
			LabelValues(allOAuthOutcomes()),
		),
		oauthConsentsTotal: NewCounterVec(
			namespace+"_oauth_consents_total",
			"OAuth consent decisions.",
			[]string{"decision"},
			LabelValues(allConsentDecisions()),
		),
	}}
}

func (p Prometheus) HTTPRequestServed(group RouteGroup, method Method, status int, elapsed time.Duration) {
	p.instruments.httpRequestsTotal.WithLabelValues(group.String(), method.String(), statusClassOf(status).String()).Inc()
	p.instruments.httpRequestDuration.WithLabelValues(group.String(), method.String()).Observe(elapsed.Seconds())
}

func (p Prometheus) RouteServed(route Route, status int, elapsed time.Duration) {
	p.instruments.httpRouteRequestsTotal.WithLabelValues(route.String(), statusClassOf(status).String()).Inc()
	p.instruments.httpRouteDuration.WithLabelValues(route.String()).Observe(elapsed.Seconds())
}

func (p Prometheus) QueryExecuted(method RepositoryMethod, outcome CallOutcome, elapsed time.Duration) {
	p.instruments.dbQueriesTotal.WithLabelValues(method.String(), outcome.String()).Inc()
	p.instruments.dbQueryDuration.WithLabelValues(method.String()).Observe(elapsed.Seconds())
}

func (p Prometheus) LoginAttempted(outcome LoginOutcome) {
	p.instruments.loginsTotal.WithLabelValues(outcome.String()).Inc()
}

func (p Prometheus) PushSent(outcome PushOutcome) {
	p.instruments.pushDeliveriesTotal.WithLabelValues(outcome.String()).Inc()
}

func (p Prometheus) OAuthTokenRequested(grantType OAuthGrantType, outcome OAuthOutcome) {
	p.instruments.oauthTokenRequestsTotal.WithLabelValues(grantType.String(), outcome.String()).Inc()
}

func (p Prometheus) OAuthClientRegistered(source ClientSource, outcome OAuthOutcome) {
	p.instruments.oauthClientRegistrationsTotal.WithLabelValues(source.String(), outcome.String()).Inc()
}

func (p Prometheus) OAuthConsentDecided(decision ConsentDecision) {
	p.instruments.oauthConsentsTotal.WithLabelValues(decision.String()).Inc()
}

type Noop struct{}

func (Noop) HTTPRequestServed(RouteGroup, Method, int, time.Duration) {}

func (Noop) RouteServed(Route, int, time.Duration) {}

func (Noop) QueryExecuted(RepositoryMethod, CallOutcome, time.Duration) {}

func (Noop) LoginAttempted(LoginOutcome) {}

func (Noop) PushSent(PushOutcome) {}

func (Noop) OAuthTokenRequested(OAuthGrantType, OAuthOutcome) {}

func (Noop) OAuthClientRegistered(ClientSource, OAuthOutcome) {}

func (Noop) OAuthConsentDecided(ConsentDecision) {}
