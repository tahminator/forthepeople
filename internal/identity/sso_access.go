package identity

import (
	"context"
	"crypto/ed25519"
	"errors"

	"github.com/tahminator/forthepeople/internal/accesstoken"
)

func (s *SSO) VerifyAccessToken(ctx context.Context, raw, audience string) (accesstoken.Claims, error) {
	keys := func(ctx context.Context, keyID string) (ed25519.PublicKey, error) {
		key, err := s.publicKey(ctx, keyID)
		if errors.Is(err, errUnknownKey) {
			return nil, accesstoken.ErrInvalid
		}

		return key, err
	}

	return accesstoken.Parse(ctx, raw, keys, accesstoken.Expected{Issuer: s.cfg.URL, Audience: audience, Now: s.now()})
}
