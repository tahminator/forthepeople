package accesstoken

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"uuid"
)

const (
	Algorithm = "EdDSA"
	Type      = "at+jwt"
	clockSkew = 30 * time.Second
)

var ErrInvalid = errors.New("invalid access token")

type Claims struct {
	Issuer    string    `json:"iss"`
	Subject   uuid.UUID `json:"sub"`
	Audience  string    `json:"aud"`
	Email     string    `json:"email"`
	Name      *string   `json:"name,omitempty"`
	ClientID  string    `json:"client_id"`
	GrantID   uuid.UUID `json:"grant_id"`
	Scope     string    `json:"scope"`
	ID        string    `json:"jti"`
	IssuedAt  int64     `json:"iat"`
	ExpiresAt int64     `json:"exp"`
}

func (c Claims) Expiry() time.Time {
	return time.Unix(c.ExpiresAt, 0)
}

type header struct {
	Algorithm string `json:"alg"`
	Type      string `json:"typ"`
	KeyID     string `json:"kid"`
}

func Sign(key ed25519.PrivateKey, keyID string, claims Claims) (string, error) {
	head, err := json.Marshal(header{Algorithm: Algorithm, Type: Type, KeyID: keyID})
	if err != nil {
		return "", fmt.Errorf("encode header: %w", err)
	}

	body, err := json.Marshal(claims)
	if err != nil {
		return "", fmt.Errorf("encode claims: %w", err)
	}

	input := encode(head) + "." + encode(body)

	return input + "." + encode(ed25519.Sign(key, []byte(input))), nil
}

type KeyFunc func(ctx context.Context, keyID string) (ed25519.PublicKey, error)

type Expected struct {
	Issuer   string
	Audience string
	Now      time.Time
}

func Parse(ctx context.Context, raw string, keys KeyFunc, expected Expected) (Claims, error) {
	parts := strings.Split(raw, ".")
	if len(parts) != 3 {
		return Claims{}, ErrInvalid
	}

	var head header
	if err := decodeJSON(parts[0], &head); err != nil || head.Algorithm != Algorithm || head.Type != Type {
		return Claims{}, ErrInvalid
	}

	signature, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil || len(signature) != ed25519.SignatureSize {
		return Claims{}, ErrInvalid
	}

	key, err := keys(ctx, head.KeyID)
	if err != nil {
		return Claims{}, err
	}

	if !ed25519.Verify(key, []byte(parts[0]+"."+parts[1]), signature) {
		return Claims{}, ErrInvalid
	}

	var claims Claims
	if err := decodeJSON(parts[1], &claims); err != nil {
		return Claims{}, ErrInvalid
	}

	switch {
	case claims.Issuer != expected.Issuer, claims.Audience != expected.Audience:
		return Claims{}, ErrInvalid
	case !expected.Now.Before(claims.Expiry().Add(clockSkew)):
		return Claims{}, ErrInvalid
	case time.Unix(claims.IssuedAt, 0).After(expected.Now.Add(clockSkew)):
		return Claims{}, ErrInvalid
	case claims.Email == "" || claims.Subject == (uuid.UUID{}) || claims.GrantID == (uuid.UUID{}):
		return Claims{}, ErrInvalid
	}

	return claims, nil
}

func encode(raw []byte) string {
	return base64.RawURLEncoding.EncodeToString(raw)
}

func decodeJSON(part string, target any) error {
	raw, err := base64.RawURLEncoding.DecodeString(part)
	if err != nil {
		return err
	}

	return json.Unmarshal(raw, target)
}
