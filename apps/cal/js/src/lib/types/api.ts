import type { components, paths } from "@/lib/api/schema.gen";

type Schemas = components["schemas"];

type SettingsPath = paths["/api/notifications/settings"];

export type NotificationSettings =
  SettingsPath["get"]["responses"][200]["content"]["application/json"];

export type PatchNotificationSettingsBody = Schemas["PatchNotificationSettingsBody"];

export type Contact = Schemas["Contact"];

export type Account = Schemas["Account"];

export type AccountList = Schemas["AccountList"];

export type AccountColor = Account["color"];

export type AccountStatus = Account["status"];

export type UpdateAccountBody = Schemas["UpdateAccountBody"];

export type Calendar = Schemas["Calendar"];

export type CalendarList = Schemas["CalendarList"];

export type CalendarAccessRole = Calendar["accessRole"];

export type CalendarSummary = Schemas["CalendarSummary"];

export type UpdateCalendarBody = Schemas["UpdateCalendarBody"];

export type Address = Schemas["Address"];

export type Attendee = Schemas["Attendee"];

export type AttendeeStatus = Attendee["status"];

export type RsvpStatus = Exclude<AttendeeStatus, "needs-action">;

export type Event = Schemas["Event"];

export type EventStatus = Event["status"];

export type EventTransparency = Event["transparency"];

export type EventType = Event["eventType"];

export type OutOfOffice = Schemas["OutOfOffice"];

export type DeclineMode = OutOfOffice["declineMode"];

export type EventList = Schemas["EventList"];

export type EventSearchPage = Schemas["EventSearchPage"];

export type OpenEventBody = Schemas["OpenEventBody"];

export type RespondEventBody = Schemas["RespondEventBody"];

export type Guest = Schemas["Guest"];

export type EventDraft = Schemas["EventDraft"];

export type EventDraftMode = EventDraft["mode"];

export type EditScope = EventDraft["scope"];

export type EventDraftPage = Schemas["EventDraftPage"];

export type CreateDraftBody = Schemas["CreateDraftBody"];

export type UpdateDraftBody = Schemas["UpdateDraftBody"];

export type EmbedEvent = Schemas["EmbedEvent"];

export type MintEmbedBody = Schemas["MintEmbedBody"];

export type MintEmbedResponse = Schemas["MintEmbedResponse"];

export type SyncOutcome = Schemas["SyncOutcome"];

export type SyncResult = Schemas["SyncResult"];

export type TravelSettings = Schemas["TravelSettings"];

export type PatchTravelSettingsBody = Schemas["PatchTravelSettingsBody"];

export type Trip = Schemas["Trip"];

export type TravelMode = Trip["mode"];

export type TripModeChoice = Schemas["PutTripBody"]["mode"];

export type Task = Schemas["Task"];

export type TaskList = Schemas["TaskList"];

export type TaskBoard = Schemas["TaskBoard"];

export type PlaceSuggestion = Schemas["PlaceSuggestion"];
