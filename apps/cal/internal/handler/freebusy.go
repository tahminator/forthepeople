package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/forthepeople/apps/cal/internal/service"
	"github.com/tahminator/forthepeople/internal/httpkit"
	"github.com/tahminator/forthepeople/internal/users"
)

type BusyRange struct {
	Start time.Time `json:"start"`
	End   time.Time `json:"end"`
}

type GuestBusy struct {
	Email string      `json:"email"`
	Busy  []BusyRange `json:"busy" nullable:"false"`
}

type FreeBusyList struct {
	Items []GuestBusy `json:"items" nullable:"false"`
}

type FreeBusyOutput struct {
	Body FreeBusyList
}

type FreeBusyInput struct {
	From  time.Time `query:"from" required:"true"`
	To    time.Time `query:"to" required:"true"`
	Email []string  `query:"email" maxItems:"20"`
}

type FreeBusyHandler struct {
	busy *service.FreeBusyService
}

func NewFreeBusyHandler(busy *service.FreeBusyService) *FreeBusyHandler {
	return &FreeBusyHandler{busy: busy}
}

func (h *FreeBusyHandler) Register(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "get-free-busy",
		Method:      http.MethodGet,
		Path:        "/freebusy",
		Summary:     "Busy times for guests, as visible to the user's Google accounts",
		Tags:        []string{"contacts"},
		Security:    httpkit.CookieAuth,
	}, h.lookup)
}

func newBusyRange(busy service.BusyRange) BusyRange {
	return BusyRange{Start: busy.Start, End: busy.End}
}

func newGuestBusy(guest service.GuestBusy) GuestBusy {
	return GuestBusy{Email: guest.Email, Busy: httpkit.MapItems(guest.Busy, newBusyRange)}
}

func (h *FreeBusyHandler) lookup(ctx context.Context, input *FreeBusyInput) (*FreeBusyOutput, error) {
	guests, err := h.busy.Lookup(ctx, users.Current(ctx), input.Email, input.From, input.To)
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &FreeBusyOutput{Body: FreeBusyList{Items: httpkit.MapItems(guests, newGuestBusy)}}, nil
}
