package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"
	"uuid"

	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
	"github.com/tahminator/forthepeople/apps/cal/internal/repository"
	"github.com/tahminator/forthepeople/apps/cal/internal/travel"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/pushsub"
)

const (
	tripDueHorizon      = 4 * time.Hour
	tripLookahead       = 7 * 24 * time.Hour
	tripStaleAfter      = 15 * time.Minute
	tripDueBatch        = 50
	leaveLateWindow     = 5 * time.Minute
	homeAddressMaxRunes = 300
	placeInputMinRunes  = 3
	notifyHiddenLeave   = "Time to leave soon"
)

type TravelService struct {
	trips  repository.TripRepository
	router travel.Router
	places travel.Places
	push   PushDispatcher
	now    func() time.Time
}

type TravelProviders struct {
	Router travel.Router
	Places travel.Places
}

func NewTravelService(trips repository.TripRepository, providers TravelProviders, push PushDispatcher, now func() time.Time) *TravelService {
	if now == nil {
		now = time.Now
	}

	return &TravelService{trips: trips, router: providers.Router, places: providers.Places, push: push, now: now}
}

func (s *TravelService) Enabled() bool {
	return s.router != nil
}

func (s *TravelService) SuggestPlaces(ctx context.Context, input string) ([]domain.PlaceSuggestion, error) {
	input = strings.TrimSpace(input)

	if s.places == nil {
		return nil, fmt.Errorf("%w: address suggestions need a Routes API key", errs.ErrUnavailable)
	}

	if utf8.RuneCountInString(input) < placeInputMinRunes {
		return []domain.PlaceSuggestion{}, nil
	}

	if utf8.RuneCountInString(input) > homeAddressMaxRunes {
		return nil, fmt.Errorf("%w: input must be at most %d characters", errs.ErrInvalid, homeAddressMaxRunes)
	}

	suggestions, err := s.places.Suggest(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("%w: suggest addresses: %w", errs.ErrUnavailable, err)
	}

	return suggestions, nil
}

func (s *TravelService) Settings(ctx context.Context, userID uuid.UUID) (domain.TravelSettings, error) {
	settings, err := s.trips.Settings(ctx, userID)
	if err != nil {
		return domain.TravelSettings{}, fmt.Errorf("load travel settings: %w", err)
	}

	return settings, nil
}

func (s *TravelService) SetLeaveMinutes(ctx context.Context, userID uuid.UUID, minutes *int) error {
	if minutes != nil {
		switch *minutes {
		case 0, 5, 10, 15, 20, 30:
		default:
			return fmt.Errorf("%w: leaveMinutes must be 0, 5, 10, 15, 20, 30 or -1 for off", errs.ErrInvalid)
		}
	}

	if err := s.trips.SetLeaveMinutes(ctx, userID, minutes); err != nil {
		return fmt.Errorf("save leave minutes: %w", err)
	}

	return nil
}

func (s *TravelService) SetTravelMode(ctx context.Context, userID uuid.UUID, mode domain.TravelMode) error {
	if !mode.Valid() || mode == domain.TravelModeOff {
		return fmt.Errorf("%w: travelMode must be subway, transit, drive, walk or bike", errs.ErrInvalid)
	}

	if err := s.trips.SetTravelMode(ctx, userID, mode); err != nil {
		return fmt.Errorf("save travel mode: %w", err)
	}

	return nil
}

func (s *TravelService) SetHomeAddress(ctx context.Context, userID uuid.UUID, address string) error {
	address = strings.TrimSpace(address)

	if utf8.RuneCountInString(address) > homeAddressMaxRunes {
		return fmt.Errorf("%w: homeAddress must be at most %d characters", errs.ErrInvalid, homeAddressMaxRunes)
	}

	if err := s.trips.SetHomeAddress(ctx, userID, address); err != nil {
		return fmt.Errorf("save home address: %w", err)
	}

	return nil
}

func (s *TravelService) Trip(ctx context.Context, userID, eventID uuid.UUID) (domain.Trip, error) {
	source, err := s.trips.Source(ctx, userID, eventID)
	if err != nil {
		return domain.Trip{}, fmt.Errorf("load trip: %w", err)
	}

	now := s.now().UTC()

	if s.Enabled() && routable(source) && needsRoute(source, now) && source.Event.Start.Sub(now) <= tripLookahead {
		if route, ok := s.route(ctx, source, now); ok {
			source.Route = &route
		}
	}

	return newTrip(source, s.Enabled(), now), nil
}

func (s *TravelService) SetMode(ctx context.Context, userID, eventID uuid.UUID, mode *domain.TravelMode) (domain.Trip, error) {
	if mode != nil && !mode.Valid() {
		return domain.Trip{}, fmt.Errorf("%w: travel mode %q", errs.ErrInvalid, *mode)
	}

	if err := s.trips.SetOverride(ctx, userID, eventID, mode); err != nil {
		return domain.Trip{}, fmt.Errorf("save trip mode: %w", err)
	}

	return s.Trip(ctx, userID, eventID)
}

func (s *TravelService) RunOnce(ctx context.Context, now time.Time) {
	if !s.Enabled() {
		return
	}

	s.RefreshDue(ctx, now)

	if s.push.Enabled() {
		s.SendLeaveAlerts(ctx, now)
	}
}

func (s *TravelService) RefreshDue(ctx context.Context, now time.Time) {
	sources, err := s.trips.DueSources(ctx, now.UTC(), tripDueHorizon, tripStaleAfter, tripDueBatch)
	if err != nil {
		slog.WarnContext(ctx, "list due trips", "err", err)

		return
	}

	for _, source := range sources {
		if routable(source) {
			s.route(ctx, source, now.UTC())
		}
	}
}

func (s *TravelService) SendLeaveAlerts(ctx context.Context, now time.Time) {
	claims, err := s.trips.ClaimLeaveAlerts(ctx, now.UTC(), leaveLateWindow)
	if err != nil {
		slog.WarnContext(ctx, "claim leave alerts", "err", err)

		return
	}

	for _, claim := range claims {
		if !claim.Send {
			continue
		}

		if err := s.push.SendToUser(ctx, claim.Event.UserID, composeLeaveMessage(claim, now)); err != nil {
			slog.WarnContext(ctx, "send leave alert", "event_id", claim.Event.ID, "err", err)
		}
	}
}

func (s *TravelService) route(ctx context.Context, source domain.TripSource, now time.Time) (domain.TripRoute, bool) {
	mode := effectiveMode(source)
	route := domain.TripRoute{
		Origin:   source.Settings.HomeAddress,
		Location: source.Event.Location,
		Start:    source.Event.Start,
		Mode:     mode,
		At:       now,
	}

	duration, err := s.router.Duration(ctx, travel.Request{
		Origin:      source.Settings.HomeAddress,
		Destination: source.Event.Location,
		Mode:        mode,
		ArriveBy:    source.Event.Start,
	})

	switch {
	case errors.Is(err, travel.ErrNoRoute):
	case err != nil:
		slog.WarnContext(ctx, "route trip", "event_id", source.Event.ID, "mode", mode, "err", err)
	default:
		seconds := int(math.Ceil(duration.Seconds()))
		route.Seconds = &seconds
	}

	if err := s.trips.SaveRoute(ctx, source.Event.UserID, source.Event.ID, route); err != nil {
		slog.WarnContext(ctx, "save trip route", "event_id", source.Event.ID, "err", err)

		return domain.TripRoute{}, false
	}

	return route, true
}

func effectiveMode(source domain.TripSource) domain.TravelMode {
	if source.Override != nil {
		return *source.Override
	}

	if isOnline(source.Event) {
		return domain.TravelModeOff
	}

	if source.Settings.Mode.Valid() {
		return source.Settings.Mode
	}

	return domain.TravelModeSubway
}

func routable(source domain.TripSource) bool {
	event := source.Event
	location := strings.TrimSpace(event.Location)

	if event.AllDay || event.Status == domain.EventStatusCancelled || location == "" || source.Settings.HomeAddress == "" {
		return false
	}

	if effectiveMode(source) == domain.TravelModeOff {
		return false
	}

	return !looksLikeURL(location)
}

func isOnline(event domain.Event) bool {
	return strings.TrimSpace(event.ConferenceURL) != "" || looksLikeURL(strings.TrimSpace(event.Location))
}

func looksLikeURL(location string) bool {
	parsed, err := url.Parse(location)

	return err == nil && (parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.Host != ""
}

func needsRoute(source domain.TripSource, now time.Time) bool {
	if !source.Event.Start.After(now) {
		return false
	}

	route := source.Route
	if route == nil {
		return true
	}

	return now.Sub(route.At) >= tripStaleAfter ||
		route.Location != source.Event.Location ||
		route.Origin != source.Settings.HomeAddress ||
		!route.Start.Equal(source.Event.Start) ||
		route.Mode != effectiveMode(source)
}

func newTrip(source domain.TripSource, enabled bool, now time.Time) domain.Trip {
	trip := domain.Trip{
		EventID:  source.Event.ID,
		Override: source.Override,
		Mode:     effectiveMode(source),
		Status:   tripStatus(source, enabled, now),
	}

	if trip.Status == domain.TripStatusReady {
		trip.Route = source.Route
	}

	return trip
}

func tripStatus(source domain.TripSource, enabled bool, now time.Time) domain.TripStatus {
	event := source.Event
	location := strings.TrimSpace(event.Location)

	switch {
	case !enabled:
		return domain.TripStatusUnavailable
	case location == "" || looksLikeURL(location) || event.AllDay || event.Status == domain.EventStatusCancelled || !event.Start.After(now):
		return domain.TripStatusNotRoutable
	case source.Override == nil && isOnline(event):
		return domain.TripStatusOnline
	case effectiveMode(source) == domain.TravelModeOff:
		return domain.TripStatusOff
	case source.Settings.HomeAddress == "":
		return domain.TripStatusNeedsHome
	case source.Route == nil || needsRouteIgnoringAge(source) || event.Start.Sub(now) > tripLookahead:
		return domain.TripStatusPending
	case source.Route.Seconds == nil:
		return domain.TripStatusNoRoute
	}

	return domain.TripStatusReady
}

func needsRouteIgnoringAge(source domain.TripSource) bool {
	route := source.Route

	return route.Location != source.Event.Location ||
		route.Origin != source.Settings.HomeAddress ||
		!route.Start.Equal(source.Event.Start) ||
		route.Mode != effectiveMode(source)
}

func composeLeaveMessage(claim domain.LeaveClaim, now time.Time) pushsub.Message {
	event := claim.Event
	message := pushsub.Message{
		Title: notifyHiddenLeave,
		Body:  claim.AccountEmail,
		Tag:   "leave-" + event.ID.String(),
		URL:   "/events/" + event.ID.String(),
	}

	if !claim.ShowPreviews {
		return message
	}

	seconds := 0
	if claim.Route.Seconds != nil {
		seconds = *claim.Route.Seconds
	}

	leaveAt := event.Start.Add(-time.Duration(seconds) * time.Second)
	minutes := int(math.Round(leaveAt.Sub(now).Minutes()))
	summary := eventSummaryOf(event)

	if minutes <= 0 {
		message.Title = "Leave now: " + summary
	} else {
		message.Title = fmt.Sprintf("Leave in %d min: %s", minutes, summary)
	}

	message.Body = fmt.Sprintf("%s %s · starts %s", formatTravelDuration(seconds), travelModePhrase(claim.Route.Mode), event.Start.In(eventLocation(event)).Format("15:04"))

	if event.Location != "" {
		message.Body += " · " + event.Location
	}

	return message
}

func formatTravelDuration(seconds int) string {
	minutes := int(math.Ceil(float64(seconds) / 60))

	if minutes < 60 {
		return fmt.Sprintf("%d min", minutes)
	}

	if minutes%60 == 0 {
		return fmt.Sprintf("%d hr", minutes/60)
	}

	return fmt.Sprintf("%d hr %d min", minutes/60, minutes%60)
}

func travelModePhrase(mode domain.TravelMode) string {
	switch mode {
	case domain.TravelModeSubway:
		return "by subway"
	case domain.TravelModeTransit:
		return "by transit"
	case domain.TravelModeDrive:
		return "driving"
	case domain.TravelModeWalk:
		return "walking"
	case domain.TravelModeBike:
		return "by bike"
	case domain.TravelModeOff:
	}

	return ""
}
