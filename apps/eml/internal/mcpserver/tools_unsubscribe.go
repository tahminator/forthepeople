package mcpserver

import (
	"context"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
)

type UnsubscribeInput struct {
	MessageID string `json:"message_id" jsonschema:"Message ID from get_thread whose unsubscribe field is set"`
}

type UnsubscribeOutput struct {
	Method    string  `json:"method" jsonschema:"one_click, email or link"`
	Completed bool    `json:"completed" jsonschema:"True when eml unsubscribed the person. False when the person must open url themselves to finish"`
	Email     *string `json:"email,omitempty" jsonschema:"The address the unsubscribe email was sent to, for method email"`
	URL       *string `json:"url,omitempty" jsonschema:"The sender's unsubscribe page for the person to open, for method link. Do not fetch it yourself."`
	Note      string  `json:"note"`
}

func (t *toolset) unsubscribe(ctx context.Context, input UnsubscribeInput) (UnsubscribeOutput, error) {
	id, err := parseID("message_id", input.MessageID)
	if err != nil {
		return UnsubscribeOutput{}, err
	}

	ctx, cancel := context.WithTimeout(ctx, sendTimeout)
	defer cancel()

	result, err := t.deps.Unsubscriber.Unsubscribe(ctx, t.user(), id)
	if err != nil {
		return UnsubscribeOutput{}, err
	}

	output := UnsubscribeOutput{
		Method:    string(result.Method),
		Completed: result.Completed,
		Email:     result.Email,
		URL:       result.URL,
	}

	switch result.Method {
	case domain.UnsubscribeOneClick:
		output.Note = "Unsubscribed with the sender's one-click unsubscribe."
	case domain.UnsubscribeEmail:
		output.Note = "Sent an unsubscribe email from the person's mailbox."
	case domain.UnsubscribeLink:
		output.Note = "The sender only offers an unsubscribe page. Give the person the url to open; nothing was done yet."
	}

	return output, nil
}
