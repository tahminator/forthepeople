package push

import (
	"context"

	"github.com/tahminator/eml/internal/domain"
)

type Disabled struct{}

func (Disabled) Send(context.Context, domain.PushSubscription, []byte) error {
	return nil
}
