package handler

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"net/http"

	"github.com/tahminator/forthepeople/apps/auth/internal/domain"
)

type jsonWebKey struct {
	KeyType string `json:"kty"`
	Curve   string `json:"crv"`
	KeyID   string `json:"kid"`
	Use     string `json:"use"`
	Alg     string `json:"alg"`
	X       string `json:"x"`
}

type keySet struct {
	Keys []jsonWebKey `json:"keys"`
}

func Keys(public ed25519.PublicKey) http.HandlerFunc {
	body, _ := json.Marshal(keySet{Keys: []jsonWebKey{{
		KeyType: "OKP",
		Curve:   "Ed25519",
		KeyID:   domain.SigningKeyID(public),
		Use:     "sig",
		Alg:     "EdDSA",
		X:       base64.RawURLEncoding.EncodeToString(public),
	}}})

	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "public, max-age=3600")
		_, _ = w.Write(body)
	}
}
