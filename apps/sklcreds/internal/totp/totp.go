package totp

import (
	"crypto/hmac"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/binary"
	"fmt"
	"hash"
	"time"

	"github.com/tahminator/forthepeople/apps/sklcreds/internal/domain"
)

var powers = map[int]uint32{6: 1_000_000, 8: 100_000_000}

func Generate(secret []byte, settings domain.TOTPSettings, at time.Time) domain.TOTPCode {
	period := settings.Period.Milliseconds()
	elapsed := at.UnixMilli()

	counter := uint64(0)

	if elapsed >= 0 && period > 0 {
		counter = uint64(elapsed) / uint64(period)
	}

	var message [8]byte

	binary.BigEndian.PutUint64(message[:], counter)

	mac := hmac.New(hashFor(settings.Algorithm), secret)
	mac.Write(message[:])
	sum := mac.Sum(nil)

	offset := sum[len(sum)-1] & 0x0f
	truncated := binary.BigEndian.Uint32(sum[offset:offset+4]) & 0x7fffffff

	return domain.TOTPCode{
		Code:      fmt.Sprintf("%0*d", settings.Digits, truncated%powers[settings.Digits]),
		Remaining: time.Duration(period-elapsed%period) * time.Millisecond,
	}
}

func hashFor(algorithm domain.TOTPAlgorithm) func() hash.Hash {
	switch algorithm {
	case domain.TOTPAlgorithmSHA256:
		return sha256.New
	case domain.TOTPAlgorithmSHA512:
		return sha512.New
	case domain.TOTPAlgorithmSHA1:
		return sha1.New
	}

	return sha1.New
}
