package service

import (
	"context"
	"time"

	"github.com/robfig/cron/v3"

	"github.com/tahminator/forthepeople/internal/schedule"
)

type TravelScheduler struct {
	travel *TravelService
	when   cron.Schedule
	now    func() time.Time
}

func NewTravelScheduler(travel *TravelService, when cron.Schedule, now func() time.Time) *TravelScheduler {
	if now == nil {
		now = time.Now
	}

	return &TravelScheduler{travel: travel, when: when, now: now}
}

func (s *TravelScheduler) Run(ctx context.Context) {
	schedule.Run(ctx, s.when, s.now, s.RunOnce)
}

func (s *TravelScheduler) RunOnce(ctx context.Context) {
	s.travel.RunOnce(ctx, s.now())
}
