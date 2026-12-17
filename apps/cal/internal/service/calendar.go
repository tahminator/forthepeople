package service

import (
	"context"
	"uuid"

	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
	"github.com/tahminator/forthepeople/apps/cal/internal/repository"
	"github.com/tahminator/forthepeople/internal/users"
)

type CalendarService struct {
	calendars repository.CalendarRepository
}

func NewCalendarService(calendars repository.CalendarRepository) *CalendarService {
	return &CalendarService{calendars: calendars}
}

func (s *CalendarService) List(ctx context.Context, user users.User) ([]domain.Calendar, error) {
	return s.calendars.List(ctx, user.ID)
}

func (s *CalendarService) Update(ctx context.Context, user users.User, id uuid.UUID, update domain.CalendarUpdate) (domain.Calendar, error) {
	return s.calendars.Update(ctx, user.ID, id, update)
}
