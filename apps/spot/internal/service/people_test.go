package service

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/apps/spot/internal/domain"
	"github.com/tahminator/forthepeople/apps/spot/internal/spotify"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/pushsub"
	"github.com/tahminator/forthepeople/internal/ratelimit"
	"github.com/tahminator/forthepeople/internal/secret"
)

type fakePeople struct {
	rows []domain.Person
}

func (f *fakePeople) SeenOnWeb(_ context.Context, seen domain.PersonSeen) (bool, error) {
	return f.add(seen), nil
}

func (f *fakePeople) SeenOnMac(_ context.Context, seen domain.PersonSeen) (bool, error) {
	return f.add(seen), nil
}

func (f *fakePeople) List(context.Context) ([]domain.Person, error) {
	return f.rows, nil
}

func (*fakePeople) Delete(context.Context, string) error {
	return nil
}

func (*fakePeople) AdminIDs(context.Context) ([]uuid.UUID, error) {
	return []uuid.UUID{uuid.New()}, nil
}

func (f *fakePeople) add(seen domain.PersonSeen) bool {
	if slices.ContainsFunc(f.rows, func(row domain.Person) bool { return row.SpotifyUserID == seen.SpotifyUserID }) {
		return false
	}

	f.rows = append(f.rows, domain.Person{SpotifyUserID: seen.SpotifyUserID, DisplayName: seen.DisplayName})

	return true
}

type fakeNotifier struct {
	sent chan pushsub.Message
}

func (f fakeNotifier) SendToUser(_ context.Context, _ uuid.UUID, message pushsub.Message) error {
	f.sent <- message

	return nil
}

type fakeLimits struct {
	ratelimit.Store

	hits int
}

func (f *fakeLimits) Hit(context.Context, ratelimit.Scope, string, time.Duration) (ratelimit.Hit, error) {
	f.hits++

	return ratelimit.Hit{Hits: f.hits, RetryAfter: time.Minute}, nil
}

func (*fakeLimits) DeleteExpired(context.Context) error {
	return nil
}

func TestOnePersonOnBothAppsIsCountedOnce(t *testing.T) {
	people := &fakePeople{}
	sent := make(chan pushsub.Message, 2)
	service := NewPeopleService(people, &fakeAPI{}, fakeNotifier{sent: sent}, ratelimit.NewLimiter(&fakeLimits{}))

	if err := service.SignedInOnMac(t.Context(), secret.New("token")); err != nil {
		t.Fatal(err)
	}

	if message := <-sent; message.Body != "Ada started using spot. 1 of 5 Spotify spots are taken." || message.URL != "/settings/admin" {
		t.Fatalf("message = %+v", message)
	}

	profile, _ := (&fakeAPI{}).Profile(t.Context(), secret.String{})

	if err := service.SignedInOnWeb(t.Context(), uuid.New(), profile); err != nil {
		t.Fatal(err)
	}

	if len(people.rows) != 1 || len(sent) != 0 {
		t.Fatalf("counted %d people and sent %d more messages, want 1 and 0", len(people.rows), len(sent))
	}
}

func TestFullTextWarnsAboutTheNextPerson(t *testing.T) {
	const want = "Ada started using spot. All 5 Spotify spots are taken, so nobody else can join yet."

	if got := newPersonText("Ada", domain.SpotifyPeopleLimit); got != want {
		t.Fatalf("text = %q, want %q", got, want)
	}
}

func TestMacSignInNeedsAWorkingToken(t *testing.T) {
	people := &fakePeople{}
	service := NewPeopleService(people, &fakeAPI{err: spotify.ErrRevoked}, fakeNotifier{}, ratelimit.NewLimiter(&fakeLimits{}))

	if err := service.SignedInOnMac(t.Context(), secret.New("forged")); !errors.Is(err, errs.ErrInvalid) || len(people.rows) != 0 {
		t.Fatalf("SignedInOnMac() = %v with %d people, want refused", err, len(people.rows))
	}
}

func TestMacSignInsAreLimited(t *testing.T) {
	service := NewPeopleService(&fakePeople{}, &fakeAPI{}, fakeNotifier{}, ratelimit.NewLimiter(&fakeLimits{hits: macSignInLimit.Max}))

	if err := service.SignedInOnMac(t.Context(), secret.New("token")); !errors.Is(err, errs.ErrThrottled) {
		t.Fatalf("SignedInOnMac() = %v, want throttled", err)
	}
}
