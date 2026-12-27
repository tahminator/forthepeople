package domain

import "time"

type TOTPAlgorithm string

const (
	TOTPAlgorithmSHA1   TOTPAlgorithm = "SHA1"
	TOTPAlgorithmSHA256 TOTPAlgorithm = "SHA256"
	TOTPAlgorithmSHA512 TOTPAlgorithm = "SHA512"
)

func (a TOTPAlgorithm) Valid() bool {
	return a == TOTPAlgorithmSHA1 || a == TOTPAlgorithmSHA256 || a == TOTPAlgorithmSHA512
}

type TOTPSettings struct {
	Algorithm TOTPAlgorithm
	Digits    int
	Period    time.Duration
}

var DefaultTOTPSettings = TOTPSettings{
	Algorithm: TOTPAlgorithmSHA1,
	Digits:    6,
	Period:    30 * time.Second,
}

type TOTPCode struct {
	Code      string
	Remaining time.Duration
}
