package handler

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/service"
	"github.com/tahminator/forthepeople/internal/httpkit"
	"github.com/tahminator/forthepeople/internal/users"
)

type UnsubscribeHandler struct {
	unsubscribes *service.UnsubscribeService
}

func NewUnsubscribeHandler(unsubscribes *service.UnsubscribeService) *UnsubscribeHandler {
	return &UnsubscribeHandler{unsubscribes: unsubscribes}
}

type UnsubscribeOption struct {
	Method string  `json:"method" enum:"one_click,email,link" doc:"How eml unsubscribes: one_click asks the sender's server directly, email sends an unsubscribe email from this mailbox, link opens the sender's page"`
	Email  *string `json:"email,omitempty" doc:"The address an email unsubscribe is sent to"`
	URL    *string `json:"url,omitempty" doc:"The sender's unsubscribe page, given only when it must be opened"`
}

func newUnsubscribeOption(list *domain.ListUnsubscribe) *UnsubscribeOption {
	if list == nil {
		return nil
	}

	option := UnsubscribeOption{Method: string(list.Method())}

	switch list.Method() {
	case domain.UnsubscribeEmail:
		option.Email = &list.Mail.Address
	case domain.UnsubscribeLink:
		option.URL = list.URL
	case domain.UnsubscribeOneClick:
	}

	return &option
}

type UnsubscribeResult struct {
	Method    string  `json:"method" enum:"one_click,email,link"`
	Completed bool    `json:"completed" doc:"True when eml unsubscribed; false when the sender's page in url must be opened to finish"`
	Email     *string `json:"email,omitempty" doc:"The address the unsubscribe email was sent to"`
	URL       *string `json:"url,omitempty" doc:"The sender's unsubscribe page to open when completed is false"`
}

type UnsubscribeOutput struct {
	Body UnsubscribeResult
}

func (h *UnsubscribeHandler) Register(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "unsubscribe-message",
		Method:      http.MethodPost,
		Path:        "/messages/{messageId}/unsubscribe",
		Summary:     "Unsubscribe from the mailing list that sent a message, by one-click request, by email, or by returning the sender's page to open",
		Tags:        []string{"mail"},
		Security:    httpkit.CookieAuth,
	}, h.unsubscribe)
}

func (h *UnsubscribeHandler) unsubscribe(ctx context.Context, input *MessagePathInput) (*UnsubscribeOutput, error) {
	id, err := httpkit.ParseID(input.MessageID)
	if err != nil {
		return nil, err
	}

	result, err := h.unsubscribes.Unsubscribe(ctx, users.Current(ctx), id)
	if err != nil {
		return nil, problem(ctx, err)
	}

	return &UnsubscribeOutput{Body: UnsubscribeResult{
		Method:    string(result.Method),
		Completed: result.Completed,
		Email:     result.Email,
		URL:       result.URL,
	}}, nil
}
