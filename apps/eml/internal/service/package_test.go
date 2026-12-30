package service

import (
	"context"
	"errors"
	"testing"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/parcel"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/ratelimit"
)

type fakeParcelProvider struct {
	status domain.PackageStatus
	err    error
	calls  int
}

func (f *fakeParcelProvider) Status(context.Context, string) (domain.PackageStatus, error) {
	f.calls++

	return f.status, f.err
}

type packageHits struct {
	ratelimit.Store
	hits int
}

func (f *packageHits) Hit(context.Context, ratelimit.Scope, string, time.Duration) (ratelimit.Hit, error) {
	f.hits++

	return ratelimit.Hit{Hits: f.hits, RetryAfter: time.Minute}, nil
}

func (f *packageHits) DeleteExpired(context.Context) error {
	return nil
}

func TestPackageStatusTellsWhyItIsNotLive(t *testing.T) {
	tests := []struct {
		name     string
		carrier  domain.PackageCarrier
		provider *fakeParcelProvider
		want     domain.PackageTracking
	}{
		{name: "no provider", carrier: domain.PackageCarrierUSPS, want: domain.PackageTrackingUnsupported},
		{name: "no key", carrier: domain.PackageCarrierUPS, want: domain.PackageTrackingNotConfigured},
		{name: "live", carrier: domain.PackageCarrierFedEx, provider: &fakeParcelProvider{status: domain.PackageStatus{Stage: domain.PackageStageOut}}, want: domain.PackageTrackingLive},
		{name: "unknown number", carrier: domain.PackageCarrierFedEx, provider: &fakeParcelProvider{err: parcel.ErrNotFound}, want: domain.PackageTrackingNoUpdates},
	}

	for _, tt := range tests {
		providers := parcel.Providers{domain.PackageCarrierUPS: nil}

		if tt.provider != nil {
			providers[tt.carrier] = tt.provider
		}

		packages := NewPackageService(providers, ratelimit.NewLimiter(&packageHits{}), fixedClock)

		report, err := packages.Status(t.Context(), uuid.NewV7(), tt.carrier, "986578788855")
		if err != nil || report.Tracking != tt.want {
			t.Errorf("%s: report = %+v, err = %v, want %s", tt.name, report, err, tt.want)
		}
	}
}

func TestPackageStatusCachesByStage(t *testing.T) {
	tests := []struct {
		stage domain.PackageStage
		after time.Duration
		calls int
	}{
		{stage: domain.PackageStageTransit, after: packageStatusTTL - time.Second, calls: 1},
		{stage: domain.PackageStageTransit, after: packageStatusTTL, calls: 2},
		{stage: domain.PackageStageDelivered, after: packageStatusTTL, calls: 1},
	}

	for _, tt := range tests {
		now := fixedNow
		provider := &fakeParcelProvider{status: domain.PackageStatus{Stage: tt.stage}}
		packages := NewPackageService(parcel.Providers{domain.PackageCarrierDHL: provider}, ratelimit.NewLimiter(&packageHits{}), func() time.Time { return now })

		for range 2 {
			if _, err := packages.Status(t.Context(), uuid.NewV7(), domain.PackageCarrierDHL, "3318810025"); err != nil {
				t.Fatal(err)
			}

			now = now.Add(tt.after)
		}

		if provider.calls != tt.calls {
			t.Errorf("%s after %s: calls = %d, want %d", tt.stage, tt.after, provider.calls, tt.calls)
		}
	}
}

func TestPackageStatusErrors(t *testing.T) {
	broken := &fakeParcelProvider{err: parcel.ErrUnavailable}
	providers := parcel.Providers{domain.PackageCarrierDHL: broken}

	packages := NewPackageService(providers, ratelimit.NewLimiter(&packageHits{}), fixedClock)

	for want, number := range map[error]string{errs.ErrUnavailable: "3318810025", errs.ErrInvalid: "../x"} {
		if _, err := packages.Status(t.Context(), uuid.NewV7(), domain.PackageCarrierDHL, number); !errors.Is(err, want) {
			t.Errorf("%s: err = %v, want %v", number, err, want)
		}
	}

	limited := NewPackageService(providers, ratelimit.NewLimiter(&packageHits{hits: packageLimit.Max}), fixedClock)

	if _, err := limited.Status(t.Context(), uuid.NewV7(), domain.PackageCarrierDHL, "3318810025"); !errors.Is(err, errs.ErrThrottled) {
		t.Errorf("err = %v, want throttled", err)
	}
}
