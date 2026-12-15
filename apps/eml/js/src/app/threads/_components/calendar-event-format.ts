import type { Address, AttendeeStatus, CalendarAttendee, CalendarEvent } from "@/lib/types/api";

export type EventKind = "cancelled" | "updated" | "reply" | "invitation" | "event";

export interface DateTileParts {
  month: string;
  day: string;
  weekday: string;
}

export interface Guest extends Omit<CalendarAttendee, "status"> {
  status: AttendeeStatus | null;
  organizer: boolean;
}

export interface GuestSummary {
  total: string;
  breakdown: string;
}

const dayMs = 86_400_000;
const updatedSubject = /^updated (?:invitation|event)/iu;
const googleBoilerplate = /^-::~[:~]+/mu;
const markup = /<[a-z!/][^>]*>/iu;
const lineBreakTags = /<br\s*\/?>|<\/(?:p|div|li)>/giu;
const extraBlankLines = /\n{3,}/gu;
const statusOrder: AttendeeStatus[] = ["accepted", "tentative", "declined", "needs-action"];
const statusWords: Record<AttendeeStatus, string> = {
  accepted: "yes",
  tentative: "maybe",
  declined: "no",
  "needs-action": "awaiting",
};

export function eventKind(event: CalendarEvent, subject: string): EventKind {
  if (event.status === "CANCELLED" || event.method === "CANCEL") {
    return "cancelled";
  }

  if (event.method === "REPLY") {
    return "reply";
  }

  if (updatedSubject.test(subject.trim())) {
    return "updated";
  }

  return event.method === "REQUEST" ? "invitation" : "event";
}

function yearOptions(date: Date): Intl.DateTimeFormatOptions {
  return date.getFullYear() === new Date().getFullYear() ? {} : { year: "numeric" };
}

export function dateTile(event: CalendarEvent): DateTileParts {
  const start = new Date(event.start);
  const zone: Intl.DateTimeFormatOptions = event.allDay ? { timeZone: "UTC" } : {};
  const part = (options: Intl.DateTimeFormatOptions) =>
    new Intl.DateTimeFormat(undefined, { ...options, ...zone }).format(start);

  return {
    month: part({ month: "short" }),
    day: part({ day: "numeric" }),
    weekday: part({ weekday: "short" }),
  };
}

function allDayWhen(start: Date, end: Date): string {
  const last = new Date(Math.max(start.getTime(), end.getTime() - dayMs));
  const formatter = new Intl.DateTimeFormat(undefined, {
    weekday: "short",
    month: "short",
    day: "numeric",
    timeZone: "UTC",
    ...yearOptions(start),
  });

  return last.getTime() === start.getTime()
    ? `${formatter.format(start)} · All\u00A0day`
    : `${formatter.formatRange(start, last)} · All\u00A0day`;
}

export function eventWhen(event: CalendarEvent): string {
  const start = new Date(event.start);
  const end = new Date(event.end);

  if (event.allDay) {
    return allDayWhen(start, end);
  }

  const formatter = new Intl.DateTimeFormat(undefined, {
    weekday: "short",
    month: "short",
    day: "numeric",
    hour: "numeric",
    minute: "2-digit",
    timeZoneName: "short",
    ...yearOptions(start),
  });

  return end.getTime() > start.getTime()
    ? formatter.formatRange(start, end)
    : formatter.format(start);
}

export function safeHttpUrl(raw: string): URL | null {
  const trimmed = raw.trim();

  if (!URL.canParse(trimmed)) {
    return null;
  }

  const url = new URL(trimmed);

  return url.protocol === "https:" || url.protocol === "http:" ? url : null;
}

export function mapsHref(location: string): string {
  return `https://www.google.com/maps/search/?api=1&query=${encodeURIComponent(location)}`;
}

function plainText(text: string): string {
  if (!markup.test(text)) {
    return text;
  }

  const doc = new DOMParser().parseFromString(text.replaceAll(lineBreakTags, "\n"), "text/html");

  return doc.body.textContent;
}

export function descriptionPreview(description: string): string {
  const [head = ""] = description.split(googleBoilerplate);

  return plainText(head).replaceAll(extraBlankLines, "\n\n").trim();
}

function guestKey(guest: Address): string {
  return guest.email === "" ? guest.name : guest.email.toLowerCase();
}

export function eventGuests(event: CalendarEvent): Guest[] {
  const organizerKey = event.organizer === undefined ? "" : guestKey(event.organizer);
  const guests = new Map<string, Guest>();

  if (event.organizer !== undefined) {
    guests.set(organizerKey, {
      ...event.organizer,
      status: null,
      optional: false,
      organizer: true,
    });
  }

  for (const attendee of event.attendees) {
    const key = guestKey(attendee);
    const organizer = key === organizerKey;

    guests.set(key, { ...attendee, organizer, optional: attendee.optional && !organizer });
  }

  return [...guests.values()];
}

export function guestSummary(guests: Guest[]): GuestSummary {
  const breakdown = statusOrder
    .map((status) => ({ status, count: guests.filter((guest) => guest.status === status).length }))
    .filter((entry) => entry.count > 0)
    .map((entry) => `${entry.count} ${statusWords[entry.status]}`)
    .join(", ");

  return { total: `${guests.length} ${guests.length === 1 ? "guest" : "guests"}`, breakdown };
}

export function guestInitial(guest: Guest): string {
  const label = guest.name === "" ? guest.email : guest.name;

  return (label.trim().at(0) ?? "?").toUpperCase();
}
