package push

import "context"

type Disabled struct{}

func (Disabled) Send(context.Context, Target, []byte) error {
	return nil
}
