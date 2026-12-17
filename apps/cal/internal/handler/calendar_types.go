package handler

import (
	"uuid"

	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
)

type Calendar struct {
	ID          uuid.UUID `json:"id"`
	AccountID   uuid.UUID `json:"accountId"`
	Name        string    `json:"name"`
	Description *string   `json:"description"`
	TimeZone    string    `json:"timeZone"`
	Color       string    `json:"color"`
	AccessRole  string    `json:"accessRole" enum:"owner,writer,reader,freeBusyReader"`
	IsPrimary   bool      `json:"isPrimary"`
	Visible     bool      `json:"visible"`
	Writable    bool      `json:"writable"`
}

func newCalendar(cal domain.Calendar) Calendar {
	return Calendar{
		ID:          cal.ID,
		AccountID:   cal.AccountID,
		Name:        cal.Name,
		Description: cal.Description,
		TimeZone:    cal.TimeZone,
		Color:       cal.Color,
		AccessRole:  string(cal.AccessRole),
		IsPrimary:   cal.IsPrimary,
		Visible:     cal.Visible,
		Writable:    cal.AccessRole.Writable(),
	}
}

type CalendarList struct {
	Items []Calendar `json:"items" nullable:"false"`
}

type CalendarListOutput struct {
	Body CalendarList
}

type CalendarOutput struct {
	Body Calendar
}

type CalendarPathInput struct {
	CalendarID string `path:"calendarId" format:"uuid"`
}

type UpdateCalendarBody struct {
	Visible bool `json:"visible"`
}

type UpdateCalendarInput struct {
	CalendarPathInput
	Body UpdateCalendarBody
}
