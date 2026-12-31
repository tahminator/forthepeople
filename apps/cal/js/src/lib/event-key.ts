import type { Event } from "@/lib/types/calendar";

export function eventKey(event: Pick<Event, "id" | "externalId">): string {
  return event.id === "" ? event.externalId : event.id;
}
