import { formatTime } from "@/lib/calendar-format";
import { HOUR_MS } from "@/lib/calendar-time";
import { useTrip } from "@/lib/queries/travel";
import { isOnlineEvent, isPhysicalPlace, placeParts, tripPlan } from "@/lib/travel-format";
import type { Trip } from "@/lib/types/api";
import type { Event } from "@/lib/types/calendar";

const leaveWindowMs = 4 * HOUR_MS;

function placeLine(event: Event, trip: Trip | undefined, now: Date): string {
  const place = isPhysicalPlace(event.location)
    ? placeParts(event.location).name
    : event.location.trim();

  if (trip?.status !== "ready" || trip.leaveAt === undefined) {
    return place;
  }

  const leaveAt = new Date(trip.leaveAt);

  return `${leaveAt <= now ? "Leave now" : `Leave by ${formatTime(leaveAt)}`} · ${place}`;
}

export function useUpNextPlace(event: Event, now: Date) {
  const leavingSoon =
    tripPlan(event, now) === "plan" &&
    !isOnlineEvent(event) &&
    Date.parse(event.start) - now.getTime() <= leaveWindowMs;
  const trip = useTrip(event.id, leavingSoon).data;

  return { trip, line: placeLine(event, trip, now) };
}
