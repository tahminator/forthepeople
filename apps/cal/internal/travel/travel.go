package travel

import (
	"context"
	"errors"
	"time"

	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
)

var ErrNoRoute = errors.New("no route found")

type Request struct {
	Origin      string
	Destination string
	Mode        domain.TravelMode
	ArriveBy    time.Time
}

type Router interface {
	Duration(ctx context.Context, request Request) (time.Duration, error)
}

type Places interface {
	Suggest(ctx context.Context, input string) ([]domain.PlaceSuggestion, error)
}
