import { makeGuestChip } from "@/lib/guests";
import type { GuestChip } from "@/lib/guests";
import type { EditScope, EventDraft, Guest, UpdateDraftBody } from "@/lib/types/api";

export interface DraftFormState {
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

  const parsed = allDay ? new Date(`${value}T00:00:00Z`) : new Date(value);

  return Number.isNaN(parsed.getTime()) ? fallbackIso : parsed.toISOString();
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

export function draftToFormState(draft: EventDraft): DraftFormState {
  return {
    calendarId: draft.calendarId ?? "",
    scope: draft.scope,
    summary: draft.summary,
    description: draft.description,
    location: draft.location,
    startValue: toInputValue(draft.start, draft.allDay),
    endValue: toInputValue(draft.end, draft.allDay),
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
  return {
    ...(form.calendarId === "" ? {} : { calendarId: form.calendarId }),
    scope: form.scope,
    summary: form.summary,
    description: form.description,
    location: form.location,
    start: fromInputValue(form.startValue, form.allDay, draft.start),
    end: fromInputValue(form.endValue, form.allDay, draft.end),
    allDay: form.allDay,
    timeZone: form.timeZone,
    recurrenceRule: form.recurrenceRule,
    guests: [
      ...chipsToGuests(form.requiredGuests, false),
      ...chipsToGuests(form.optionalGuests, true),
    ],
    guestsCanSeeOtherGuests: form.guestsCanSeeOtherGuests,
    addConference: form.addConference,
    sendUpdates: form.sendUpdates,
    version,
  };
}
