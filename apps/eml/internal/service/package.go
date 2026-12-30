package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"sync"
	"time"
	"uuid"

	"golang.org/x/sync/singleflight"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/parcel"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/ratelimit"
)

const (
	packageStatusTTL    = 15 * time.Minute
	packageDeliveredTTL = 24 * time.Hour
	packageCacheLimit   = 4096
	packageLookupBudget = 20 * time.Second
)

var (
	packageNumberPattern = regexp.MustCompile(`^[A-Z0-9]{8,40}$`)
	packageLimit         = ratelimit.Limit{Scope: domain.RateLimitScopePackage, Max: 120, Window: time.Hour}
)

type packageKey struct {
	carrier domain.PackageCarrier
	number  string
}

type packageEntry struct {
	report  domain.PackageReport
	expires time.Time
}

type PackageService struct {
	providers parcel.Providers
	limiter   *ratelimit.Limiter
	now       func() time.Time
	mu        sync.Mutex
	cache     map[packageKey]packageEntry
	group     singleflight.Group
}

func NewPackageService(providers parcel.Providers, limiter *ratelimit.Limiter, now func() time.Time) *PackageService {
	return &PackageService{providers: providers, limiter: limiter, now: now, cache: map[packageKey]packageEntry{}}
}

func (s *PackageService) Status(ctx context.Context, userID uuid.UUID, carrier domain.PackageCarrier, number string) (domain.PackageReport, error) {
	if !carrier.Valid() || !packageNumberPattern.MatchString(number) {
		return domain.PackageReport{}, fmt.Errorf("%w: this is not a tracking number", errs.ErrInvalid)
	}

	provider, supported := s.providers[carrier]
	if !supported {
		return domain.PackageReport{Tracking: domain.PackageTrackingUnsupported}, nil
	}

	if provider == nil {
		return domain.PackageReport{Tracking: domain.PackageTrackingNotConfigured}, nil
	}

	key := packageKey{carrier: carrier, number: number}

	if report, ok := s.cached(key); ok {
		return report, nil
	}

	decision, err := s.limiter.Allow(ctx, packageLimit, userID.String())
	if err != nil {
		return domain.PackageReport{}, err
	}

	if !decision.Allowed {
		return domain.PackageReport{}, &errs.ThrottledError{RetryAfter: decision.RetryAfter}
	}

	result, err, _ := s.group.Do(string(carrier)+" "+number, func() (any, error) {
		lookupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), packageLookupBudget)
		defer cancel()

		return s.lookup(lookupCtx, provider, key)
	})
	if err != nil {
		return domain.PackageReport{}, err
	}

	report, _ := result.(domain.PackageReport)

	return report, nil
}

func (s *PackageService) lookup(ctx context.Context, provider parcel.Provider, key packageKey) (domain.PackageReport, error) {
	status, err := provider.Status(ctx, key.number)
	report := domain.PackageReport{Tracking: domain.PackageTrackingLive, Status: status, CheckedAt: s.now()}

	switch {
	case errors.Is(err, parcel.ErrNotFound):
		report.Tracking = domain.PackageTrackingNoUpdates
	case err != nil:
		slog.WarnContext(ctx, "look up package", "carrier", key.carrier, "err", err)

		return domain.PackageReport{}, fmt.Errorf("%w: %w", errs.ErrUnavailable, err)
	}

	s.store(key, report)

	return report, nil
}

func (s *PackageService) cached(key packageKey) (domain.PackageReport, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	entry, ok := s.cache[key]
	if !ok || !s.now().Before(entry.expires) {
		return domain.PackageReport{}, false
	}

	return entry.report, true
}

func (s *PackageService) store(key packageKey, report domain.PackageReport) {
	ttl := packageStatusTTL

	if report.Status.Stage == domain.PackageStageDelivered {
		ttl = packageDeliveredTTL
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if len(s.cache) >= packageCacheLimit {
		clear(s.cache)
	}

	s.cache[key] = packageEntry{report: report, expires: s.now().Add(ttl)}
}
