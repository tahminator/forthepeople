package service

import (
	"cmp"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/apps/cal/internal/calendar"
	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
	"github.com/tahminator/forthepeople/apps/cal/internal/metrics"
	"github.com/tahminator/forthepeople/apps/cal/internal/repository"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/oauth"
	"github.com/tahminator/forthepeople/internal/users"
)

const (
	embedTokenPrefix    = "v1."
	embedKeyDomainLabel = "cal embed token v1"
)

var (
	ErrEmbedDisabled = errors.New("embed disabled")
	ErrEmbedExpired  = errors.New("embed token expired")
)

type EmbedClaims struct {
	UserID    uuid.UUID
	EventID   uuid.UUID
	Origin    string
	ExpiresAt time.Time
}

type embedTokenPayload struct {
	UserID      uuid.UUID `json:"u"`
	EventID     uuid.UUID `json:"e"`
	Origin      string    `json:"o"`
	ExpiresUnix int64     `json:"x"`
}

type MintedEmbed struct {
	URL       string
	ExpiresAt time.Time
}

type EmbedEventView struct {
	Event        domain.Event
	Calendar     domain.Calendar
	AccountEmail string
	CanRespond   bool
	AppURL       string
	ParentOrigin string
}

type EmbedService struct {
	key            []byte
	publicURL      string
	allowedOrigins []string
	tokenTTL       time.Duration
	users          users.AllowList
	accounts       repository.AccountRepository
	calendars      repository.CalendarRepository
	events         repository.EventRepository
	access         CalendarOpener
	eventSvc       *EventService
	recorder       metrics.Recorder
	now            func() time.Time
}

type EmbedDependencies struct {
	SecretKey      []byte
	PublicURL      string
	AllowedOrigins []string
	TokenTTL       time.Duration
	Users          users.AllowList
	Accounts       repository.AccountRepository
	Calendars      repository.CalendarRepository
	Events         repository.EventRepository
	Access         CalendarOpener
	EventService   *EventService
	Recorder       metrics.Recorder
	Now            func() time.Time
}

func NewEmbedService(deps EmbedDependencies) *EmbedService {
	mac := hmac.New(sha256.New, deps.SecretKey)
	_, _ = mac.Write([]byte(embedKeyDomainLabel))
	derived := mac.Sum(nil)

	now := deps.Now
	if now == nil {
		now = time.Now
	}

	return &EmbedService{
		key:            derived,
		publicURL:      strings.TrimSuffix(deps.PublicURL, "/"),
		allowedOrigins: deps.AllowedOrigins,
		tokenTTL:       deps.TokenTTL,
		users:          deps.Users,
		accounts:       deps.Accounts,
		calendars:      deps.Calendars,
		events:         deps.Events,
		access:         deps.Access,
		eventSvc:       deps.EventService,
		recorder:       deps.Recorder,
		now:            now,
	}
}

func (s *EmbedService) Enabled() bool {
	return len(s.allowedOrigins) > 0
}

func (s *EmbedService) Mint(ctx context.Context, user users.User, icalUID, accountEmail string, start *time.Time, origin string) (MintedEmbed, error) {
	if !s.Enabled() {
		return MintedEmbed{}, ErrEmbedDisabled
	}

	if !slices.Contains(s.allowedOrigins, origin) {
		return MintedEmbed{}, fmt.Errorf("%w: origin is not allowed", errs.ErrInvalid)
	}

	icalUID = strings.TrimSpace(icalUID)
	if icalUID == "" {
		return MintedEmbed{}, fmt.Errorf("%w: icalUid is required", errs.ErrInvalid)
	}

	event, err := s.resolveEvent(ctx, user, icalUID, strings.TrimSpace(accountEmail), start)
	if err != nil {
		return MintedEmbed{}, err
	}

	expiresAt := s.now().UTC().Add(s.tokenTTL)
	token, err := s.sign(embedTokenPayload{
		UserID:      user.ID,
		EventID:     event.ID,
		Origin:      origin,
		ExpiresUnix: expiresAt.Unix(),
	})
	if err != nil {
		return MintedEmbed{}, err
	}

	return MintedEmbed{
		URL:       s.publicURL + "/embed/event#token=" + token,
		ExpiresAt: expiresAt,
	}, nil
}

func (s *EmbedService) Verify(token string) (EmbedClaims, error) {
	if !s.Enabled() {
		return EmbedClaims{}, ErrEmbedDisabled
	}

	rest, ok := strings.CutPrefix(token, embedTokenPrefix)
	if !ok {
		return EmbedClaims{}, oauth.ErrInvalidAccessToken
	}

	encodedPayload, encodedMAC, found := strings.Cut(rest, ".")
	if !found || encodedPayload == "" || encodedMAC == "" {
		return EmbedClaims{}, oauth.ErrInvalidAccessToken
	}

	gotMAC, err := base64.RawURLEncoding.DecodeString(encodedMAC)
	if err != nil {
		return EmbedClaims{}, oauth.ErrInvalidAccessToken
	}

	expectedMAC := s.computeMAC(embedTokenPrefix + encodedPayload)
	if !hmac.Equal(gotMAC, expectedMAC) {
		return EmbedClaims{}, oauth.ErrInvalidAccessToken
	}

	rawPayload, err := base64.RawURLEncoding.DecodeString(encodedPayload)
	if err != nil {
		return EmbedClaims{}, oauth.ErrInvalidAccessToken
	}

	var payload embedTokenPayload
	if err := json.Unmarshal(rawPayload, &payload); err != nil {
		return EmbedClaims{}, oauth.ErrInvalidAccessToken
	}

	if !slices.Contains(s.allowedOrigins, payload.Origin) {
		return EmbedClaims{}, oauth.ErrInvalidAccessToken
	}

	expiresAt := time.Unix(payload.ExpiresUnix, 0).UTC()
	if !expiresAt.After(s.now().UTC()) {
		return EmbedClaims{}, ErrEmbedExpired
	}

	return EmbedClaims{
		UserID:    payload.UserID,
		EventID:   payload.EventID,
		Origin:    payload.Origin,
		ExpiresAt: expiresAt,
	}, nil
}

func (s *EmbedService) Event(ctx context.Context, claims EmbedClaims) (EmbedEventView, error) {
	user, err := s.users.FindByID(ctx, claims.UserID)
	if err != nil {
		return EmbedEventView{}, err
	}

	if !user.AcceptedTermsSince(domain.TermsUpdatedAt) {
		return EmbedEventView{}, fmt.Errorf("%w: accept the terms in the cal app to continue", errs.ErrNotAllowed)
	}

	stored, err := s.events.Find(ctx, user.ID, claims.EventID)
	if err != nil {
		return EmbedEventView{}, err
	}

	cal, err := s.calendars.Find(ctx, user.ID, stored.CalendarID)
	if err != nil {
		return EmbedEventView{}, err
	}

	account, err := s.accounts.Find(ctx, user.ID, stored.AccountID)
	if err != nil {
		return EmbedEventView{}, err
	}

	stored = s.refreshLive(ctx, user, account, cal, stored)

	return s.buildView(stored, cal, account, claims.Origin), nil
}

func (s *EmbedService) Respond(ctx context.Context, claims EmbedClaims, status domain.AttendeeStatus, comment string) (EmbedEventView, error) {
	user, err := s.users.FindByID(ctx, claims.UserID)
	if err != nil {
		return EmbedEventView{}, err
	}

	if !user.AcceptedTermsSince(domain.TermsUpdatedAt) {
		return EmbedEventView{}, fmt.Errorf("%w: accept the terms in the cal app to continue", errs.ErrNotAllowed)
	}

	updated, err := s.eventSvc.Respond(ctx, user, claims.EventID, status, comment)
	if err != nil {
		return EmbedEventView{}, err
	}

	cal, err := s.calendars.Find(ctx, user.ID, updated.CalendarID)
	if err != nil {
		return EmbedEventView{}, err
	}

	account, err := s.accounts.Find(ctx, user.ID, updated.AccountID)
	if err != nil {
		return EmbedEventView{}, err
	}

	return s.buildView(updated, cal, account, claims.Origin), nil
}

func (s *EmbedService) buildView(event domain.Event, cal domain.Calendar, account domain.Account, origin string) EmbedEventView {
	return EmbedEventView{
		Event:        event,
		Calendar:     cal,
		AccountEmail: account.Email,
		CanRespond:   cal.AccessRole.Writable() && event.SelfStatus != nil,
		AppURL:       s.publicURL + "/events/" + event.ID.String(),
		ParentOrigin: origin,
	}
}

func (s *EmbedService) refreshLive(ctx context.Context, user users.User, account domain.Account, cal domain.Calendar, stored domain.Event) domain.Event {
	if account.Status == domain.AccountStatusNeedsReauth {
		return stored
	}

	open, err := s.access.For(account)
	if err != nil {
		return stored
	}

	live, err := open.Provider.Event(ctx, open.Credentials, cal.ExternalID, stored.ExternalID)
	recordProviderCall(s.recorder, metrics.ProviderOperationEvent, err)

	if err != nil {
		_ = providerFailure(ctx, s.accounts, open, err)
		slog.WarnContext(ctx, "embed live event read failed, using stored copy", "event", stored.ID, "err", err)

		return stored
	}

	upserted, err := s.events.Upsert(ctx, user.ID, cal.AccountID, cal.ID, []domain.EventData{live})
	if err != nil || len(upserted) == 0 {
		return stored
	}

	return upserted[0]
}

func (s *EmbedService) resolveEvent(ctx context.Context, user users.User, icalUID, accountEmail string, start *time.Time) (domain.Event, error) {
	matches, err := s.events.FindByICalUID(ctx, user.ID, icalUID)
	if err != nil {
		return domain.Event{}, err
	}

	candidates := filterICalMatches(matches, accountEmail)
	if len(candidates) > 0 {
		return pickInstance(candidates, start, s.now().UTC()), nil
	}

	live, err := s.findLiveByICalUID(ctx, user.ID, icalUID, accountEmail)
	if err != nil {
		return domain.Event{}, err
	}

	if len(live) == 0 {
		return domain.Event{}, errs.ErrNotFound
	}

	return pickInstance(live, start, s.now().UTC()), nil
}

func (s *EmbedService) findLiveByICalUID(ctx context.Context, userID uuid.UUID, icalUID, accountEmail string) ([]domain.Event, error) {
	accounts, err := s.accounts.List(ctx, userID)
	if err != nil {
		return nil, err
	}

	calendars, err := s.calendars.List(ctx, userID)
	if err != nil {
		return nil, err
	}

	primaryByAccount := map[uuid.UUID]domain.Calendar{}
	for _, cal := range calendars {
		if cal.IsPrimary {
			primaryByAccount[cal.AccountID] = cal
		}
	}

	ordered := orderAccountsByEmail(accounts, accountEmail)

	for _, account := range ordered {
		if account.Status == domain.AccountStatusNeedsReauth {
			continue
		}

		cal, ok := primaryByAccount[account.ID]
		if !ok {
			continue
		}

		open, err := s.access.For(account)
		if err != nil {
			continue
		}

		found, err := open.Provider.FindByICalUID(ctx, open.Credentials, cal.ExternalID, icalUID)
		recordProviderCall(s.recorder, metrics.ProviderOperationFind, err)

		if err != nil {
			if !errors.Is(err, calendar.ErrNotFound) {
				_ = providerFailure(ctx, s.accounts, open, err)
			}

			continue
		}

		if len(found) == 0 {
			continue
		}

		stored, err := s.events.Upsert(ctx, userID, account.ID, cal.ID, found)
		if err != nil {
			return nil, err
		}

		if len(stored) > 0 {
			return stored, nil
		}
	}

	return nil, nil
}

func filterICalMatches(matches []domain.ICalEvent, accountEmail string) []domain.Event {
	var preferred []domain.Event
	var all []domain.Event

	for _, m := range matches {
		all = append(all, m.Event)

		if accountEmail != "" && strings.EqualFold(m.AccountEmail, accountEmail) {
			preferred = append(preferred, m.Event)
		}
	}

	if len(preferred) > 0 {
		return preferred
	}

	return all
}

func orderAccountsByEmail(accounts []domain.Account, preferredEmail string) []domain.Account {
	if preferredEmail == "" {
		return accounts
	}

	var first []domain.Account
	var rest []domain.Account

	for _, account := range accounts {
		if strings.EqualFold(account.Email, preferredEmail) {
			first = append(first, account)
		} else {
			rest = append(rest, account)
		}
	}

	return append(first, rest...)
}

func pickInstance(events []domain.Event, start *time.Time, now time.Time) domain.Event {
	if start != nil {
		for _, event := range events {
			if event.Start.Equal(*start) {
				return event
			}
		}
	}

	var upcoming []domain.Event
	for _, event := range events {
		if event.End.After(now) {
			upcoming = append(upcoming, event)
		}
	}

	if len(upcoming) > 0 {
		slices.SortFunc(upcoming, func(a, b domain.Event) int {
			return cmp.Compare(a.Start.UnixNano(), b.Start.UnixNano())
		})

		return upcoming[0]
	}

	sorted := slices.Clone(events)
	slices.SortFunc(sorted, func(a, b domain.Event) int {
		return cmp.Compare(b.Start.UnixNano(), a.Start.UnixNano())
	})

	return sorted[0]
}

func (s *EmbedService) sign(payload embedTokenPayload) (string, error) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("marshal embed token: %w", err)
	}

	encodedPayload := base64.RawURLEncoding.EncodeToString(raw)
	body := embedTokenPrefix + encodedPayload
	encodedMAC := base64.RawURLEncoding.EncodeToString(s.computeMAC(body))

	return body + "." + encodedMAC, nil
}

func (s *EmbedService) computeMAC(data string) []byte {
	mac := hmac.New(sha256.New, s.key)
	_, _ = mac.Write([]byte(data))

	return mac.Sum(nil)
}
