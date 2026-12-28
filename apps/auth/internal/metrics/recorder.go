package metrics

import "github.com/tahminator/forthepeople/internal/telemetry"

const (
	namespace          = "auth"
	RepositoryPackage  = "github.com/tahminator/forthepeople/apps/auth/internal/repository/postgres"
	OAuthServerPackage = "github.com/tahminator/forthepeople/apps/auth/internal/oauthserver"
)

var shared = telemetry.NewPrometheus(namespace, telemetry.StandardRouteGroups())

type Recorder interface {
	telemetry.Recorder
}

type Prometheus struct {
	telemetry.Prometheus
}

func NewPrometheus() Prometheus {
	return Prometheus{Prometheus: shared}
}

type Noop struct {
	telemetry.Noop
}
