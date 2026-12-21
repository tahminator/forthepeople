package mcpserver

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"uuid"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/mcpkit"
)

const maxThreadsPerUpdate = 50

var moveTargets = []domain.FolderRole{
	domain.FolderRoleInbox,
	domain.FolderRoleArchive,
	domain.FolderRoleTrash,
	domain.FolderRoleSpam,
}

func moveTargetNames() []any {
	names := make([]any, len(moveTargets))

	for i, role := range moveTargets {
		names[i] = string(role)
	}

	return names
}

type UpdateThreadsInput struct {
	ThreadIDs []string `json:"thread_ids" jsonschema:"Threads to change (IDs from search_messages), at most 50"`
	Read      *bool    `json:"read,omitempty" jsonschema:"true marks every message read, false marks the thread unread. Omit to leave it."`
	Starred   *bool    `json:"starred,omitempty" jsonschema:"true stars the thread, false unstars it. Omit to leave it."`
	MoveTo    string   `json:"move_to,omitempty" jsonschema:"inbox, archive, trash or spam. Omit to leave the thread where it is."`
}

type ThreadUpdateOutput struct {
	ThreadID string `json:"thread_id"`
	Updated  bool   `json:"updated"`
	Error    string `json:"error,omitempty"`
}

type UpdateThreadsOutput struct {
	Updated int                  `json:"updated" jsonschema:"How many threads changed"`
	Failed  int                  `json:"failed"`
	Threads []ThreadUpdateOutput `json:"threads"`
}

func (t *toolset) updateThreads(ctx context.Context, input UpdateThreadsInput) (UpdateThreadsOutput, error) {
	change, err := parseThreadChange(input)
	if err != nil {
		return UpdateThreadsOutput{}, err
	}

	if len(input.ThreadIDs) == 0 {
		return UpdateThreadsOutput{}, mcpkit.InvalidParams("thread_ids needs at least one thread")
	}

	if len(input.ThreadIDs) > maxThreadsPerUpdate {
		return UpdateThreadsOutput{}, mcpkit.InvalidParams("thread_ids may hold at most %d threads", maxThreadsPerUpdate)
	}

	ids := make([]uuid.UUID, 0, len(input.ThreadIDs))
	seen := map[uuid.UUID]bool{}

	for _, raw := range input.ThreadIDs {
		id, err := parseID("thread_ids", raw)
		if err != nil {
			return UpdateThreadsOutput{}, err
		}

		if !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}

	ctx, cancel := context.WithTimeout(ctx, sendTimeout)
	defer cancel()

	output := UpdateThreadsOutput{Threads: make([]ThreadUpdateOutput, 0, len(ids))}

	for _, id := range ids {
		result := ThreadUpdateOutput{ThreadID: id.String(), Updated: true}

		if err := t.deps.Organizer.UpdateThread(ctx, t.user(), id, change); err != nil {
			result.Updated = false
			result.Error = threadUpdateError(ctx, id, err)
			output.Failed++
		} else {
			output.Updated++
		}

		output.Threads = append(output.Threads, result)
	}

	return output, nil
}

func parseThreadChange(input UpdateThreadsInput) (domain.ThreadChange, error) {
	change := domain.ThreadChange{Read: input.Read, Starred: input.Starred}

	if input.MoveTo != "" {
		role := domain.FolderRole(input.MoveTo)

		if !slices.Contains(moveTargets, role) {
			return domain.ThreadChange{}, mcpkit.InvalidParams("move_to must be inbox, archive, trash or spam")
		}

		change.MoveTo = &role
	}

	if change.Read == nil && change.Starred == nil && change.MoveTo == nil {
		return domain.ThreadChange{}, mcpkit.InvalidParams("pass read, starred or move_to")
	}

	return change, nil
}

func threadUpdateError(ctx context.Context, threadID uuid.UUID, err error) string {
	switch {
	case errors.Is(err, errs.ErrNotFound):
		return "not found"
	case errors.Is(err, errs.ErrInvalid):
		return errs.Detail(err, errs.ErrInvalid)
	case errors.Is(err, errs.ErrUnsupported):
		return errs.Detail(err, errs.ErrUnsupported)
	case errors.Is(err, errs.ErrReauthRequired):
		return "this mailbox needs to be reconnected in eml"
	case errors.Is(err, errs.ErrUnavailable):
		return "mail provider is temporarily unavailable; try again later"
	case errors.Is(err, errs.ErrThrottled):
		return "too many changes; try again later"
	case errors.Is(err, context.DeadlineExceeded):
		return "timed out; check the thread in eml before trying again"
	}

	slog.WarnContext(ctx, "mcp thread update failed", "thread_id", threadID, "err", err)

	return "could not update this thread"
}
