package metrics

import (
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
)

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

func TestHTTPRequestServedIncrementsGroupMethodAndStatusClass(t *testing.T) {
	target := watch(`http{group="api",method="post",status_class="4xx"}`, httpRequestsTotal.WithLabelValues("api", "post", "4xx"), 1)
	otherClass := watch(`http{group="api",method="post",status_class="2xx"}`, httpRequestsTotal.WithLabelValues("api", "post", "2xx"), 0)
	otherMethod := watch(`http{group="api",method="get",status_class="4xx"}`, httpRequestsTotal.WithLabelValues("api", "get", "4xx"), 0)

	Prometheus{}.HTTPRequestServed(RouteGroupAPI, MethodPost, 404, time.Millisecond)

	assertDeltas(t, target, otherClass, otherMethod)
}

func TestLoginAttemptedIncrementsOutcome(t *testing.T) {
	target := watch(`logins{outcome="not_allowed"}`, loginsTotal.WithLabelValues("not_allowed"), 1)
	other := watch(`logins{outcome="success"}`, loginsTotal.WithLabelValues("success"), 0)

	Prometheus{}.LoginAttempted(LoginNotAllowed)

	assertDeltas(t, target, other)
}

func TestPushSentIncrementsOutcome(t *testing.T) {
	target := watch(`push{outcome="gone"}`, pushDeliveriesTotal.WithLabelValues("gone"), 1)
	other := watch(`push{outcome="success"}`, pushDeliveriesTotal.WithLabelValues("success"), 0)

	Prometheus{}.PushSent(PushOutcomeGone)

	assertDeltas(t, target, other)
}

func TestRouteServedIncrementsRouteAndStatusClass(t *testing.T) {
	route := "GET /api/me"
	target := watch(`route{route="GET /api/me",status_class="2xx"}`, httpRouteRequestsTotal.WithLabelValues(route, "2xx"), 1)
	otherClass := watch(`route{route="GET /api/me",status_class="5xx"}`, httpRouteRequestsTotal.WithLabelValues(route, "5xx"), 0)

	Prometheus{}.RouteServed(Route(route), 200, time.Millisecond)

	assertDeltas(t, target, otherClass)
}

func TestQueryExecutedIncrementsMethodAndOutcome(t *testing.T) {
	method := "SessionRepository.FindByTokenHash"
	target := watch(`db{method="SessionRepository.FindByTokenHash",outcome="error"}`, dbQueriesTotal.WithLabelValues(method, "error"), 1)
	other := watch(`db{method="SessionRepository.FindByTokenHash",outcome="success"}`, dbQueriesTotal.WithLabelValues(method, "success"), 0)

	Prometheus{}.QueryExecuted(RepositoryMethod(method), CallError, time.Millisecond)

	assertDeltas(t, target, other)
}
