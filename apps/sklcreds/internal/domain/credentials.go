package domain

import (
	"fmt"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/secret"
)

var ErrNoCredentials = fmt.Errorf("%w: no school login is saved in sklcreds yet", errs.ErrNotFound)

type Credentials struct {
	UserID               uuid.UUID     `db:"user_id"`
	Email                string        `db:"email"`
	PasswordCiphertext   string        `db:"password_ciphertext"`
	TOTPSecretCiphertext string        `db:"totp_secret_ciphertext"`
	TOTPAlgorithm        TOTPAlgorithm `db:"totp_algorithm"`
	TOTPDigits           int           `db:"totp_digits"`
	TOTPPeriodSeconds    int           `db:"totp_period_seconds"`
	CreatedAt            time.Time     `db:"created_at"`
	UpdatedAt            time.Time     `db:"updated_at"`
}

func (c Credentials) TOTP() TOTPSettings {
	return TOTPSettings{
		Algorithm: c.TOTPAlgorithm,
		Digits:    c.TOTPDigits,
		Period:    time.Duration(c.TOTPPeriodSeconds) * time.Second,
	}
}

type Login struct {
	Email    string
	Password secret.String
	TOTP     TOTPCode
}
