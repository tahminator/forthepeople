import { makeGuestChip } from "@/lib/guests";
import type { GuestChip } from "@/lib/guests";
import type { DeclineMode, EditScope, EventDraft, Guest, UpdateDraftBody } from "@/lib/types/api";

export type DraftEventType = EventDraft["eventType"];

export const outOfOfficeTitle = "Out of office";

export const defaultDeclineMessage = "Declined because I am out of office";

export interface DraftFormState {
  eventType: DraftEventType;
  declineMode: DeclineMode;
  declineMessage: string;
  calendarId: string;
  scope: EditScope;
  summary: string;
  description: string;
  location: string;
  startValue: string;
  endValue: string;
  allDay: boolean;
  timeZone: string;
  recurrenceRule: string;
  requiredGuests: GuestChip[];
  optionalGuests: GuestChip[];
  guestsCanSeeOtherGuests: boolean;
  addConference: boolean;
  sendUpdates: boolean;
}

export const recurrenceOptions = [
  { value: "", label: "Does not repeat" },
  { value: "RRULE:FREQ=DAILY", label: "Daily" },
  { value: "RRULE:FREQ=WEEKLY", label: "Weekly" },
  { value: "RRULE:FREQ=MONTHLY", label: "Monthly" },
  { value: "RRULE:FREQ=YEARLY", label: "Yearly" },
] as const;

export const commonTimeZones = [
  "UTC",
  "America/New_York",
  "America/Chicago",
  "America/Denver",
  "America/Los_Angeles",
  "Europe/London",
  "Europe/Paris",
  "Asia/Tokyo",
  "Australia/Sydney",
];

function pad(value: number): string {
  return String(value).padStart(2, "0");
}

const DAY_MS = 86_400_000;

function toInputValue(iso: string, allDay: boolean): string {
  const date = new Date(iso);

  if (Number.isNaN(date.getTime())) {
    return "";
  }

  if (allDay) {
    return `${date.getUTCFullYear()}-${pad(date.getUTCMonth() + 1)}-${pad(date.getUTCDate())}`;
  }

  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}T${pad(date.getHours())}:${pad(date.getMinutes())}`;
}

export function shiftEndWithStart(form: DraftFormState, startValue: string): string {
  const before = new Date(fromInputValue(form.startValue, form.allDay, "")).getTime();
  const after = new Date(fromInputValue(startValue, form.allDay, "")).getTime();
  const end = new Date(fromInputValue(form.endValue, form.allDay, "")).getTime();

  if (Number.isNaN(before) || Number.isNaN(after) || Number.isNaN(end)) {
    return form.endValue;
  }

  return toInputValue(new Date(end + after - before).toISOString(), form.allDay);
}

export function fromInputValue(value: string, allDay: boolean, fallbackIso: string): string {
  if (value === "") {
    return fallbackIso;
  }

  const parsed = allDay ? new Date(`${value.slice(0, 10)}T00:00:00Z`) : new Date(value);

  return Number.isNaN(parsed.getTime()) ? fallbackIso : parsed.toISOString();
}

function allDayEndIso(form: DraftFormState, fallbackIso: string): string {
  const start = new Date(fromInputValue(form.startValue, true, fallbackIso)).getTime();
  const lastDay = new Date(fromInputValue(form.endValue, true, fallbackIso)).getTime();

  return new Date(Math.max(start, lastDay) + DAY_MS).toISOString();
}

function dayPart(value: string): string {
  return value.slice(0, 10);
}

export function withAllDay(form: DraftFormState, allDay: boolean): DraftFormState {
  if (form.allDay === allDay) {
    return form;
  }

  if (allDay) {
    return {
      ...form,
      allDay,
      startValue: dayPart(form.startValue),
      endValue: dayPart(form.endValue),
    };
  }

  return {
    ...form,
    allDay,
    startValue: `${dayPart(form.startValue)}T09:00`,
    endValue: `${dayPart(form.startValue)}T10:00`,
  };
}

export function withTimedRange(form: DraftFormState, start: Date, end: Date): DraftFormState {
  return {
    ...form,
    startValue: toInputValue(start.toISOString(), false),
    endValue: toInputValue(end.toISOString(), false),
  };
}

export function newEventFormState(start: Date, end: Date): DraftFormState {
  return withTimedRange(
    {
      eventType: "default",
      declineMode: "declineAllConflictingInvitations",
      declineMessage: defaultDeclineMessage,
      calendarId: "",
      scope: "instance",
      summary: "",
      description: "",
      location: "",
      startValue: "",
      endValue: "",
      allDay: false,
      timeZone: new Intl.DateTimeFormat().resolvedOptions().timeZone,
      recurrenceRule: "",
      requiredGuests: [],
      optionalGuests: [],
      guestsCanSeeOtherGuests: true,
      addConference: false,
      sendUpdates: true,
    },
    start,
    end,
  );
}

function allDayEndValue(draft: EventDraft): string {
  const exclusive = new Date(draft.end).getTime();
  const start = new Date(draft.start).getTime();

  return toInputValue(new Date(Math.max(start, exclusive - DAY_MS)).toISOString(), true);
}

export function draftToFormState(draft: EventDraft): DraftFormState {
  return {
    eventType: draft.eventType,
    declineMode: draft.declineMode === "" ? "declineNone" : draft.declineMode,
    declineMessage: draft.declineMessage,
    calendarId: draft.calendarId ?? "",
    scope: draft.scope,
    summary: draft.summary,
    description: draft.description,
    location: draft.location,
    startValue: toInputValue(draft.start, draft.allDay),
    endValue: draft.allDay ? allDayEndValue(draft) : toInputValue(draft.end, false),
    allDay: draft.allDay,
    timeZone:
      draft.timeZone === "" ? new Intl.DateTimeFormat().resolvedOptions().timeZone : draft.timeZone,
    recurrenceRule: draft.recurrenceRule,
    requiredGuests: draft.guests
      .filter((guest) => !guest.optional)
      .map((guest) => makeGuestChip(guest.name, guest.email)),
    optionalGuests: draft.guests
      .filter((guest) => guest.optional)
      .map((guest) => makeGuestChip(guest.name, guest.email)),
    guestsCanSeeOtherGuests: draft.guestsCanSeeOtherGuests,
    addConference: draft.addConference,
    sendUpdates: draft.sendUpdates,
  };
}

function chipsToGuests(chips: GuestChip[], optional: boolean): Guest[] {
  return chips
    .filter((chip) => chip.valid)
    .map((chip) => ({ name: chip.name, email: chip.email, optional }));
}

export function formStateToBody(
  form: DraftFormState,
  draft: EventDraft,
  version: number,
): UpdateDraftBody {
  const outOfOffice = form.eventType === "outOfOffice";

  return {
    ...(form.calendarId === "" ? {} : { calendarId: form.calendarId }),
    scope: form.scope,
    summary: form.summary,
    description: form.description,
    location: form.location,
    start: fromInputValue(form.startValue, form.allDay, draft.start),
    end: form.allDay
      ? allDayEndIso(form, draft.start)
      : fromInputValue(form.endValue, false, draft.end),
    allDay: form.allDay,
    timeZone: form.timeZone,
    recurrenceRule: form.recurrenceRule,
    guests: outOfOffice
      ? []
      : [...chipsToGuests(form.requiredGuests, false), ...chipsToGuests(form.optionalGuests, true)],
    guestsCanSeeOtherGuests: form.guestsCanSeeOtherGuests,
    addConference: outOfOffice ? false : form.addConference,
    sendUpdates: form.sendUpdates,
    ...(outOfOffice ? { declineMode: form.declineMode, declineMessage: form.declineMessage } : {}),
    version,
  };
}

export function draftSummary(form: DraftFormState): string {
  const summary = form.summary.trim();

  return summary === "" && form.eventType === "outOfOffice" ? outOfOfficeTitle : summary;
}

export function withEventType(
  form: DraftFormState,
  eventType: DraftEventType,
  eligible: readonly { id: string }[],
): DraftFormState {
  if (form.eventType === eventType) {
    return form;
  }

  const outOfOffice = eventType === "outOfOffice";
  const keep = eligible.some((cal) => cal.id === form.calendarId);
  const calendarId = outOfOffice && !keep ? (eligible[0]?.id ?? "") : form.calendarId;

  return withAllDay({ ...form, eventType, calendarId }, outOfOffice);
}

export function allDayRange(form: DraftFormState, fallback: Date): { start: Date; end: Date } {
  const start = new Date(fromInputValue(form.startValue, true, fallback.toISOString()));

  return { start, end: new Date(allDayEndIso(form, fallback.toISOString())) };
}
