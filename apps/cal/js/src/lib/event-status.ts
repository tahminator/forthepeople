import type { Event } from "@/lib/types/calendar";

export type EventKind = "cancelled" | "invitation" | "going" | "maybe" | "declined" | "event";

type EventResponse = Pick<Event, "status" | "selfStatus" | "attendees">;

export function isSelfOrganizer(event: Pick<Event, "attendees">): boolean {
  return event.attendees.some((attendee) => attendee.self && attendee.organizer);
}

export function eventKind(event: EventResponse): EventKind {
  if (event.status === "cancelled") {
    return "cancelled";
  }

  if (event.selfStatus === "needs-action") {
    return isSelfOrganizer(event) ? "event" : "invitation";
  }

  if (event.selfStatus === "accepted") {
    return "going";
  }

  if (event.selfStatus === "tentative") {
    return "maybe";
  }

  if (event.selfStatus === "declined") {
    return "declined";
  }

  return "event";
}

export function isInvitation(event: EventResponse): boolean {
  return eventKind(event) === "invitation";
}

export function isDeclined(event: EventResponse): boolean {
  return event.selfStatus === "declined";
}
