package totp_test

import (
	"bytes"
	"errors"
	"testing"
	"time"

	"github.com/tahminator/forthepeople/apps/sklcreds/internal/domain"
	"github.com/tahminator/forthepeople/apps/sklcreds/internal/totp"
	"github.com/tahminator/forthepeople/internal/errs"
)

const rfcBase32 = "GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ"

func TestParseAcceptsBase32Spellings(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "upper case", input: rfcBase32},
		{name: "lower case", input: "gezdgnbvgy3tqojqgezdgnbvgy3tqojq"},
		{name: "groups of four", input: "GEZD GNBV GY3T QOJQ GEZD GNBV GY3T QOJQ"},
		{name: "dashes", input: "gezd-gnbv-gy3t-qojq-gezd-gnbv-gy3t-qojq"},
		{name: "surrounding whitespace and tabs", input: "\t GEZDGNBVGY3TQOJQ\tGEZDGNBVGY3TQOJQ \n"},
		{name: "padding", input: "GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ===="},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			key, err := totp.Parse(tt.input)
			if err != nil {
				t.Fatalf("Parse(%q) error = %v", tt.input, err)
			}

			if !bytes.Equal(key.Secret, []byte("12345678901234567890")) {
				t.Errorf("secret = %q", key.Secret)
			}

			if key.Settings != domain.DefaultTOTPSettings {
				t.Errorf("settings = %+v, want defaults", key.Settings)
			}

			if key.EncodedSecret() != rfcBase32 {
				t.Errorf("encoded = %q, want %q", key.EncodedSecret(), rfcBase32)
			}
		})
	}
}

func TestParseAcceptsOTPAuthURIs(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		settings domain.TOTPSettings
	}{
		{
			name:     "defaults",
			input:    "otpauth://totp/School:ada@school.edu?secret=" + rfcBase32 + "&issuer=School",
			settings: domain.DefaultTOTPSettings,
		},
		{
			name:     "every parameter",
			input:    "otpauth://totp/School:ada@school.edu?secret=" + rfcBase32 + "&algorithm=SHA256&digits=8&period=60",
			settings: domain.TOTPSettings{Algorithm: domain.TOTPAlgorithmSHA256, Digits: 8, Period: time.Minute},
		},
		{
			name:     "case-insensitive scheme, type and values",
			input:    "OTPAUTH://TOTP/School%20Portal:ada?secret=gezdgnbvgy3tqojqgezdgnbvgy3tqojq&algorithm=sha512",
			settings: domain.TOTPSettings{Algorithm: domain.TOTPAlgorithmSHA512, Digits: 6, Period: 30 * time.Second},
		},
		{
			name:     "no label and padded secret",
			input:    "otpauth://totp?secret=" + rfcBase32 + "%3D%3D%3D%3D&digits=6&period=30",
			settings: domain.DefaultTOTPSettings,
		},
		{
			name:     "surrounding whitespace",
			input:    "  otpauth://totp/ada?secret=" + rfcBase32 + "&counter=4\n",
			settings: domain.DefaultTOTPSettings,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			key, err := totp.Parse(tt.input)
			if err != nil {
				t.Fatalf("Parse(%q) error = %v", tt.input, err)
			}

			if key.EncodedSecret() != rfcBase32 {
				t.Errorf("encoded = %q, want %q", key.EncodedSecret(), rfcBase32)
			}

			if key.Settings != tt.settings {
				t.Errorf("settings = %+v, want %+v", key.Settings, tt.settings)
			}
		})
	}
}

func TestParseRejects(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  error
	}{
		{name: "empty", input: "   ", want: totp.ErrMissing},
		{name: "not base32", input: "GEZDGNBVGY3TQOJ1GEZDGNBVGY3TQOJQ", want: totp.ErrNotBase32},
		{name: "impossible length", input: "GEZDGNBVGY3TQOJQG", want: totp.ErrNotBase32},
		{name: "too short", input: "GEZDGNBVGY3TQOJ", want: totp.ErrTooShort},
		{name: "hotp", input: "otpauth://hotp/ada?secret=" + rfcBase32 + "&counter=1", want: totp.ErrCounter},
		{name: "other type", input: "otpauth://steam/ada?secret=" + rfcBase32, want: totp.ErrUnsupported},
		{name: "unparsable link", input: "otpauth://totp/%zz?secret=" + rfcBase32, want: totp.ErrInvalidURI},
		{name: "missing secret", input: "otpauth://totp/ada?issuer=School", want: totp.ErrNoSecret},
		{name: "bad secret in link", input: "otpauth://totp/ada?secret=hello!", want: totp.ErrNotBase32},
		{name: "md5", input: "otpauth://totp/ada?secret=" + rfcBase32 + "&algorithm=MD5", want: totp.ErrAlgorithm},
		{name: "seven digits", input: "otpauth://totp/ada?secret=" + rfcBase32 + "&digits=7", want: totp.ErrDigits},
		{name: "word digits", input: "otpauth://totp/ada?secret=" + rfcBase32 + "&digits=six", want: totp.ErrDigits},
		{name: "zero period", input: "otpauth://totp/ada?secret=" + rfcBase32 + "&period=0", want: totp.ErrPeriod},
		{name: "long period", input: "otpauth://totp/ada?secret=" + rfcBase32 + "&period=301", want: totp.ErrPeriod},
		{name: "fractional period", input: "otpauth://totp/ada?secret=" + rfcBase32 + "&period=30.5", want: totp.ErrPeriod},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := totp.Parse(tt.input)

			if !errors.Is(err, tt.want) {
				t.Fatalf("Parse(%q) error = %v, want %v", tt.input, err, tt.want)
			}

			if !errors.Is(err, errs.ErrInvalid) {
				t.Errorf("error %v does not wrap errs.ErrInvalid", err)
			}
		})
	}
}
