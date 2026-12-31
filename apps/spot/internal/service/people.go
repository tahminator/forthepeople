package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/apps/spot/internal/domain"
	"github.com/tahminator/forthepeople/apps/spot/internal/repository"
	"github.com/tahminator/forthepeople/apps/spot/internal/spotify"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/pushsub"
	"github.com/tahminator/forthepeople/internal/ratelimit"
	"github.com/tahminator/forthepeople/internal/secret"
)

const (
	announceTimeout = 30 * time.Second
	macSignInKey    = "all"
)

const scopeMacSignIn ratelimit.Scope = "mac_sign_in"

var errRefusedToken = fmt.Errorf("%w: Spotify didn't accept this access token", errs.ErrInvalid)

var macSignInLimit = ratelimit.Limit{Scope: scopeMacSignIn, Max: 60, Window: time.Hour}

type Notifier interface {
	SendToUser(ctx context.Context, userID uuid.UUID, message pushsub.Message) error
}

type ProfileReader interface {
	Profile(ctx context.Context, token secret.String) (spotify.Profile, error)
}

type PeopleService struct {
	people   repository.PeopleRepository
	api      ProfileReader
	notifier Notifier
	limiter  *ratelimit.Limiter
}

func NewPeopleService(people repository.PeopleRepository, api ProfileReader, notifier Notifier, limiter *ratelimit.Limiter) *PeopleService {
	return &PeopleService{people: people, api: api, notifier: notifier, limiter: limiter}
}

func (s *PeopleService) List(ctx context.Context) ([]domain.Person, error) {
	return s.people.List(ctx)
}

func (s *PeopleService) Remove(ctx context.Context, spotifyUserID string) error {
	return s.people.Delete(ctx, spotifyUserID)
}

func (s *PeopleService) SignedInOnWeb(ctx context.Context, userID uuid.UUID, profile spotify.Profile) error {
	added, err := s.people.SeenOnWeb(ctx, domain.PersonSeen{
		SpotifyUserID: profile.ID,
		DisplayName:   profile.Name(),
		UserID:        &userID,
	})
	if err != nil {
		return err
	}

	s.announce(ctx, profile, added)

	return nil
}

func (s *PeopleService) SignedInOnMac(ctx context.Context, token secret.String) error {
	decision, err := s.limiter.Allow(ctx, macSignInLimit, macSignInKey)
	if err != nil {
		return fmt.Errorf("check sign-in limit: %w", err)
	}

	if !decision.Allowed {
		return &errs.ThrottledError{RetryAfter: decision.RetryAfter}
	}

	profile, err := s.api.Profile(ctx, token)
	if errors.Is(err, spotify.ErrRevoked) {
		return errRefusedToken
	}

	if err != nil {
		return err
	}

	added, err := s.people.SeenOnMac(ctx, domain.PersonSeen{SpotifyUserID: profile.ID, DisplayName: profile.Name()})
	if err != nil {
		return err
	}

	s.announce(ctx, profile, added)

	return nil
}

func (s *PeopleService) announce(ctx context.Context, profile spotify.Profile, added bool) {
	if !added {
		return
	}

	go func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), announceTimeout)
		defer cancel()

		if err := s.notifyAdmins(ctx, profile.Name()); err != nil {
			slog.WarnContext(ctx, "tell admins about a new person", "err", err)
		}
	}()
}

func (s *PeopleService) notifyAdmins(ctx context.Context, name string) error {
	people, err := s.people.List(ctx)
	if err != nil {
		return err
	}

	admins, err := s.people.AdminIDs(ctx)
	if err != nil {
		return err
	}

	message := pushsub.Message{Title: domain.App, Body: newPersonText(name, len(people)), Tag: "spotify-people", URL: "/settings/admin"}

	for _, admin := range admins {
		if err := s.notifier.SendToUser(ctx, admin, message); err != nil {
			return err
		}
	}

	return nil
}

func newPersonText(name string, used int) string {
	if used >= domain.SpotifyPeopleLimit {
		return fmt.Sprintf("%s started using spot. All %d Spotify spots are taken, so nobody else can join yet.", name, domain.SpotifyPeopleLimit)
	}

	return fmt.Sprintf("%s started using spot. %d of %d Spotify spots are taken.", name, used, domain.SpotifyPeopleLimit)
}
