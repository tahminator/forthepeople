package service_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/apps/sklcreds/internal/domain"
	"github.com/tahminator/forthepeople/apps/sklcreds/internal/service"
	"github.com/tahminator/forthepeople/apps/sklcreds/internal/totp"
	"github.com/tahminator/forthepeople/internal/encryption"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/secret"
)

const (
	rfcBase32 = "GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ"
	password  = "correct horse battery staple"
)

type fakeCredentials struct {
	rows    map[uuid.UUID]domain.Credentials
	upserts int
}

func newFakeCredentials() *fakeCredentials {
	return &fakeCredentials{rows: map[uuid.UUID]domain.Credentials{}}
}

func (f *fakeCredentials) Find(_ context.Context, userID uuid.UUID) (domain.Credentials, error) {
	row, ok := f.rows[userID]
	if !ok {
		return domain.Credentials{}, errs.ErrNotFound
	}

	return row, nil
}

func (f *fakeCredentials) Upsert(_ context.Context, credentials domain.Credentials) (domain.Credentials, error) {
	f.upserts++

	credentials.UpdatedAt = time.Unix(int64(f.upserts), 0)
	f.rows[credentials.UserID] = credentials

	return credentials, nil
}

func (f *fakeCredentials) Delete(_ context.Context, userID uuid.UUID) error {
	delete(f.rows, userID)

	return nil
}

func newCipher(t *testing.T) *encryption.Cipher {
	t.Helper()

	cipher, err := encryption.New([]byte("0123456789abcdefghijklmnopqrstuv"))
	if err != nil {
		t.Fatal(err)
	}

	return cipher
}

func newService(t *testing.T, repo *fakeCredentials, at time.Time) (*service.CredentialService, *encryption.Cipher) {
	t.Helper()

	cipher := newCipher(t)

	return service.NewCredentialService(repo, cipher, func() time.Time { return at }), cipher
}

func input(email, pass, authenticator string) service.CredentialInput {
	return service.CredentialInput{Email: email, Password: secret.New(pass), Authenticator: secret.New(authenticator)}
}

func TestSaveEncryptsWithBoundAdditionalData(t *testing.T) {
	repo := newFakeCredentials()
	svc, cipher := newService(t, repo, time.Unix(59, 0))
	userID := uuid.New()

	saved, err := svc.Save(t.Context(), userID, input(" ada@school.edu ", password, "otpauth://totp/School:ada?secret="+strings.ToLower(rfcBase32)+"&digits=8&algorithm=sha256&period=60"))
	if err != nil {
		t.Fatal(err)
	}

	if saved.Email != "ada@school.edu" || saved.TOTPAlgorithm != domain.TOTPAlgorithmSHA256 || saved.TOTPDigits != 8 || saved.TOTPPeriodSeconds != 60 {
		t.Errorf("saved = %+v", saved)
	}

	stored := repo.rows[userID]

	for _, ciphertext := range []string{stored.PasswordCiphertext, stored.TOTPSecretCiphertext} {
		if strings.Contains(ciphertext, password) || strings.Contains(strings.ToUpper(ciphertext), rfcBase32) {
			t.Fatalf("ciphertext %q holds plaintext", ciphertext)
		}
	}

	tests := []struct {
		name       string
		ciphertext string
		context    string
		want       string
	}{
		{name: "password opens with its own user and column", ciphertext: stored.PasswordCiphertext, context: "credentials/" + userID.String() + "/password", want: password},
		{name: "key opens normalized with its own user and column", ciphertext: stored.TOTPSecretCiphertext, context: "credentials/" + userID.String() + "/totp_secret", want: rfcBase32},
		{name: "password refuses the key's column", ciphertext: stored.PasswordCiphertext, context: "credentials/" + userID.String() + "/totp_secret"},
		{name: "key refuses the password's column", ciphertext: stored.TOTPSecretCiphertext, context: "credentials/" + userID.String() + "/password"},
		{name: "password refuses another user", ciphertext: stored.PasswordCiphertext, context: "credentials/" + uuid.New().String() + "/password"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := cipher.DecryptBound(tt.ciphertext, tt.context)

			if tt.want == "" {
				if err == nil {
					t.Fatalf("opened %q with the wrong additional data", got)
				}

				return
			}

			if err != nil || got != tt.want {
				t.Fatalf("DecryptBound = %q, %v, want %q", got, err, tt.want)
			}
		})
	}
}

func TestSaveRejectsInvalidInputWithoutStoring(t *testing.T) {
	tests := []struct {
		name  string
		input service.CredentialInput
		want  error
	}{
		{name: "empty email", input: input("  ", password, rfcBase32), want: service.ErrInvalidEmail},
		{name: "not an email", input: input("ada", password, rfcBase32), want: service.ErrInvalidEmail},
		{name: "named address", input: input("Ada <ada@school.edu>", password, rfcBase32), want: service.ErrInvalidEmail},
		{name: "two addresses", input: input("ada@school.edu, bob@school.edu", password, rfcBase32), want: service.ErrInvalidEmail},
		{name: "empty password", input: input("ada@school.edu", "", rfcBase32), want: service.ErrEmptyPassword},
		{name: "missing authenticator", input: input("ada@school.edu", password, ""), want: totp.ErrMissing},
		{name: "hotp authenticator", input: input("ada@school.edu", password, "otpauth://hotp/ada?secret="+rfcBase32), want: totp.ErrCounter},
		{name: "invalid key", input: input("ada@school.edu", password, "not a key!"), want: totp.ErrNotBase32},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newFakeCredentials()
			svc, _ := newService(t, repo, time.Unix(59, 0))

			_, err := svc.Save(t.Context(), uuid.New(), tt.input)

			if !errors.Is(err, tt.want) || !errors.Is(err, errs.ErrInvalid) {
				t.Fatalf("Save error = %v, want %v", err, tt.want)
			}

			if repo.upserts != 0 {
				t.Errorf("stored %d sets after a refused save", repo.upserts)
			}
		})
	}
}

func TestSaveReplacesAndLoginUsesTheLatestSet(t *testing.T) {
	repo := newFakeCredentials()
	svc, _ := newService(t, repo, time.Unix(59, 0))
	userID := uuid.New()

	if _, err := svc.Save(t.Context(), userID, input("old@school.edu", "old password", "JBSWY3DPEHPK3PXP")); err != nil {
		t.Fatal(err)
	}

	if _, err := svc.Save(t.Context(), userID, input("ada@school.edu", password, "otpauth://totp/ada?secret="+rfcBase32+"&digits=8")); err != nil {
		t.Fatal(err)
	}

	if len(repo.rows) != 1 {
		t.Fatalf("got %d sets, want one per user", len(repo.rows))
	}

	login, err := svc.Login(t.Context(), userID)
	if err != nil {
		t.Fatal(err)
	}

	if login.Email != "ada@school.edu" || login.Password.Reveal() != password {
		t.Errorf("login = %s with password %q", login.Email, login.Password.Reveal())
	}

	if login.TOTP.Code != "94287082" || login.TOTP.Remaining != time.Second {
		t.Errorf("totp = %+v, want the RFC 6238 code at 59s with 1s left", login.TOTP)
	}
}

func TestLoginKeepsUsersApart(t *testing.T) {
	repo := newFakeCredentials()
	svc, _ := newService(t, repo, time.Unix(1_111_111_109, 0))
	ada, bob := uuid.New(), uuid.New()

	if _, err := svc.Save(t.Context(), ada, input("ada@school.edu", password, rfcBase32)); err != nil {
		t.Fatal(err)
	}

	repo.rows[bob] = domain.Credentials{
		UserID:               bob,
		Email:                "bob@school.edu",
		PasswordCiphertext:   repo.rows[ada].PasswordCiphertext,
		TOTPSecretCiphertext: repo.rows[ada].TOTPSecretCiphertext,
		TOTPAlgorithm:        domain.TOTPAlgorithmSHA1,
		TOTPDigits:           6,
		TOTPPeriodSeconds:    30,
	}

	login, err := svc.Login(t.Context(), ada)
	if err != nil || login.TOTP.Code != "081804" {
		t.Fatalf("ada's login = %+v, %v, want code 081804", login.TOTP, err)
	}

	if _, err := svc.Login(t.Context(), bob); err == nil || errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("bob's login with ada's ciphertext err = %v, want a decryption failure", err)
	}
}

func TestDeleteAndNotFound(t *testing.T) {
	repo := newFakeCredentials()
	svc, _ := newService(t, repo, time.Unix(59, 0))
	userID := uuid.New()

	if _, err := svc.Save(t.Context(), userID, input("ada@school.edu", password, rfcBase32)); err != nil {
		t.Fatal(err)
	}

	if err := svc.Delete(t.Context(), userID); err != nil {
		t.Fatal(err)
	}

	if err := svc.Delete(t.Context(), userID); err != nil {
		t.Fatalf("deleting again = %v, want nil", err)
	}

	if _, err := svc.Find(t.Context(), userID); !errors.Is(err, domain.ErrNoCredentials) || !errors.Is(err, errs.ErrNotFound) {
		t.Errorf("Find after delete = %v, want ErrNoCredentials", err)
	}

	if _, err := svc.Login(t.Context(), userID); !errors.Is(err, domain.ErrNoCredentials) {
		t.Errorf("Login after delete = %v, want ErrNoCredentials", err)
	}
}
