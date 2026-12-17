package gmail

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"time"

	"golang.org/x/sync/errgroup"
	gmailapi "google.golang.org/api/gmail/v1"
	"google.golang.org/api/googleapi"

	"github.com/tahminator/forthepeople/apps/eml/internal/mail"
)

const (
	listPageSize  = 500
	sinkChunkSize = 100
	fetchWorkers  = 2
	maxRetries    = 3
)

var (
	fetchInterval = 65 * time.Millisecond
	retryBaseWait = time.Second
)

func retry[T any](ctx context.Context, fn func() (T, error)) (T, error) {
	wait := retryBaseWait

	for attempt := range maxRetries + 1 {
		result, err := fn()
		if err == nil || attempt == maxRetries || !isRetryable(err) {
			return result, err
		}

		timer := time.NewTimer(wait)

		select {
		case <-ctx.Done():
			timer.Stop()

			var zero T

			return zero, ctx.Err()
		case <-timer.C:
		}

		wait *= 3
	}

	var zero T

	return zero, nil
}

func (p *Provider) Sync(ctx context.Context, account mail.Account, request mail.SyncRequest, sink mail.SyncSink) (mail.SyncCursor, error) {
	service, err := p.service(ctx, account)
	if err != nil {
		return mail.SyncCursor{}, err
	}

	folders, err := p.syncFolders(ctx, service, sink)
	if err != nil {
		return mail.SyncCursor{}, err
	}

	if request.Full || request.Cursor.HistoryID == nil {
		return fullSync(ctx, service, request, folders, sink)
	}

	return incrementalSync(ctx, service, *request.Cursor.HistoryID, folders, sink)
}

func fullSync(ctx context.Context, service *gmailapi.Service, request mail.SyncRequest, folders folderSet, sink mail.SyncSink) (mail.SyncCursor, error) {
	profile, err := service.Users.GetProfile("me").Context(ctx).Do()
	if err != nil {
		return mail.SyncCursor{}, classify(err)
	}

	historyID := strconv.FormatUint(profile.HistoryId, 10)

	ids, err := listMessageIDs(ctx, service, request)
	if err != nil {
		return mail.SyncCursor{}, err
	}

	if len(request.KnownExternalIDs) > 0 {
		ids = filterUnknown(ids, request.KnownExternalIDs)
	}

	if _, err := fetchAndSink(ctx, service, ids, folders, sink); err != nil {
		return mail.SyncCursor{}, err
	}

	return mail.SyncCursor{HistoryID: &historyID}, nil
}

func filterUnknown(ids []string, known map[string]struct{}) []string {
	filtered := make([]string, 0, len(ids))

	for _, id := range ids {
		if _, ok := known[id]; ok {
			continue
		}

		filtered = append(filtered, id)
	}

	return filtered
}

func listMessageIDs(ctx context.Context, service *gmailapi.Service, request mail.SyncRequest) ([]string, error) {
	var ids []string

	pageToken := ""

	for {
		call := service.Users.Messages.List("me").IncludeSpamTrash(true).Fields("messages/id,nextPageToken").Context(ctx)

		if !request.Since.IsZero() {
			call = call.Q(fmt.Sprintf("after:%d", request.Since.Unix()))
		}

		size := int64(listPageSize)

		if request.Max > 0 {
			size = min(size, int64(request.Max-len(ids)))
		}

		call = call.MaxResults(size)

		if pageToken != "" {
			call = call.PageToken(pageToken)
		}

		response, err := retry(ctx, func() (*gmailapi.ListMessagesResponse, error) {
			return call.Do()
		})
		if err != nil {
			return nil, classify(err)
		}

		for _, message := range response.Messages {
			ids = append(ids, message.Id)
		}

		if response.NextPageToken == "" || (request.Max > 0 && len(ids) >= request.Max) {
			break
		}

		pageToken = response.NextPageToken
	}

	if request.Max > 0 && len(ids) > request.Max {
		ids = ids[:request.Max]
	}

	return ids, nil
}

func fetchAll(ctx context.Context, ids []string, fetch func(ctx context.Context, id string) (*gmailapi.Message, error)) ([]*gmailapi.Message, []string, error) {
	messages := make([]*gmailapi.Message, len(ids))

	var ticker *time.Ticker

	if fetchInterval > 0 {
		ticker = time.NewTicker(fetchInterval)
		defer ticker.Stop()
	}

	group, groupCtx := errgroup.WithContext(ctx)
	group.SetLimit(fetchWorkers)

	for i, id := range ids {
		if ticker != nil && i > 0 {
			select {
			case <-groupCtx.Done():
			case <-ticker.C:
			}
		}

		if groupCtx.Err() != nil {
			break
		}

		group.Go(func() error {
			message, err := fetch(groupCtx, id)
			if isNotFound(err) {
				return nil
			}

			if err != nil {
				return classify(err)
			}

			messages[i] = message

			return nil
		})
	}

	if err := group.Wait(); err != nil {
		return nil, nil, err
	}

	found := make([]*gmailapi.Message, 0, len(ids))

	var missing []string

	for i, message := range messages {
		if message == nil {
			missing = append(missing, ids[i])

			continue
		}

		found = append(found, message)
	}

	return found, missing, nil
}

func fetchAndSink(ctx context.Context, service *gmailapi.Service, ids []string, folders folderSet, sink mail.SyncSink) ([]string, error) {
	var missing []string

	for start := 0; start < len(ids); start += sinkChunkSize {
		chunk := ids[start:min(start+sinkChunkSize, len(ids))]

		messages, gone, err := fetchAll(ctx, chunk, func(ctx context.Context, id string) (*gmailapi.Message, error) {
			return retry(ctx, func() (*gmailapi.Message, error) {
				return fetchMessage(ctx, service, id)
			})
		})
		if err != nil {
			return nil, err
		}

		missing = append(missing, gone...)

		if len(messages) == 0 {
			continue
		}

		remote := make([]mail.RemoteMessage, 0, len(messages))

		for _, message := range messages {
			remote = append(remote, remoteMessage(message, folders))
		}

		if err := sink.Messages(ctx, remote); err != nil {
			return nil, err
		}
	}

	return missing, nil
}

type historyChanges struct {
	added   []string
	changed []string
	deleted []string
	latest  string
}

func incrementalSync(ctx context.Context, service *gmailapi.Service, historyID string, folders folderSet, sink mail.SyncSink) (mail.SyncCursor, error) {
	changes, err := listHistory(ctx, service, historyID)
	if err != nil {
		return mail.SyncCursor{}, err
	}

	missing, err := fetchAndSink(ctx, service, changes.added, folders, sink)
	if err != nil {
		return mail.SyncCursor{}, err
	}

	deleted := slices.Concat(changes.deleted, missing)

	if len(changes.changed) > 0 {
		gone, err := syncFlags(ctx, service, changes.changed, folders, sink)
		if err != nil {
			return mail.SyncCursor{}, err
		}

		deleted = append(deleted, gone...)
	}

	if len(deleted) > 0 {
		if err := sink.Deleted(ctx, deleted); err != nil {
			return mail.SyncCursor{}, err
		}
	}

	return mail.SyncCursor{HistoryID: &changes.latest}, nil
}

func syncFlags(ctx context.Context, service *gmailapi.Service, ids []string, folders folderSet, sink mail.SyncSink) ([]string, error) {
	var missing []string

	for start := 0; start < len(ids); start += sinkChunkSize {
		chunk := ids[start:min(start+sinkChunkSize, len(ids))]

		messages, gone, err := fetchAll(ctx, chunk, func(ctx context.Context, id string) (*gmailapi.Message, error) {
			return retry(ctx, func() (*gmailapi.Message, error) {
				return fetchLabels(ctx, service, id)
			})
		})
		if err != nil {
			return nil, err
		}

		missing = append(missing, gone...)

		if len(messages) == 0 {
			continue
		}

		changes := make([]mail.FlagChange, 0, len(messages))

		for _, message := range messages {
			changes = append(changes, flagChange(message, folders))
		}

		if err := sink.Flags(ctx, changes); err != nil {
			return nil, err
		}
	}

	return missing, nil
}

func listHistory(ctx context.Context, service *gmailapi.Service, historyID string) (historyChanges, error) {
	changes := historyChanges{latest: historyID}

	added := map[string]bool{}
	changed := map[string]bool{}
	deleted := map[string]bool{}

	var order []string

	seen := map[string]bool{}

	note := func(id string) {
		if !seen[id] {
			seen[id] = true
			order = append(order, id)
		}
	}

	pageToken := ""

	for {
		call := service.Users.History.List("me").Context(ctx)

		if pageToken != "" {
			call = call.PageToken(pageToken)
		}

		response, err := retry(ctx, func() (*gmailapi.ListHistoryResponse, error) {
			return call.Do(googleapi.QueryParameter("startHistoryId", historyID))
		})
		if isNotFound(err) {
			return historyChanges{}, fmt.Errorf("%w: gmail history %s", mail.ErrHistoryExpired, historyID)
		}

		if err != nil {
			return historyChanges{}, classify(err)
		}

		for _, history := range response.History {
			for _, item := range history.MessagesAdded {
				if item.Message != nil {
					note(item.Message.Id)
					added[item.Message.Id] = true
				}
			}

			for _, item := range history.MessagesDeleted {
				if item.Message != nil {
					note(item.Message.Id)
					deleted[item.Message.Id] = true
				}
			}

			for _, item := range history.LabelsAdded {
				if item.Message != nil {
					note(item.Message.Id)
					changed[item.Message.Id] = true
				}
			}

			for _, item := range history.LabelsRemoved {
				if item.Message != nil {
					note(item.Message.Id)
					changed[item.Message.Id] = true
				}
			}
		}

		if response.HistoryId != 0 {
			changes.latest = strconv.FormatUint(response.HistoryId, 10)
		}

		if response.NextPageToken == "" {
			break
		}

		pageToken = response.NextPageToken
	}

	for _, id := range order {
		switch {
		case deleted[id]:
			changes.deleted = append(changes.deleted, id)
		case added[id]:
			changes.added = append(changes.added, id)
		case changed[id]:
			changes.changed = append(changes.changed, id)
		}
	}

	return changes, nil
}
