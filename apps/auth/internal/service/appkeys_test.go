package service

import (
	"context"
	"errors"
	"testing"

	"github.com/tahminator/forthepeople/apps/auth/internal/domain"
	"github.com/tahminator/forthepeople/internal/encryption"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/secret"
)

const authKey = "auth-auth-auth-auth-auth-auth-au"

type fakeAppKeys struct {
	byApp map[string]domain.AppKey
}

func (f *fakeAppKeys) Find(_ context.Context, app string) (domain.AppKey, error) {
	key, ok := f.byApp[app]
	if !ok {
		return domain.AppKey{}, errs.ErrNotFound
	}

	return key, nil
}

func (f *fakeAppKeys) Create(_ context.Context, key domain.AppKey) error {
	if _, ok := f.byApp[key.App]; ok {
		return errs.ErrConflict
	}

	f.byApp[key.App] = key

	return nil
}

type fakeReviewer map[string]string

func (f fakeReviewer) Review(_ context.Context, token string) (string, error) {
	username, ok := f[token]
	if !ok {
		return "", errors.New("not authenticated")
	}

	return username, nil
}

func newAppKeyService(t *testing.T, keys *fakeAppKeys) *AppKeyService {
	t.Helper()

	sealer, err := encryption.New([]byte(authKey))
	if err != nil {
		t.Fatalf("cipher: %v", err)
	}

	return NewAppKeyService(AppKeyDeps{
		Keys:   keys,
		Sealer: sealer,
		Reviewer: fakeReviewer{
			"cal-token":   "system:serviceaccount:production:cal",
			"fin-token":   "system:serviceaccount:production:fin",
			"other-token": "system:serviceaccount:production:default",
		},
		Clients: testClients(),
		Google:  domain.GoogleClient{ClientID: "google-id", ClientSecret: secret.New("google-secret")},
	})
}

func TestImportedKeyStillOpensDataSealedWithTheOldEnvKey(t *testing.T) {
	oldEnvKey := "0123456789abcdef0123456789abcdef"

	appCipher, err := encryption.New([]byte(oldEnvKey))
	if err != nil {
		t.Fatalf("cipher: %v", err)
	}

	stored := appCipher.EncryptBound("school password", "credentials/u1/password")

	keys := &fakeAppKeys{byApp: map[string]domain.AppKey{}}
	service := newAppKeyService(t, keys)

	if err := service.Import(t.Context(), "cal", secret.New(oldEnvKey)); err != nil {
		t.Fatalf("Import: %v", err)
	}

	if keys.byApp["cal"].SecretKeyCiphertext == oldEnvKey {
		t.Fatal("auth stored the key in plain text")
	}

	secrets, err := service.Secrets(t.Context(), "cal-token")
	if err != nil {
		t.Fatalf("Secrets: %v", err)
	}

	fetched, err := encryption.New([]byte(secrets.SecretKey.Reveal()))
	if err != nil {
		t.Fatalf("cipher from the fetched key: %v", err)
	}

	opened, err := fetched.DecryptBound(stored, "credentials/u1/password")
	if err != nil || opened != "school password" {
		t.Fatalf("opened %q, %v; want the data sealed with the old key", opened, err)
	}

	if secrets.Google == nil || secrets.Google.ClientID != "google-id" {
		t.Errorf("google = %+v, want the Google client for cal", secrets.Google)
	}
}

func TestImport(t *testing.T) {
	existing := "0123456789abcdef0123456789abcdef"

	tests := []struct {
		name    string
		key     string
		wantErr error
	}{
		{name: "the same key again is a no-op", key: existing},
		{name: "a different key is refused", key: "ffffffffffffffffffffffffffffffff", wantErr: domain.ErrKeyMismatch},
		{name: "a key of the wrong length is refused", key: "short", wantErr: domain.ErrBadSecretKey},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := newAppKeyService(t, &fakeAppKeys{byApp: map[string]domain.AppKey{}})
			if err := service.Import(t.Context(), "fin", secret.New(existing)); err != nil {
				t.Fatalf("first Import: %v", err)
			}

			if err := service.Import(t.Context(), "fin", secret.New(tt.key)); !errors.Is(err, tt.wantErr) {
				t.Fatalf("Import error = %v, want %v", err, tt.wantErr)
			}

			secrets, err := service.Secrets(t.Context(), "fin-token")
			if err != nil || secrets.SecretKey.Reveal() != existing {
				t.Fatalf("key = %v, %v; want the first key kept", secrets.SecretKey, err)
			}

			if secrets.Google != nil {
				t.Errorf("google = %+v, want none for fin", secrets.Google)
			}
		})
	}
}

func TestSecretsNeverInventAKeyForAnAppWithData(t *testing.T) {
	keys := &fakeAppKeys{byApp: map[string]domain.AppKey{}}
	service := newAppKeyService(t, keys)

	if _, err := service.Secrets(t.Context(), "fin-token"); !errors.Is(err, errs.ErrUnavailable) {
		t.Fatalf("Secrets without an imported key = %v, want %v", err, errs.ErrUnavailable)
	}

	if len(keys.byApp) != 0 {
		t.Fatalf("stored %v, want nothing until import-key", keys.byApp)
	}

	created, err := service.Generate(t.Context(), "fin")
	if err != nil || !created {
		t.Fatalf("Generate = %t, %v", created, err)
	}

	again, err := service.Generate(t.Context(), "fin")
	if err != nil || again {
		t.Fatalf("second Generate = %t, %v; want a no-op", again, err)
	}

	first, err := service.Secrets(t.Context(), "fin-token")
	if err != nil || len(first.SecretKey.Reveal()) != domain.SecretKeyLength {
		t.Fatalf("Secrets after Generate = %v", err)
	}
}

func TestSecretsRefusals(t *testing.T) {
	for _, token := range []string{"", "forged", "other-token"} {
		service := newAppKeyService(t, &fakeAppKeys{byApp: map[string]domain.AppKey{}})

		if _, err := service.Secrets(t.Context(), token); !errors.Is(err, errs.ErrNotAllowed) {
			t.Errorf("Secrets(%q) error = %v, want %v", token, err, errs.ErrNotAllowed)
		}
	}
}
