package schedule

import (
	"context"
	"sync"
	"time"

	"github.com/robfig/cron/v3"
)

func Run(ctx context.Context, schedule cron.Schedule, now func() time.Time, tick func(ctx context.Context)) {
	if schedule == nil {
		return
	}

	for {
		timer := time.NewTimer(max(schedule.Next(now()).Sub(now()), 0))

		select {
		case <-ctx.Done():
			timer.Stop()

			return
		case <-timer.C:
			tick(ctx)
		}
	}
}

func Start(ctx context.Context, loops ...func(ctx context.Context)) <-chan struct{} {
	done := make(chan struct{})

	var wg sync.WaitGroup

	for _, loop := range loops {
		wg.Go(func() { loop(ctx) })
	}

	go func() {
		wg.Wait()
		close(done)
	}()

	return done
}
