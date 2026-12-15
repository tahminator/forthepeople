package metrics

import "time"

type Recorder interface {
	HTTPRequestServed(group RouteGroup, method Method, status int, elapsed time.Duration)
	RouteServed(route Route, status int, elapsed time.Duration)
	QueryExecuted(method RepositoryMethod, outcome CallOutcome, elapsed time.Duration)
	LoginAttempted(outcome LoginOutcome)
	PushSent(outcome PushOutcome)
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

type Noop struct{}

func (Noop) HTTPRequestServed(RouteGroup, Method, int, time.Duration) {}

func (Noop) RouteServed(Route, int, time.Duration) {}

func (Noop) QueryExecuted(RepositoryMethod, CallOutcome, time.Duration) {}

func (Noop) LoginAttempted(LoginOutcome) {}

func (Noop) PushSent(PushOutcome) {}
