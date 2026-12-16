package cal

import (
	"errors"
	"time"

	"github.com/tahminator/forthepeople/apps/eml/internal/secret"
)

const (
	Scope      = "cal:embed"
	ClientName = "eml"
)

var (
	ErrInvalidGrant = errors.New("cal rejected the grant")
	ErrUnauthorized = errors.New("cal rejected the access token")
	ErrNotFound     = errors.New("cal found no such event")
	ErrRejected     = errors.New("cal rejected the request")
	ErrUnavailable  = errors.New("cal is unavailable")
)

type Tokens struct {
	AccessToken  secret.String
	RefreshToken secret.String
	ExpiresIn    time.Duration
	Scope        string
}

type EmbedRequest struct {
	ICalUID      string
	AccountEmail string
	Start        time.Time
	Origin       string
}
