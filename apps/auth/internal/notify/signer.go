package notify

import (
	"crypto/ed25519"
	"crypto/hkdf"
	"crypto/sha256"
	"fmt"
)

const signingInfo = "forthepeople auth signing key v1"

func SigningKey(secretKey []byte) (ed25519.PrivateKey, error) {
	seed, err := hkdf.Key(sha256.New, secretKey, nil, signingInfo, ed25519.SeedSize)
	if err != nil {
		return nil, fmt.Errorf("derive signing key: %w", err)
	}

	return ed25519.NewKeyFromSeed(seed), nil
}
