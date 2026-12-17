package schedule

import (
	"context"
	"testing"
	"time"

	"github.com/robfig/cron/v3"
)

type everyTick struct{}

func (everyTick) Next(t time.Time) time.Time {
	return t.Add(-time.Hour)
}

func TestRunTicksImmediatelyWhenTheNextRunIsInThePast(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	ticks := 0

	Run(ctx, everyTick{}, time.Now, func(context.Context) {
		ticks++

		if ticks >= 3 {
			cancel()
		}
	})

	if ticks < 3 {
		t.Fatalf("ticks = %d, want at least 3", ticks)
	}
}

func TestRunWithoutScheduleReturns(t *testing.T) {
	Run(t.Context(), nil, time.Now, func(context.Context) {
		t.Fatal("ticked without a schedule")
	})
}

func TestRunStopsWhenCancelledBeforeTheNextRun(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	schedule, err := cron.ParseStandard("0 0 1 1 *")
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	Run(ctx, schedule, time.Now, func(context.Context) {
		t.Fatal("ticked after cancel")
	})
}

func TestStartClosesDoneAfterEveryLoopReturns(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	stopped := make(chan struct{}, 2)

	loop := func(ctx context.Context) {
		<-ctx.Done()
		stopped <- struct{}{}
	}

	done := Start(ctx, loop, loop)

	cancel()
	<-done

	if len(stopped) != 2 {
		t.Fatalf("stopped = %d, want 2", len(stopped))
	}
}
