package telemetry

import (
	"slices"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
)

var testRecorder = NewPrometheus("test", StandardRouteGroups())

type counterDelta struct {
	name    string
	counter prometheus.Counter
	before  float64
	want    float64
}

func watch(name string, counter prometheus.Counter, want float64) *counterDelta {
	return &counterDelta{name: name, counter: counter, before: testutil.ToFloat64(counter), want: want}
}

func assertDeltas(t *testing.T, deltas ...*counterDelta) {
	t.Helper()

	for _, d := range deltas {
		if got := testutil.ToFloat64(d.counter) - d.before; got != d.want {
			t.Errorf("%s: got delta %v, want %v", d.name, got, d.want)
		}
	}
}

func TestEveryLabelCombinationIsPreInitializedToZero(t *testing.T) {
	m := testRecorder.instruments

	tests := []struct {
		name      string
		collector prometheus.Collector
		count     int
	}{
		{name: "test_http_requests_total", collector: m.httpRequestsTotal, count: 180},
		{name: "test_http_request_duration_seconds", collector: m.httpRequestDuration, count: 36},
		{name: "test_logins_total", collector: m.loginsTotal, count: 4},
		{name: "test_push_deliveries_total", collector: m.pushDeliveriesTotal, count: 3},
		{name: "test_oauth_token_requests_total", collector: m.oauthTokenRequestsTotal, count: 12},
		{name: "test_oauth_client_registrations_total", collector: m.oauthClientRegistrationsTotal, count: 12},
		{name: "test_oauth_consents_total", collector: m.oauthConsentsTotal, count: 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := testutil.CollectAndCount(tt.collector, tt.name); got != tt.count {
				t.Fatalf("got %d series, want %d", got, tt.count)
			}
		})
	}
}

func TestCombinationsIsCartesianProduct(t *testing.T) {
	got := combinations([]string{"a", "b"}, []string{"x", "y", "z"})
	want := [][]string{{"a", "x"}, {"a", "y"}, {"a", "z"}, {"b", "x"}, {"b", "y"}, {"b", "z"}}

	if !slices.EqualFunc(got, want, slices.Equal[[]string]) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestHTTPRequestServedIncrementsGroupMethodAndStatusClass(t *testing.T) {
	m := testRecorder.instruments
	target := watch(`http{group="api",method="post",status_class="4xx"}`, m.httpRequestsTotal.WithLabelValues("api", "post", "4xx"), 1)
	otherClass := watch(`http{group="api",method="post",status_class="2xx"}`, m.httpRequestsTotal.WithLabelValues("api", "post", "2xx"), 0)
	otherMethod := watch(`http{group="api",method="get",status_class="4xx"}`, m.httpRequestsTotal.WithLabelValues("api", "get", "4xx"), 0)

	testRecorder.HTTPRequestServed(RouteGroupAPI, MethodPost, 404, time.Millisecond)

	assertDeltas(t, target, otherClass, otherMethod)
}

func TestLoginAttemptedIncrementsOutcome(t *testing.T) {
	m := testRecorder.instruments
	target := watch(`logins{outcome="not_allowed"}`, m.loginsTotal.WithLabelValues("not_allowed"), 1)
	other := watch(`logins{outcome="success"}`, m.loginsTotal.WithLabelValues("success"), 0)

	testRecorder.LoginAttempted(LoginNotAllowed)

	assertDeltas(t, target, other)
}

func TestPushSentIncrementsOutcome(t *testing.T) {
	m := testRecorder.instruments
	target := watch(`push{outcome="gone"}`, m.pushDeliveriesTotal.WithLabelValues("gone"), 1)
	other := watch(`push{outcome="success"}`, m.pushDeliveriesTotal.WithLabelValues("success"), 0)

	testRecorder.PushSent(PushOutcomeGone)

	assertDeltas(t, target, other)
}

func TestRouteServedIncrementsRouteAndStatusClass(t *testing.T) {
	m := testRecorder.instruments
	route := "GET /api/me"
	target := watch(`route{route="GET /api/me",status_class="2xx"}`, m.httpRouteRequestsTotal.WithLabelValues(route, "2xx"), 1)
	otherClass := watch(`route{route="GET /api/me",status_class="5xx"}`, m.httpRouteRequestsTotal.WithLabelValues(route, "5xx"), 0)

	testRecorder.RouteServed(Route(route), 200, time.Millisecond)

	assertDeltas(t, target, otherClass)
}

func TestQueryExecutedIncrementsMethodAndOutcome(t *testing.T) {
	m := testRecorder.instruments
	method := "SessionRepository.FindByTokenHash"
	target := watch(`db{method="SessionRepository.FindByTokenHash",outcome="error"}`, m.dbQueriesTotal.WithLabelValues(method, "error"), 1)
	other := watch(`db{method="SessionRepository.FindByTokenHash",outcome="success"}`, m.dbQueriesTotal.WithLabelValues(method, "success"), 0)

	testRecorder.QueryExecuted(RepositoryMethod(method), CallError, time.Millisecond)

	assertDeltas(t, target, other)
}
