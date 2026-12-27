package totp

import (
	"encoding/base32"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/tahminator/forthepeople/apps/sklcreds/internal/domain"
	"github.com/tahminator/forthepeople/internal/errs"
)

const (
	minSecretBytes = 10
	maxPeriod      = 300
	uriScheme      = "otpauth"
)

var encoding = base32.StdEncoding.WithPadding(base32.NoPadding)

var (
	ErrMissing     = fmt.Errorf("%w: enter the authenticator key or the otpauth:// link from its QR code", errs.ErrInvalid)
	ErrNotBase32   = fmt.Errorf("%w: the authenticator key isn't valid; it only uses the letters A to Z and the digits 2 to 7", errs.ErrInvalid)
	ErrTooShort    = fmt.Errorf("%w: the authenticator key is too short; copy all of it", errs.ErrInvalid)
	ErrInvalidURI  = fmt.Errorf("%w: the otpauth:// link isn't valid; copy it again from the QR code", errs.ErrInvalid)
	ErrCounter     = fmt.Errorf("%w: counter-based (HOTP) authenticators aren't supported; use a time-based (TOTP) one", errs.ErrInvalid)
	ErrNoSecret    = fmt.Errorf("%w: the otpauth:// link has no secret", errs.ErrInvalid)
	ErrAlgorithm   = fmt.Errorf("%w: the otpauth:// link's algorithm must be SHA1, SHA256 or SHA512", errs.ErrInvalid)
	ErrDigits      = fmt.Errorf("%w: the otpauth:// link's digits must be 6 or 8", errs.ErrInvalid)
	ErrPeriod      = fmt.Errorf("%w: the otpauth:// link's period must be a whole number of seconds from 1 to %d", errs.ErrInvalid, maxPeriod)
	ErrUnsupported = fmt.Errorf("%w: the link must start with otpauth://totp/", errs.ErrInvalid)
)

type Key struct {
	Secret   []byte
	Settings domain.TOTPSettings
}

func (k Key) EncodedSecret() string {
	return encoding.EncodeToString(k.Secret)
}

func Parse(input string) (Key, error) {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return Key{}, ErrMissing
	}

	scheme, _, found := strings.Cut(trimmed, ":")
	if found && strings.EqualFold(scheme, uriScheme) {
		return parseURI(trimmed)
	}

	secret, err := DecodeSecret(trimmed)
	if err != nil {
		return Key{}, err
	}

	return Key{Secret: secret, Settings: domain.DefaultTOTPSettings}, nil
}

func DecodeSecret(raw string) ([]byte, error) {
	cleaned := strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) || r == '-' {
			return -1
		}

		return unicode.ToUpper(r)
	}, raw)

	unpadded := strings.TrimRight(cleaned, "=")
	padding := strings.Repeat("=", (8-len(unpadded)%8)%8)

	secret, err := base32.StdEncoding.DecodeString(unpadded + padding)
	if err != nil {
		return nil, ErrNotBase32
	}

	if len(secret) < minSecretBytes {
		return nil, ErrTooShort
	}

	return secret, nil
}

func parseURI(raw string) (Key, error) {
	parsed, err := url.Parse(raw)
	if err != nil {
		return Key{}, ErrInvalidURI
	}

	switch strings.ToLower(parsed.Host) {
	case "totp":
	case "hotp":
		return Key{}, ErrCounter
	default:
		return Key{}, ErrUnsupported
	}

	query := parsed.Query()

	encoded := query.Get("secret")
	if strings.TrimSpace(encoded) == "" {
		return Key{}, ErrNoSecret
	}

	secret, err := DecodeSecret(encoded)
	if err != nil {
		return Key{}, err
	}

	settings, err := parseSettings(query)
	if err != nil {
		return Key{}, err
	}

	return Key{Secret: secret, Settings: settings}, nil
}

func parseSettings(query url.Values) (domain.TOTPSettings, error) {
	settings := domain.DefaultTOTPSettings

	if raw := query.Get("algorithm"); raw != "" {
		settings.Algorithm = domain.TOTPAlgorithm(strings.ToUpper(raw))

		if !settings.Algorithm.Valid() {
			return domain.TOTPSettings{}, ErrAlgorithm
		}
	}

	if raw := query.Get("digits"); raw != "" {
		digits, err := strconv.Atoi(raw)
		if err != nil || (digits != 6 && digits != 8) {
			return domain.TOTPSettings{}, ErrDigits
		}

		settings.Digits = digits
	}

	if raw := query.Get("period"); raw != "" {
		seconds, err := strconv.Atoi(raw)
		if err != nil || seconds < 1 || seconds > maxPeriod {
			return domain.TOTPSettings{}, ErrPeriod
		}

		settings.Period = time.Duration(seconds) * time.Second
	}

	return settings, nil
}
