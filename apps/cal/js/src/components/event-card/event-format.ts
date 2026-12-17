import { dateTileParts, eventWhenLabel } from "@/lib/calendar-format";
import type { Address, AttendeeStatus, Event } from "@/lib/types/calendar";

export type { DateTileParts } from "@/lib/calendar-format";

export interface CardGuest {
  name: string;
  email: string;
  status: AttendeeStatus | null;
  optional: boolean;
  organizer: boolean;
  comment: string;
}

export interface GuestSummary {
  total: string;
  breakdown: string;
}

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

export function dateTile(event: Pick<Event, "start" | "end" | "allDay">) {
  return dateTileParts(event);
}

export function eventWhen(event: Pick<Event, "start" | "end" | "allDay">): string {
  return eventWhenLabel(event);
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

export function eventGuests(event: Pick<Event, "organizer" | "attendees">): CardGuest[] {
  const organizerKey = event.organizer === undefined ? "" : guestKey(event.organizer);
  const guests = new Map<string, CardGuest>();

  if (event.organizer !== undefined) {
    guests.set(organizerKey, {
      name: event.organizer.name,
      email: event.organizer.email,
      status: null,
      optional: false,
      organizer: true,
      comment: "",
    });
  }

  for (const attendee of event.attendees) {
    const key = guestKey(attendee);
    const organizer = key === organizerKey || attendee.organizer;

    guests.set(key, {
      name: attendee.name,
      email: attendee.email,
      status: attendee.status,
      optional: attendee.optional && !organizer,
      organizer,
      comment: attendee.comment ?? "",
    });
  }

  return [...guests.values()];
}

export function guestSummary(guests: readonly CardGuest[]): GuestSummary {
  const breakdown = statusOrder
    .map((status) => ({ status, count: guests.filter((guest) => guest.status === status).length }))
    .filter((entry) => entry.count > 0)
    .map((entry) => `${entry.count} ${statusWords[entry.status]}`)
    .join(", ");

  return { total: `${guests.length} ${guests.length === 1 ? "guest" : "guests"}`, breakdown };
}

export function guestInitial(guest: Pick<CardGuest, "name" | "email">): string {
  const label = guest.name === "" ? guest.email : guest.name;

  return (label.trim().at(0) ?? "?").toUpperCase();
}
