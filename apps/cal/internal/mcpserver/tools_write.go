package mcpserver

import (
	"context"
	"log/slog"
	"strings"
	"uuid"

	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
)

var uuidZero uuid.UUID

type GuestInput struct {
	Email    string `json:"email"`
	Name     string `json:"name,omitempty"`
	Optional bool   `json:"optional,omitempty"`
}

type CreateEventDraftInput struct {
	CalendarID     string       `json:"calendar_id,omitempty" jsonschema:"Optional destination calendar UUID"`
	Summary        string       `json:"summary,omitempty"`
	Description    string       `json:"description,omitempty"`
	Location       string       `json:"location,omitempty"`
	Start          string       `json:"start,omitempty" jsonschema:"RFC3339 timestamp"`
	End            string       `json:"end,omitempty" jsonschema:"RFC3339 timestamp"`
	AllDay         *bool        `json:"all_day,omitempty"`
	TimeZone       string       `json:"time_zone,omitempty" jsonschema:"IANA time zone"`
	RecurrenceRule string       `json:"recurrence_rule,omitempty"`
	Guests         []GuestInput `json:"guests,omitempty"`
	AddConference  *bool        `json:"add_conference,omitempty"`
	SendUpdates    *bool        `json:"send_updates,omitempty"`
}

type UpdateEventDraftInput struct {
	DraftID        string        `json:"draft_id" jsonschema:"Draft UUID"`
	Version        int           `json:"version" jsonschema:"Current draft version for optimistic locking"`
	CalendarID     *string       `json:"calendar_id,omitempty"`
	Summary        *string       `json:"summary,omitempty"`
	Description    *string       `json:"description,omitempty"`
	Location       *string       `json:"location,omitempty"`
	Start          *string       `json:"start,omitempty" jsonschema:"RFC3339 timestamp"`
	End            *string       `json:"end,omitempty" jsonschema:"RFC3339 timestamp"`
	AllDay         *bool         `json:"all_day,omitempty"`
	TimeZone       *string       `json:"time_zone,omitempty"`
	RecurrenceRule *string       `json:"recurrence_rule,omitempty"`
	Guests         *[]GuestInput `json:"guests,omitempty"`
	AddConference  *bool         `json:"add_conference,omitempty"`
	SendUpdates    *bool         `json:"send_updates,omitempty"`
}

type DraftOutput struct {
	DraftID string `json:"draft_id"`
	URL     string `json:"url"`
	Version int    `json:"version"`
}

type CreateEventInput struct {
	CalendarID     string       `json:"calendar_id" jsonschema:"Destination writable calendar UUID"`
	Summary        string       `json:"summary"`
	Description    string       `json:"description,omitempty"`
	Location       string       `json:"location,omitempty"`
	Start          string       `json:"start" jsonschema:"RFC3339 timestamp"`
	End            string       `json:"end" jsonschema:"RFC3339 timestamp"`
	AllDay         bool         `json:"all_day,omitempty"`
	TimeZone       string       `json:"time_zone,omitempty" jsonschema:"IANA time zone"`
	RecurrenceRule string       `json:"recurrence_rule,omitempty"`
	Guests         []GuestInput `json:"guests,omitempty"`
	AddConference  bool         `json:"add_conference,omitempty"`
	SendUpdates    *bool        `json:"send_updates,omitempty"`
}

type UpdateEventInput struct {
	EventID        string        `json:"event_id" jsonschema:"Existing event UUID"`
	Summary        *string       `json:"summary,omitempty"`
	Description    *string       `json:"description,omitempty"`
	Location       *string       `json:"location,omitempty"`
	Start          *string       `json:"start,omitempty"`
	End            *string       `json:"end,omitempty"`
	AllDay         *bool         `json:"all_day,omitempty"`
	TimeZone       *string       `json:"time_zone,omitempty"`
	RecurrenceRule *string       `json:"recurrence_rule,omitempty"`
	Guests         *[]GuestInput `json:"guests,omitempty"`
	AddConference  *bool         `json:"add_conference,omitempty"`
	SendUpdates    *bool         `json:"send_updates,omitempty"`
}

type RespondToEventInput struct {
	EventID string `json:"event_id" jsonschema:"Event UUID"`
	Status  string `json:"status" jsonschema:"RSVP status: accepted, tentative, or declined"`
	Comment string `json:"comment,omitempty" jsonschema:"Optional note sent to the organizer with the response"`
}

type SavedEventOutput struct {
	URL   string      `json:"url"`
	Event EventOutput `json:"event"`
}

func (t *toolset) createEventDraft(ctx context.Context, input CreateEventDraftInput) (DraftOutput, error) {
	start, update, err := parseCreateFields(input)
	if err != nil {
		return DraftOutput{}, err
	}

	draft, err := t.deps.Drafts.Create(ctx, t.user(), start)
	if err != nil {
		return DraftOutput{}, err
	}

	if hasCreatePatch(input) {
		merged := mergeDraftUpdate(draft, update)

		draft, err = t.deps.Drafts.Update(ctx, t.user(), draft.ID, draft.Version, merged)
		if err != nil {
			return DraftOutput{}, err
		}
	}

	return t.draftOutput(draft), nil
}

func (t *toolset) updateEventDraft(ctx context.Context, input UpdateEventDraftInput) (DraftOutput, error) {
	draftID, err := parseID("draft_id", input.DraftID)
	if err != nil {
		return DraftOutput{}, err
	}

	current, err := t.deps.Drafts.Find(ctx, t.user(), draftID)
	if err != nil {
		return DraftOutput{}, err
	}

	merged, err := applyUpdateDraftInput(current, input)
	if err != nil {
		return DraftOutput{}, err
	}

	updated, err := t.deps.Drafts.Update(ctx, t.user(), current.ID, input.Version, merged)
	if err != nil {
		return DraftOutput{}, err
	}

	return t.draftOutput(updated), nil
}

func (t *toolset) createEvent(ctx context.Context, input CreateEventInput) (SavedEventOutput, error) {
	calendarID, err := parseID("calendar_id", input.CalendarID)
	if err != nil {
		return SavedEventOutput{}, err
	}

	startTime, err := parseInstant("start", input.Start, false)
	if err != nil {
		return SavedEventOutput{}, err
	}

	endTime, err := parseInstant("end", input.End, false)
	if err != nil {
		return SavedEventOutput{}, err
	}

	guests, err := parseGuests(input.Guests)
	if err != nil {
		return SavedEventOutput{}, err
	}

	draft, err := t.deps.Drafts.Create(ctx, t.user(), DraftStart{
		Mode:       domain.EventDraftModeNew,
		CalendarID: &calendarID,
		Start:      &startTime,
		End:        &endTime,
		AllDay:     input.AllDay,
		TimeZone:   strings.TrimSpace(input.TimeZone),
	})
	if err != nil {
		return SavedEventOutput{}, err
	}

	sendUpdates := true
	if input.SendUpdates != nil {
		sendUpdates = *input.SendUpdates
	}

	fields := draft.Fields
	fields.Summary = input.Summary
	fields.Description = input.Description
	fields.Location = input.Location
	fields.RecurrenceRule = input.RecurrenceRule
	fields.Guests = guests
	fields.AddConference = input.AddConference

	return t.updateAndSaveDraft(ctx, draft, domain.EventDraftUpdate{
		CalendarID:  &calendarID,
		Scope:       domain.EditScopeInstance,
		Fields:      fields,
		SendUpdates: sendUpdates,
	})
}

func (t *toolset) updateEvent(ctx context.Context, input UpdateEventInput) (SavedEventOutput, error) {
	eventID, err := parseID("event_id", input.EventID)
	if err != nil {
		return SavedEventOutput{}, err
	}

	draft, err := t.deps.Drafts.Create(ctx, t.user(), DraftStart{
		Mode:    domain.EventDraftModeEdit,
		EventID: &eventID,
		Scope:   domain.EditScopeInstance,
	})
	if err != nil {
		return SavedEventOutput{}, err
	}

	merged, err := applyUpdateDraftInput(draft, UpdateEventDraftInput{
		Summary:        input.Summary,
		Description:    input.Description,
		Location:       input.Location,
		Start:          input.Start,
		End:            input.End,
		AllDay:         input.AllDay,
		TimeZone:       input.TimeZone,
		RecurrenceRule: input.RecurrenceRule,
		Guests:         input.Guests,
		AddConference:  input.AddConference,
		SendUpdates:    input.SendUpdates,
	})
	if err != nil {
		t.cleanupDraft(ctx, draft.ID)

		return SavedEventOutput{}, err
	}

	return t.updateAndSaveDraft(ctx, draft, merged)
}

func (t *toolset) respondToEvent(ctx context.Context, input RespondToEventInput) (SavedEventOutput, error) {
	eventID, err := parseID("event_id", input.EventID)
	if err != nil {
		return SavedEventOutput{}, err
	}

	status, err := parseRSVPStatus(input.Status)
	if err != nil {
		return SavedEventOutput{}, err
	}

	updated, err := t.deps.Writer.Respond(ctx, t.user(), eventID, status, input.Comment)
	if err != nil {
		return SavedEventOutput{}, err
	}

	return SavedEventOutput{
		URL:   strings.TrimSuffix(t.deps.Config.PublicURL, "/") + "/events/" + updated.ID.String(),
		Event: toEventOutput(updated),
	}, nil
}

func (t *toolset) updateAndSaveDraft(ctx context.Context, draft domain.EventDraft, update domain.EventDraftUpdate) (SavedEventOutput, error) {
	if _, err := t.deps.Drafts.Update(ctx, t.user(), draft.ID, draft.Version, update); err != nil {
		t.cleanupDraft(ctx, draft.ID)

		return SavedEventOutput{}, err
	}

	saved, err := t.deps.Drafts.Save(ctx, t.user(), draft.ID)
	if err != nil {
		t.cleanupDraft(ctx, draft.ID)

		return SavedEventOutput{}, err
	}

	return SavedEventOutput{
		URL:   strings.TrimSuffix(t.deps.Config.PublicURL, "/") + "/events/" + saved.ID.String(),
		Event: toEventOutput(saved),
	}, nil
}

func (t *toolset) cleanupDraft(ctx context.Context, draftID uuid.UUID) {
	if err := t.deps.Drafts.Delete(context.WithoutCancel(ctx), t.user(), draftID); err != nil {
		slog.WarnContext(ctx, "delete failed mcp draft", "draft_id", draftID, "err", err)
	}
}

func (t *toolset) draftOutput(draft domain.EventDraft) DraftOutput {
	return DraftOutput{
		DraftID: draft.ID.String(),
		URL:     strings.TrimSuffix(t.deps.Config.PublicURL, "/") + "/compose/" + draft.ID.String(),
		Version: draft.Version,
	}
}

func parseCreateFields(input CreateEventDraftInput) (DraftStart, UpdateEventDraftInput, error) {
	calID, err := parseOptionalID("calendar_id", input.CalendarID)
	if err != nil {
		return DraftStart{}, UpdateEventDraftInput{}, err
	}

	startAt, err := parseOptionalInstant("start", input.Start)
	if err != nil {
		return DraftStart{}, UpdateEventDraftInput{}, err
	}

	endAt, err := parseOptionalInstant("end", input.End)
	if err != nil {
		return DraftStart{}, UpdateEventDraftInput{}, err
	}

	allDay := input.AllDay != nil && *input.AllDay
	start := DraftStart{
		Mode:       domain.EventDraftModeNew,
		CalendarID: calID,
		Start:      startAt,
		End:        endAt,
		AllDay:     allDay,
		TimeZone:   strings.TrimSpace(input.TimeZone),
	}

	patch := UpdateEventDraftInput{
		AllDay:      input.AllDay,
		SendUpdates: input.SendUpdates,
	}

	if input.Summary != "" {
		patch.Summary = &input.Summary
	}

	if input.Description != "" {
		patch.Description = &input.Description
	}

	if input.Location != "" {
		patch.Location = &input.Location
	}

	if input.RecurrenceRule != "" {
		patch.RecurrenceRule = &input.RecurrenceRule
	}

	if input.AddConference != nil {
		patch.AddConference = input.AddConference
	}

	if len(input.Guests) > 0 {
		guests := input.Guests
		patch.Guests = &guests
	}

	return start, patch, nil
}

func hasCreatePatch(input CreateEventDraftInput) bool {
	return input.Summary != "" ||
		input.Description != "" ||
		input.Location != "" ||
		input.RecurrenceRule != "" ||
		len(input.Guests) > 0 ||
		input.AddConference != nil ||
		input.SendUpdates != nil
}

func mergeDraftUpdate(current domain.EventDraft, patch UpdateEventDraftInput) domain.EventDraftUpdate {
	merged, _ := applyUpdateDraftInput(current, patch)

	return merged
}

func applyUpdateDraftInput(current domain.EventDraft, input UpdateEventDraftInput) (domain.EventDraftUpdate, error) {
	calID := current.CalendarID
	if input.CalendarID != nil {
		parsed, err := parseOptionalID("calendar_id", *input.CalendarID)
		if err != nil {
			return domain.EventDraftUpdate{}, err
		}

		calID = parsed
	}

	fields := current.Fields

	if input.Summary != nil {
		fields.Summary = *input.Summary
	}

	if input.Description != nil {
		fields.Description = *input.Description
	}

	if input.Location != nil {
		fields.Location = *input.Location
	}

	if input.Start != nil {
		parsed, err := parseInstant("start", *input.Start, false)
		if err != nil {
			return domain.EventDraftUpdate{}, err
		}

		fields.Start = parsed
	}

	if input.End != nil {
		parsed, err := parseInstant("end", *input.End, false)
		if err != nil {
			return domain.EventDraftUpdate{}, err
		}

		fields.End = parsed
	}

	if input.AllDay != nil {
		fields.AllDay = *input.AllDay
	}

	if input.TimeZone != nil {
		fields.TimeZone = strings.TrimSpace(*input.TimeZone)
	}

	if input.RecurrenceRule != nil {
		fields.RecurrenceRule = *input.RecurrenceRule
	}

	if input.Guests != nil {
		guests, err := parseGuests(*input.Guests)
		if err != nil {
			return domain.EventDraftUpdate{}, err
		}

		fields.Guests = guests
	}

	if input.AddConference != nil {
		fields.AddConference = *input.AddConference
	}

	sendUpdates := current.SendUpdates
	if input.SendUpdates != nil {
		sendUpdates = *input.SendUpdates
	}

	return domain.EventDraftUpdate{
		CalendarID:  calID,
		Scope:       current.Scope,
		Fields:      fields,
		SendUpdates: sendUpdates,
	}, nil
}
