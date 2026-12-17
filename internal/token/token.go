package token

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
)

const randomBytes = 32

func Random() string {
	buf := make([]byte, randomBytes)

	_, _ = rand.Read(buf)

	return base64.RawURLEncoding.EncodeToString(buf)
}

func Hash(token string) []byte {
	sum := sha256.Sum256([]byte(token))

	return sum[:]
}
