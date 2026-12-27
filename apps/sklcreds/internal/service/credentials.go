package service

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/apps/sklcreds/internal/domain"
	"github.com/tahminator/forthepeople/apps/sklcreds/internal/repository"
	"github.com/tahminator/forthepeople/apps/sklcreds/internal/totp"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/secret"
)

const (
	columnPassword   = "password"
	columnTOTPSecret = "totp_secret"
)

var (
	ErrInvalidEmail  = fmt.Errorf("%w: enter one school email address, such as ada@school.edu", errs.ErrInvalid)
	ErrEmptyPassword = fmt.Errorf("%w: enter your school password", errs.ErrInvalid)
)

type Sealer interface {
	EncryptBound(plaintext string, context string) string
	DecryptBound(encoded string, context string) (string, error)
}

type CredentialInput struct {
	Email         string
	Password      secret.String
	Authenticator secret.String
}

type CredentialService struct {
	credentials repository.CredentialRepository
	sealer      Sealer
	now         func() time.Time
}

func NewCredentialService(credentials repository.CredentialRepository, sealer Sealer, now func() time.Time) *CredentialService {
	return &CredentialService{credentials: credentials, sealer: sealer, now: now}
}

func (s *CredentialService) Find(ctx context.Context, userID uuid.UUID) (domain.Credentials, error) {
	credentials, err := s.credentials.Find(ctx, userID)
	if errors.Is(err, errs.ErrNotFound) {
		return domain.Credentials{}, domain.ErrNoCredentials
	}

	if err != nil {
		return domain.Credentials{}, fmt.Errorf("find credentials: %w", err)
	}

	return credentials, nil
}

func (s *CredentialService) Save(ctx context.Context, userID uuid.UUID, input CredentialInput) (domain.Credentials, error) {
	email, err := parseEmail(input.Email)
	if err != nil {
		return domain.Credentials{}, err
	}

	if input.Password.IsEmpty() {
		return domain.Credentials{}, ErrEmptyPassword
	}

	key, err := totp.Parse(input.Authenticator.Reveal())
	if err != nil {
		return domain.Credentials{}, err
	}

	saved, err := s.credentials.Upsert(ctx, domain.Credentials{
		UserID:               userID,
		Email:                email,
		PasswordCiphertext:   s.sealer.EncryptBound(input.Password.Reveal(), sealContext(userID, columnPassword)),
		TOTPSecretCiphertext: s.sealer.EncryptBound(key.EncodedSecret(), sealContext(userID, columnTOTPSecret)),
		TOTPAlgorithm:        key.Settings.Algorithm,
		TOTPDigits:           key.Settings.Digits,
		TOTPPeriodSeconds:    int(key.Settings.Period / time.Second),
	})
	if err != nil {
		return domain.Credentials{}, fmt.Errorf("save credentials: %w", err)
	}

	return saved, nil
}

func (s *CredentialService) Delete(ctx context.Context, userID uuid.UUID) error {
	if err := s.credentials.Delete(ctx, userID); err != nil {
		return fmt.Errorf("delete credentials: %w", err)
	}

	return nil
}

func (s *CredentialService) Login(ctx context.Context, userID uuid.UUID) (domain.Login, error) {
	credentials, err := s.Find(ctx, userID)
	if err != nil {
		return domain.Login{}, err
	}

	password, err := s.sealer.DecryptBound(credentials.PasswordCiphertext, sealContext(userID, columnPassword))
	if err != nil {
		return domain.Login{}, fmt.Errorf("open password: %w", err)
	}

	encoded, err := s.sealer.DecryptBound(credentials.TOTPSecretCiphertext, sealContext(userID, columnTOTPSecret))
	if err != nil {
		return domain.Login{}, fmt.Errorf("open authenticator key: %w", err)
	}

	key, err := totp.DecodeSecret(encoded)
	if err != nil {
		return domain.Login{}, fmt.Errorf("decode authenticator key: %w", err)
	}

	return domain.Login{
		Email:    credentials.Email,
		Password: secret.New(password),
		TOTP:     totp.Generate(key, credentials.TOTP(), s.now()),
	}, nil
}

func parseEmail(raw string) (string, error) {
	email := strings.TrimSpace(raw)

	address, err := mail.ParseAddress(email)
	if err != nil || address.Name != "" || address.Address != email {
		return "", ErrInvalidEmail
	}

	return email, nil
}

func sealContext(userID uuid.UUID, column string) string {
	return fmt.Sprintf("credentials/%s/%s", userID, column)
}
