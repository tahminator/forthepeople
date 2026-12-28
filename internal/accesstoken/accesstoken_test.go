package accesstoken

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"strings"
	"testing"
	"time"
	"uuid"
)

func keyPair(t *testing.T) (ed25519.PublicKey, ed25519.PrivateKey) {
	t.Helper()

	public, private, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatalf("key: %v", err)
	}

	return public, private
}

func TestParse(t *testing.T) {
	public, private := keyPair(t)
	_, other := keyPair(t)
	now := time.Unix(1_800_000_000, 0)
	valid := Claims{
		Issuer:    "https://auth.example.com",
		Subject:   uuid.New(),
		Audience:  "https://cal.example.com/mcp",
		Email:     "ada@example.com",
		ClientID:  "client-1",
		GrantID:   uuid.New(),
		Scope:     "cal:read",
		ID:        "jti-1",
		IssuedAt:  now.Unix(),
		ExpiresAt: now.Add(10 * time.Minute).Unix(),
	}
	expected := Expected{Issuer: valid.Issuer, Audience: valid.Audience, Now: now}
	keys := func(_ context.Context, keyID string) (ed25519.PublicKey, error) {
		if keyID != "kid-1" {
			return nil, ErrInvalid
		}

		return public, nil
	}

	sign := func(key ed25519.PrivateKey, change func(*Claims)) string {
		claims := valid
		change(&claims)

		raw, err := Sign(key, "kid-1", claims)
		if err != nil {
			t.Fatalf("Sign: %v", err)
		}

		return raw
	}

	same := func(*Claims) {}
	good := sign(private, same)
	parts := strings.Split(good, ".")

	tests := []struct {
		name     string
		raw      string
		expected Expected
		wantErr  bool
	}{
		{name: "signed by auth for this resource", raw: good, expected: expected},
		{name: "signed by another key", raw: sign(other, same), expected: expected, wantErr: true},
		{name: "for another app", raw: good, expected: Expected{Issuer: valid.Issuer, Audience: "https://fin.example.com/mcp", Now: now}, wantErr: true},
		{name: "from another issuer", raw: good, expected: Expected{Issuer: "https://evil.example.com", Audience: valid.Audience, Now: now}, wantErr: true},
		{name: "expired", raw: good, expected: Expected{Issuer: valid.Issuer, Audience: valid.Audience, Now: now.Add(11 * time.Minute)}, wantErr: true},
		{name: "issued in the future", raw: sign(private, func(c *Claims) { c.IssuedAt = now.Add(time.Hour).Unix() }), expected: expected, wantErr: true},
		{name: "claims changed after signing", raw: parts[0] + "." + base64.RawURLEncoding.EncodeToString([]byte(`{"aud":"https://cal.example.com/mcp","email":"eve@example.com"}`)) + "." + parts[2], expected: expected, wantErr: true},
		{name: "alg none", raw: base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"none","typ":"at+jwt","kid":"kid-1"}`)) + "." + parts[1] + ".", expected: expected, wantErr: true},
		{name: "an opaque token from before the switch", raw: "cal_at_abcdef", expected: expected, wantErr: true},
		{name: "no email", raw: sign(private, func(c *Claims) { c.Email = "" }), expected: expected, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			claims, err := Parse(t.Context(), tt.raw, keys, tt.expected)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Parse error = %v, want error %t", err, tt.wantErr)
			}

			if tt.wantErr {
				if !errors.Is(err, ErrInvalid) {
					t.Errorf("error = %v, want %v", err, ErrInvalid)
				}

				return
			}

			if claims != valid {
				t.Errorf("claims = %+v, want %+v", claims, valid)
			}
		})
	}
}
