package envconfig

import (
	"testing"
	"time"
)

func TestScheduleOffIsNil(t *testing.T) {
	t.Setenv("TEST_CRON", "off")

	env := &Reader{}

	if schedule := env.Schedule("TEST_CRON", "*/5 * * * *"); schedule != nil {
		t.Fatalf("schedule = %v, want nil", schedule)
	}

	if err := env.Err(); err != nil {
		t.Fatalf("Err = %v", err)
	}
}

func TestScheduleParsesTheFallback(t *testing.T) {
	env := &Reader{}

	schedule := env.Schedule("TEST_CRON_UNSET", "*/5 * * * *")
	if schedule == nil {
		t.Fatal("schedule = nil, want the fallback")
	}

	from := time.Date(2026, time.March, 14, 9, 31, 0, 0, time.UTC)
	if next := schedule.Next(from); !next.Equal(from.Add(4 * time.Minute)) {
		t.Errorf("Next = %v, want %v", next, from.Add(4*time.Minute))
	}
}

func TestScheduleRejectsABadExpression(t *testing.T) {
	t.Setenv("TEST_CRON", "every now and then")

	env := &Reader{}
	env.Schedule("TEST_CRON", "*/5 * * * *")

	if env.Err() == nil {
		t.Fatal("expected an error")
	}
}
