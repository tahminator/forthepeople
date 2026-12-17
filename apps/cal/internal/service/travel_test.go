package service

import (
	"context"
	"errors"
	"testing"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
	"github.com/tahminator/forthepeople/apps/cal/internal/repository"
	"github.com/tahminator/forthepeople/apps/cal/internal/travel"
	"github.com/tahminator/forthepeople/internal/errs"
)

type fakeTrips struct {
	repository.TripRepository
	source    domain.TripSource
	due       []domain.TripSource
	saved     []domain.TripRoute
	override  *domain.TravelMode
	claims    []domain.LeaveClaim
	leave     *int
	homeSaved string
}

func (f *fakeTrips) Source(context.Context, uuid.UUID, uuid.UUID) (domain.TripSource, error) {
	return f.source, nil
}

func (f *fakeTrips) SaveRoute(_ context.Context, _, _ uuid.UUID, route domain.TripRoute) error {
	f.saved = append(f.saved, route)

	return nil
}

func (f *fakeTrips) SetOverride(_ context.Context, _, _ uuid.UUID, mode *domain.TravelMode) error {
	f.override = mode
	f.source.Override = mode

	return nil
}

func (f *fakeTrips) DueSources(context.Context, time.Time, time.Duration, time.Duration, int) ([]domain.TripSource, error) {
	return f.due, nil
}

func (f *fakeTrips) ClaimLeaveAlerts(context.Context, time.Time, time.Duration) ([]domain.LeaveClaim, error) {
	return f.claims, nil
}

func (f *fakeTrips) SetLeaveMinutes(_ context.Context, _ uuid.UUID, minutes *int) error {
	f.leave = minutes

	return nil
}

func (f *fakeTrips) SetHomeAddress(_ context.Context, _ uuid.UUID, address string) error {
	f.homeSaved = address

	return nil
}

type fakeRouter struct {
	duration time.Duration
	err      error
	requests []travel.Request
}

func (f *fakeRouter) Duration(_ context.Context, request travel.Request) (time.Duration, error) {
	f.requests = append(f.requests, request)

	return f.duration, f.err
}

var travelNow = time.Date(2026, time.December, 17, 18, 0, 0, 0, time.UTC)

func tripSource(start time.Time) domain.TripSource {
	return domain.TripSource{
		Event: domain.Event{
			ID:     uuid.MustParse("00000000-0000-7000-8000-000000000001"),
			UserID: uuid.MustParse("00000000-0000-7000-8000-000000000002"),
			EventData: domain.EventData{
				Summary:  "Dinner",
				Location: "Katz's Delicatessen, 205 E Houston St",
				Start:    start,
				End:      start.Add(time.Hour),
				Status:   domain.EventStatusConfirmed,
				TimeZone: "America/New_York",
			},
		},
		Settings: domain.TravelSettings{Mode: domain.TravelModeSubway, HomeAddress: "1 Main St, Brooklyn"},
	}
}

func newTestTravel(trips *fakeTrips, router travel.Router, push *fakePushDispatcher) *TravelService {
	return NewTravelService(trips, TravelProviders{Router: router}, push, func() time.Time { return travelNow })
}

func TestTripRoutesFromHomeWithTheEffectiveMode(t *testing.T) {
	start := travelNow.Add(2 * time.Hour)
	drive := domain.TravelModeDrive

	tests := []struct {
		name     string
		override *domain.TravelMode
		want     domain.TravelMode
	}{
		{name: "default subway", want: domain.TravelModeSubway},
		{name: "event override", override: &drive, want: domain.TravelModeDrive},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := tripSource(start)
			source.Override = tt.override
			trips := &fakeTrips{source: source}
			router := &fakeRouter{duration: 32*time.Minute + 10*time.Second}

			trip, err := newTestTravel(trips, router, &fakePushDispatcher{}).Trip(context.Background(), source.Event.UserID, source.Event.ID)
			if err != nil {
				t.Fatal(err)
			}

			if len(router.requests) != 1 {
				t.Fatalf("requests = %d, want 1", len(router.requests))
			}

			request := router.requests[0]
			if request.Origin != "1 Main St, Brooklyn" || request.Mode != tt.want || !request.ArriveBy.Equal(start) {
				t.Fatalf("request = %+v", request)
			}

			if trip.Status != domain.TripStatusReady || trip.Mode != tt.want {
				t.Fatalf("trip = %+v", trip)
			}

			leave := trip.LeaveAt()
			if leave == nil || !leave.Equal(start.Add(-1930*time.Second)) {
				t.Fatalf("leave at = %v", leave)
			}
		})
	}
}

func TestTripStatusWithoutARoute(t *testing.T) {
	start := travelNow.Add(2 * time.Hour)
	off := domain.TravelModeOff

	tests := []struct {
		name    string
		mutate  func(*domain.TripSource)
		router  travel.Router
		want    domain.TripStatus
		routed  bool
		wantErr bool
	}{
		{name: "no api key", mutate: func(*domain.TripSource) {}, want: domain.TripStatusUnavailable},
		{name: "off", mutate: func(s *domain.TripSource) { s.Override = &off }, router: &fakeRouter{}, want: domain.TripStatusOff},
		{name: "no location", mutate: func(s *domain.TripSource) { s.Event.Location = "" }, router: &fakeRouter{}, want: domain.TripStatusNotRoutable},
		{name: "meeting link", mutate: func(s *domain.TripSource) { s.Event.Location = "https://zoom.us/j/1" }, router: &fakeRouter{}, want: domain.TripStatusNotRoutable},
		{name: "all day", mutate: func(s *domain.TripSource) { s.Event.AllDay = true }, router: &fakeRouter{}, want: domain.TripStatusNotRoutable},
		{name: "past", mutate: func(s *domain.TripSource) { s.Event.Start = travelNow.Add(-time.Minute) }, router: &fakeRouter{}, want: domain.TripStatusNotRoutable},
		{name: "no home", mutate: func(s *domain.TripSource) { s.Settings.HomeAddress = "" }, router: &fakeRouter{}, want: domain.TripStatusNeedsHome},
		{name: "beyond a week", mutate: func(s *domain.TripSource) { s.Event.Start = travelNow.Add(8 * 24 * time.Hour) }, router: &fakeRouter{}, want: domain.TripStatusPending},
		{name: "no route", mutate: func(*domain.TripSource) {}, router: &fakeRouter{err: travel.ErrNoRoute}, want: domain.TripStatusNoRoute, routed: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := tripSource(start)
			tt.mutate(&source)
			trips := &fakeTrips{source: source}

			trip, err := newTestTravel(trips, tt.router, &fakePushDispatcher{}).Trip(context.Background(), source.Event.UserID, source.Event.ID)
			if err != nil {
				t.Fatal(err)
			}

			if trip.Status != tt.want {
				t.Fatalf("status = %q, want %q", trip.Status, tt.want)
			}

			if trip.Route != nil {
				t.Fatalf("route = %+v, want none", trip.Route)
			}

			if routed := len(trips.saved) > 0; routed != tt.routed {
				t.Fatalf("routed = %v, want %v", routed, tt.routed)
			}
		})
	}
}

func TestTripReusesAFreshRoute(t *testing.T) {
	start := travelNow.Add(2 * time.Hour)
	source := tripSource(start)
	seconds := 1200
	source.Route = &domain.TripRoute{
		Seconds:  &seconds,
		Origin:   source.Settings.HomeAddress,
		Location: source.Event.Location,
		Start:    start,
		Mode:     domain.TravelModeSubway,
		At:       travelNow.Add(-5 * time.Minute),
	}
	router := &fakeRouter{duration: time.Hour}

	trip, err := newTestTravel(&fakeTrips{source: source}, router, &fakePushDispatcher{}).Trip(context.Background(), source.Event.UserID, source.Event.ID)
	if err != nil {
		t.Fatal(err)
	}

	if len(router.requests) != 0 || trip.Route == nil || *trip.Route.Seconds != seconds {
		t.Fatalf("requests = %d, trip = %+v", len(router.requests), trip)
	}

	source.Settings.HomeAddress = "2 New Home Rd"
	trip, err = newTestTravel(&fakeTrips{source: source}, router, &fakePushDispatcher{}).Trip(context.Background(), source.Event.UserID, source.Event.ID)
	if err != nil {
		t.Fatal(err)
	}

	if len(router.requests) != 1 || *trip.Route.Seconds != 3600 {
		t.Fatalf("a changed home must reroute: requests = %d, trip = %+v", len(router.requests), trip)
	}
}

func TestSetModeRejectsUnknownModes(t *testing.T) {
	bogus := domain.TravelMode("teleport")
	trips := &fakeTrips{source: tripSource(travelNow.Add(time.Hour))}

	_, err := newTestTravel(trips, &fakeRouter{}, &fakePushDispatcher{}).SetMode(context.Background(), uuid.Nil(), uuid.Nil(), &bogus)
	if !errors.Is(err, errs.ErrInvalid) {
		t.Fatalf("err = %v, want ErrInvalid", err)
	}

	if trips.override != nil {
		t.Fatal("an invalid mode must not be saved")
	}
}

func TestTravelSettingsValidation(t *testing.T) {
	service := newTestTravel(&fakeTrips{}, nil, &fakePushDispatcher{})
	ctx := context.Background()
	seven := 7

	if err := service.SetLeaveMinutes(ctx, uuid.Nil(), &seven); !errors.Is(err, errs.ErrInvalid) {
		t.Fatalf("leave 7 err = %v", err)
	}

	if err := service.SetTravelMode(ctx, uuid.Nil(), domain.TravelModeOff); !errors.Is(err, errs.ErrInvalid) {
		t.Fatalf("default off err = %v", err)
	}

	trips := &fakeTrips{}
	if err := newTestTravel(trips, nil, &fakePushDispatcher{}).SetHomeAddress(ctx, uuid.Nil(), "  1 Main St  "); err != nil || trips.homeSaved != "1 Main St" {
		t.Fatalf("home = %q, err = %v", trips.homeSaved, err)
	}
}

func TestRunOnceRoutesDueTripsAndSendsLeaveAlerts(t *testing.T) {
	start := travelNow.Add(45 * time.Minute)
	seconds := 32 * 60
	due := tripSource(start)
	claim := domain.LeaveClaim{
		Event:        due.Event,
		Route:        domain.TripRoute{Seconds: &seconds, Mode: domain.TravelModeSubway},
		Send:         true,
		AccountEmail: "me@example.com",
		ShowPreviews: true,
		LeaveMinutes: 10,
	}
	late := claim
	late.Send = false
	trips := &fakeTrips{due: []domain.TripSource{due}, claims: []domain.LeaveClaim{claim, late}}
	push := &fakePushDispatcher{enabled: true}

	newTestTravel(trips, &fakeRouter{duration: 32 * time.Minute}, push).RunOnce(context.Background(), travelNow)

	if len(trips.saved) != 1 {
		t.Fatalf("saved = %d, want 1", len(trips.saved))
	}

	if len(push.sent) != 1 {
		t.Fatalf("sent = %d, want 1", len(push.sent))
	}

	message := push.sent[0].message
	if message.Title != "Leave in 13 min: Dinner" {
		t.Fatalf("title = %q", message.Title)
	}

	if message.Body != "32 min by subway · starts 13:45 · Katz's Delicatessen, 205 E Houston St" {
		t.Fatalf("body = %q", message.Body)
	}

	if message.Tag != "leave-"+due.Event.ID.String() || message.URL != "/events/"+due.Event.ID.String() {
		t.Fatalf("tag = %q, url = %q", message.Tag, message.URL)
	}
}

func TestLeaveMessageHidesDetailsWithoutPreviews(t *testing.T) {
	seconds := 600
	claim := domain.LeaveClaim{
		Event:        tripSource(travelNow.Add(5 * time.Minute)).Event,
		Route:        domain.TripRoute{Seconds: &seconds, Mode: domain.TravelModeWalk},
		AccountEmail: "me@example.com",
	}

	message := composeLeaveMessage(claim, travelNow)
	if message.Title != notifyHiddenLeave || message.Body != "me@example.com" {
		t.Fatalf("message = %+v", message)
	}

	claim.ShowPreviews = true
	if got := composeLeaveMessage(claim, travelNow).Title; got != "Leave now: Dinner" {
		t.Fatalf("title = %q", got)
	}
}

func TestRunOnceDoesNothingWithoutAKey(t *testing.T) {
	trips := &fakeTrips{due: []domain.TripSource{tripSource(travelNow.Add(time.Hour))}}
	push := &fakePushDispatcher{enabled: true}

	newTestTravel(trips, nil, push).RunOnce(context.Background(), travelNow)

	if len(trips.saved) != 0 || len(push.sent) != 0 {
		t.Fatal("no key must mean no routing and no alerts")
	}
}

func TestFormatTravelDuration(t *testing.T) {
	tests := map[int]string{59: "1 min", 1920: "32 min", 3600: "1 hr", 3900: "1 hr 5 min"}

	for seconds, want := range tests {
		if got := formatTravelDuration(seconds); got != want {
			t.Errorf("formatTravelDuration(%d) = %q, want %q", seconds, got, want)
		}
	}
}

func TestOnlineEventsAreOptIn(t *testing.T) {
	start := travelNow.Add(2 * time.Hour)
	source := tripSource(start)
	source.Event.ConferenceURL = "https://zoom.us/j/1"
	router := &fakeRouter{duration: 20 * time.Minute}
	trips := &fakeTrips{source: source}
	service := newTestTravel(trips, router, &fakePushDispatcher{})

	trip, err := service.Trip(context.Background(), source.Event.UserID, source.Event.ID)
	if err != nil {
		t.Fatal(err)
	}

	if trip.Status != domain.TripStatusOnline || trip.Mode != domain.TravelModeOff || len(router.requests) != 0 {
		t.Fatalf("online default: trip = %+v, requests = %d", trip, len(router.requests))
	}

	walk := domain.TravelModeWalk

	trip, err = service.SetMode(context.Background(), source.Event.UserID, source.Event.ID, &walk)
	if err != nil {
		t.Fatal(err)
	}

	if trip.Status != domain.TripStatusReady || len(router.requests) != 1 || router.requests[0].Mode != domain.TravelModeWalk {
		t.Fatalf("opted in: trip = %+v, requests = %+v", trip, router.requests)
	}
}

type fakePlaces struct {
	inputs []string
}

func (f *fakePlaces) Suggest(_ context.Context, input string) ([]domain.PlaceSuggestion, error) {
	f.inputs = append(f.inputs, input)

	return []domain.PlaceSuggestion{{Text: input + ", Brooklyn, NY, USA"}}, nil
}

func TestSuggestPlaces(t *testing.T) {
	places := &fakePlaces{}
	service := NewTravelService(&fakeTrips{}, TravelProviders{Places: places}, &fakePushDispatcher{}, nil)
	ctx := context.Background()

	short, err := service.SuggestPlaces(ctx, " 48 ")
	if err != nil || len(short) != 0 || len(places.inputs) != 0 {
		t.Fatalf("short input must not call places: %v %v %v", short, err, places.inputs)
	}

	got, err := service.SuggestPlaces(ctx, " 480 Atlantic ")
	if err != nil || len(got) != 1 || places.inputs[0] != "480 Atlantic" {
		t.Fatalf("got = %v, err = %v, inputs = %v", got, err, places.inputs)
	}

	_, err = NewTravelService(&fakeTrips{}, TravelProviders{}, &fakePushDispatcher{}, nil).SuggestPlaces(ctx, "480 Atlantic")
	if !errors.Is(err, errs.ErrUnavailable) {
		t.Fatalf("no key err = %v", err)
	}
}
