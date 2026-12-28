package identity

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"
	"uuid"
)

const (
	JWKSPath         = "/.well-known/jwks.json"
	EventKeyIDHeader = "SSO-Key-Id"
	EventSigHeader   = "SSO-Signature"
	EventMaxAge      = 5 * time.Minute
	keysRefetchAfter = time.Minute
	keysRetryAfter   = 5 * time.Second
)

var (
	ErrBadEvent   = errors.New("the event is not signed by the sign-in service")
	errUnknownKey = errors.New("the sign-in service doesn't publish this key")
)

type Event struct {
	ID        uuid.UUID  `json:"id"`
	Issuer    string     `json:"iss"`
	App       string     `json:"app"`
	Kind      string     `json:"kind"`
	SessionID *uuid.UUID `json:"sessionId"`
	Email     *string    `json:"email"`
	IsAdmin   *bool      `json:"isAdmin"`
	IssuedAt  int64      `json:"issuedAt"`
}

func (s *SSO) OpenEvent(ctx context.Context, keyID, signature string, body []byte) (Event, error) {
	sig, err := base64.RawURLEncoding.DecodeString(signature)
	if err != nil || len(sig) != ed25519.SignatureSize {
		return Event{}, ErrBadEvent
	}

	public, err := s.publicKey(ctx, keyID)
	if errors.Is(err, errUnknownKey) {
		return Event{}, ErrBadEvent
	}

	if err != nil {
		return Event{}, err
	}

	if !ed25519.Verify(public, body, sig) {
		return Event{}, ErrBadEvent
	}

	var event Event
	if err := json.Unmarshal(body, &event); err != nil {
		return Event{}, fmt.Errorf("%w: %w", ErrBadEvent, err)
	}

	if event.App != s.cfg.ClientID || event.Issuer != s.cfg.URL {
		return Event{}, fmt.Errorf("%w: the event is for %q from %q", ErrBadEvent, event.App, event.Issuer)
	}

	age := s.now().Sub(time.Unix(event.IssuedAt, 0))
	if age > EventMaxAge || age < -EventMaxAge {
		return Event{}, fmt.Errorf("%w: issued %s ago", ErrBadEvent, age.Round(time.Second))
	}

	return event, nil
}

func (s *SSO) publicKey(ctx context.Context, keyID string) (ed25519.PublicKey, error) {
	s.keysMu.Lock()
	defer s.keysMu.Unlock()

	if key, ok := s.keys[keyID]; ok {
		return key, nil
	}

	if !s.keysFetched.IsZero() && s.now().Sub(s.keysFetched) < keysRefetchAfter {
		return nil, errUnknownKey
	}

	if !s.keysFailed.IsZero() && s.now().Sub(s.keysFailed) < keysRetryAfter {
		return nil, errors.New("the sign-in service's keys couldn't be fetched a moment ago")
	}

	keys, err := s.fetchKeys(ctx)
	if err != nil {
		s.keysFailed = s.now()

		return nil, err
	}

	s.keys, s.keysFetched, s.keysFailed = keys, s.now(), time.Time{}

	key, ok := s.keys[keyID]
	if !ok {
		return nil, errUnknownKey
	}

	return key, nil
}

type jwks struct {
	Keys []struct {
		KeyType string `json:"kty"`
		Curve   string `json:"crv"`
		KeyID   string `json:"kid"`
		X       string `json:"x"`
	} `json:"keys"`
}

func (s *SSO) fetchKeys(ctx context.Context) (map[string][]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.cfg.URL+JWKSPath, nil)
	if err != nil {
		return nil, fmt.Errorf("build key request: %w", err)
	}

	body, err := s.do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch the sign-in service's keys: %w", err)
	}

	var set jwks
	if err := json.Unmarshal(body, &set); err != nil {
		return nil, fmt.Errorf("parse the sign-in service's keys: %w", err)
	}

	keys := map[string][]byte{}
	for _, key := range set.Keys {
		raw, err := base64.RawURLEncoding.DecodeString(key.X)
		if key.KeyType != "OKP" || key.Curve != "Ed25519" || err != nil || len(raw) != ed25519.PublicKeySize {
			continue
		}

		keys[key.KeyID] = raw
	}

	return keys, nil
}
