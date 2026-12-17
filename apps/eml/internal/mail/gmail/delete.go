package gmail

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"

	gmailapi "google.golang.org/api/gmail/v1"
	"google.golang.org/api/googleapi"

	"github.com/tahminator/forthepeople/apps/eml/internal/mail"
)

func (p *Provider) Delete(ctx context.Context, account mail.Account, messages []mail.MessageRef) error {
	if len(messages) == 0 {
		return nil
	}

	service, err := p.service(ctx, account)
	if err != nil {
		return err
	}

	ids := make([]string, 0, len(messages))

	for _, message := range messages {
		ids = append(ids, message.ExternalID)
	}

	for start := 0; start < len(ids); start += modifyChunkSize {
		err := service.Users.Messages.BatchDelete("me", &gmailapi.BatchDeleteMessagesRequest{
			Ids: ids[start:min(start+modifyChunkSize, len(ids))],
		}).Context(ctx).Do()
		if err != nil {
			return classifyDelete(err)
		}
	}

	return nil
}

func classifyDelete(err error) error {
	var apiErr *googleapi.Error

	if errors.As(err, &apiErr) && apiErr.Code == http.StatusForbidden && slices.Contains(apiReasons(apiErr), "insufficientPermissions") {
		return fmt.Errorf("%w: gmail needs full mail access to delete forever", mail.ErrScopeMissing)
	}

	return classify(err)
}
