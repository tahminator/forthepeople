package domain

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"

	"github.com/tahminator/forthepeople/internal/secret"
)

const SecretKeyLength = 32

type AppKey struct {
	App                 string `db:"app"`
	SecretKeyCiphertext string `db:"secret_key_ciphertext"`
}

type GoogleClient struct {
	ClientID     string
	ClientSecret secret.String
}

type AppSecrets struct {
	App       string
	SecretKey secret.String
	Google    *GoogleClient
}

func AppKeyContext(app string) string {
	return "app_keys/" + app + "/secret_key"
}

func SigningKeyID(public ed25519.PublicKey) string {
	sum := sha256.Sum256(public)

	return base64.RawURLEncoding.EncodeToString(sum[:8])
}
