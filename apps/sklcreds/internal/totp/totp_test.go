package totp_test

import (
	"testing"
	"time"

	"github.com/tahminator/forthepeople/apps/sklcreds/internal/domain"
	"github.com/tahminator/forthepeople/apps/sklcreds/internal/totp"
)

var rfcSecrets = map[domain.TOTPAlgorithm][]byte{
	domain.TOTPAlgorithmSHA1:   []byte("12345678901234567890"),
	domain.TOTPAlgorithmSHA256: []byte("12345678901234567890123456789012"),
	domain.TOTPAlgorithmSHA512: []byte("1234567890123456789012345678901234567890123456789012345678901234"),
}

func TestGenerateMatchesRFC6238Vectors(t *testing.T) {
	tests := []struct {
		seconds   int64
		algorithm domain.TOTPAlgorithm
		code      string
	}{
		{seconds: 59, algorithm: domain.TOTPAlgorithmSHA1, code: "94287082"},
		{seconds: 59, algorithm: domain.TOTPAlgorithmSHA256, code: "46119246"},
		{seconds: 59, algorithm: domain.TOTPAlgorithmSHA512, code: "90693936"},
		{seconds: 1111111109, algorithm: domain.TOTPAlgorithmSHA1, code: "07081804"},
		{seconds: 1111111109, algorithm: domain.TOTPAlgorithmSHA256, code: "68084774"},
		{seconds: 1111111109, algorithm: domain.TOTPAlgorithmSHA512, code: "25091201"},
		{seconds: 1111111111, algorithm: domain.TOTPAlgorithmSHA1, code: "14050471"},
		{seconds: 1111111111, algorithm: domain.TOTPAlgorithmSHA256, code: "67062674"},
		{seconds: 1111111111, algorithm: domain.TOTPAlgorithmSHA512, code: "99943326"},
		{seconds: 1234567890, algorithm: domain.TOTPAlgorithmSHA1, code: "89005924"},
		{seconds: 1234567890, algorithm: domain.TOTPAlgorithmSHA256, code: "91819424"},
		{seconds: 1234567890, algorithm: domain.TOTPAlgorithmSHA512, code: "93441116"},
		{seconds: 2000000000, algorithm: domain.TOTPAlgorithmSHA1, code: "69279037"},
		{seconds: 2000000000, algorithm: domain.TOTPAlgorithmSHA256, code: "90698825"},
		{seconds: 2000000000, algorithm: domain.TOTPAlgorithmSHA512, code: "38618901"},
		{seconds: 20000000000, algorithm: domain.TOTPAlgorithmSHA1, code: "65353130"},
		{seconds: 20000000000, algorithm: domain.TOTPAlgorithmSHA256, code: "77737706"},
		{seconds: 20000000000, algorithm: domain.TOTPAlgorithmSHA512, code: "47863826"},
	}

	for _, tt := range tests {
		at := time.Unix(tt.seconds, 0)

		for _, digits := range []int{8, 6} {
			want := tt.code[len(tt.code)-digits:]
			settings := domain.TOTPSettings{Algorithm: tt.algorithm, Digits: digits, Period: 30 * time.Second}

			t.Run(string(tt.algorithm)+" "+want, func(t *testing.T) {
				got := totp.Generate(rfcSecrets[tt.algorithm], settings, at)

				if got.Code != want {
					t.Errorf("code at %d = %q, want %q", tt.seconds, got.Code, want)
				}
			})
		}
	}
}

func TestGenerateRemainingAtPeriodBoundaries(t *testing.T) {
	tests := []struct {
		name      string
		period    time.Duration
		at        time.Time
		remaining time.Duration
	}{
		{name: "start of a period has the whole period", period: 30 * time.Second, at: time.Unix(60, 0), remaining: 30 * time.Second},
		{name: "one millisecond in", period: 30 * time.Second, at: time.UnixMilli(60_001), remaining: 29_999 * time.Millisecond},
		{name: "one second before the end", period: 30 * time.Second, at: time.Unix(59, 0), remaining: time.Second},
		{name: "last millisecond", period: 30 * time.Second, at: time.UnixMilli(89_999), remaining: time.Millisecond},
		{name: "middle of a sixty second period", period: time.Minute, at: time.Unix(1_234_567_890, 0), remaining: 30 * time.Second},
		{name: "sixty second boundary", period: time.Minute, at: time.Unix(1_234_567_920, 0), remaining: time.Minute},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			settings := domain.TOTPSettings{Algorithm: domain.TOTPAlgorithmSHA1, Digits: 6, Period: tt.period}

			got := totp.Generate(rfcSecrets[domain.TOTPAlgorithmSHA1], settings, tt.at)

			if got.Remaining != tt.remaining {
				t.Errorf("remaining = %s, want %s", got.Remaining, tt.remaining)
			}
		})
	}
}

func TestGenerateChangesCodeOnlyAtBoundary(t *testing.T) {
	settings := domain.TOTPSettings{Algorithm: domain.TOTPAlgorithmSHA1, Digits: 8, Period: 30 * time.Second}
	secret := rfcSecrets[domain.TOTPAlgorithmSHA1]

	first := totp.Generate(secret, settings, time.UnixMilli(59_999))
	same := totp.Generate(secret, settings, time.Unix(30, 0))
	next := totp.Generate(secret, settings, time.Unix(60, 0))

	if first.Code != "94287082" || same.Code != first.Code {
		t.Errorf("codes in one period = %q and %q, want 94287082 for both", first.Code, same.Code)
	}

	if next.Code == first.Code {
		t.Errorf("code did not change at the boundary: %q", next.Code)
	}
}
