package service

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log/slog"

	"github.com/tahminator/forthepeople/apps/auth/internal/domain"
	"github.com/tahminator/forthepeople/apps/auth/internal/repository"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/secret"
)

const keyAlphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"

type Sealer interface {
	EncryptBound(plaintext string, context string) string
	DecryptBound(encoded string, context string) (string, error)
}

type IdentityReviewer interface {
	Review(ctx context.Context, token string) (string, error)
}

type AppKeyService struct {
	keys     repository.AppKeyRepository
	sealer   Sealer
	reviewer IdentityReviewer
	clients  domain.Clients
	google   domain.GoogleClient
}

type AppKeyDeps struct {
	Keys     repository.AppKeyRepository
	Sealer   Sealer
	Reviewer IdentityReviewer
	Clients  domain.Clients
	Google   domain.GoogleClient
}

func NewAppKeyService(deps AppKeyDeps) *AppKeyService {
	return &AppKeyService{keys: deps.Keys, sealer: deps.Sealer, reviewer: deps.Reviewer, clients: deps.Clients, google: deps.Google}
}

func (s *AppKeyService) Secrets(ctx context.Context, identityToken string) (domain.AppSecrets, error) {
	username, err := s.reviewer.Review(ctx, identityToken)
	if err != nil {
		return domain.AppSecrets{}, fmt.Errorf("%w: %w", errs.ErrNotAllowed, err)
	}

	client, ok := s.clients.ByServiceAccount(username)
	if !ok {
		slog.WarnContext(ctx, "app secrets refused", "service_account", username)

		return domain.AppSecrets{}, domain.ErrUnknownApp
	}

	key, err := s.key(ctx, client.ID)
	if err != nil {
		return domain.AppSecrets{}, err
	}

	secrets := domain.AppSecrets{App: client.ID, SecretKey: key}
	if client.Google {
		google := s.google
		secrets.Google = &google
	}

	slog.InfoContext(ctx, "app secrets fetched", "app", client.ID, "service_account", username, "google", client.Google)

	return secrets, nil
}

func (s *AppKeyService) Import(ctx context.Context, app string, key secret.String) error {
	if len(key.Reveal()) != domain.SecretKeyLength {
		return domain.ErrBadSecretKey
	}

	current, err := s.stored(ctx, app)
	if err == nil {
		if current.Reveal() != key.Reveal() {
			return domain.ErrKeyMismatch
		}

		return nil
	}

	if !errors.Is(err, errs.ErrNotFound) {
		return err
	}

	return s.keys.Create(ctx, domain.AppKey{App: app, SecretKeyCiphertext: s.sealer.EncryptBound(key.Reveal(), domain.AppKeyContext(app))})
}

func (s *AppKeyService) key(ctx context.Context, app string) (secret.String, error) {
	key, err := s.stored(ctx, app)
	if errors.Is(err, errs.ErrNotFound) {
		return secret.String{}, fmt.Errorf("%w: auth holds no key for %s; run just auth import-key %s with its current SECRET_KEY first, or import-key -generate for a new app", errs.ErrUnavailable, app, app)
	}

	return key, err
}

func (s *AppKeyService) Generate(ctx context.Context, app string) (bool, error) {
	_, err := s.stored(ctx, app)
	if err == nil {
		return false, nil
	}

	if !errors.Is(err, errs.ErrNotFound) {
		return false, err
	}

	generated := secret.New(randomKey())

	err = s.keys.Create(ctx, domain.AppKey{App: app, SecretKeyCiphertext: s.sealer.EncryptBound(generated.Reveal(), domain.AppKeyContext(app))})
	if errors.Is(err, errs.ErrConflict) {
		return false, nil
	}

	if err != nil {
		return false, err
	}

	slog.InfoContext(ctx, "generated a secret key for a new app", "app", app)

	return true, nil
}

func (s *AppKeyService) stored(ctx context.Context, app string) (secret.String, error) {
	stored, err := s.keys.Find(ctx, app)
	if err != nil {
		return secret.String{}, err
	}

	plaintext, err := s.sealer.DecryptBound(stored.SecretKeyCiphertext, domain.AppKeyContext(app))
	if err != nil {
		return secret.String{}, fmt.Errorf("open %s's key: %w", app, err)
	}

	return secret.New(plaintext), nil
}

func randomKey() string {
	buf := make([]byte, domain.SecretKeyLength)
	_, _ = rand.Read(buf)

	for i, b := range buf {
		buf[i] = keyAlphabet[int(b)%len(keyAlphabet)]
	}

	return string(buf)
}
