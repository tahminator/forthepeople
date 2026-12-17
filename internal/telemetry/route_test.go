package telemetry

import (
	"slices"
	"testing"
)

const (
	sessionPackage       = "github.com/tahminator/forthepeople/internal/session"
	appRepositoryPackage = "example.com/app/internal/repository/postgres"
)

func TestRouteOf(t *testing.T) {
	tests := []struct {
		pattern string
		want    Route
	}{
		{pattern: "GET /api/accounts/{id}", want: "GET /api/accounts/{id}"},
		{pattern: "/", want: "/"},
		{pattern: "", want: RouteUnmatched},
	}

	for _, tc := range tests {
		t.Run(tc.pattern, func(t *testing.T) {
			if got := RouteOf(tc.pattern); got != tc.want {
				t.Errorf("RouteOf(%q) = %q, want %q", tc.pattern, got, tc.want)
			}
		})
	}
}

func TestRepositoryMethodOf(t *testing.T) {
	tests := []struct {
		function string
		want     RepositoryMethod
		ok       bool
	}{
		{function: sessionPackage + ".(*SessionRepository).Create", want: "SessionRepository.Create", ok: true},
		{function: appRepositoryPackage + ".(*AccountRepository).ListByUser", want: "AccountRepository.ListByUser", ok: true},
		{function: appRepositoryPackage + ".(*AccountRepository).Upsert.func1", want: "AccountRepository.Upsert", ok: true},
		{function: appRepositoryPackage + ".Pinger.Ping", want: "Pinger.Ping", ok: true},
		{function: appRepositoryPackage + ".count", ok: false},
		{function: appRepositoryPackage + ".count.func1", ok: false},
		{function: "example.com/app/internal/service.(*AuthService).Login", ok: false},
		{function: "github.com/jackc/pgx/v5/pgxpool.(*Pool).Query", ok: false},
	}

	for _, tc := range tests {
		t.Run(tc.function, func(t *testing.T) {
			got, ok := repositoryMethodOf(tc.function, append(slices.Clone(sharedRepositoryPackages), appRepositoryPackage))
			if ok != tc.ok || got != tc.want {
				t.Errorf("repositoryMethodOf(%q) = %q, %v, want %q, %v", tc.function, got, ok, tc.want, tc.ok)
			}
		})
	}
}
