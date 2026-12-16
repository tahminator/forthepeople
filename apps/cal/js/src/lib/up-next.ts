import { MINUTE_MS, addDays, isSameDay, startOfDay } from "@/lib/calendar-time";
import { isDeclined } from "@/lib/event-status";
import type { Event } from "@/lib/types/calendar";

const lookaheadMs = 36 * 60 * MINUTE_MS;
const soonMinutes = 60;
const weekdayFormat = new Intl.DateTimeFormat(undefined, { weekday: "long" });

export interface UpNext {
  event: Event;
  ongoing: boolean;
  label: string;
}

function minutesLabel(minutes: number): string {
  if (minutes < 60) {
    return `${minutes} min`;
  }

  const hours = Math.floor(minutes / 60);
  const rest = minutes % 60;

  return rest === 0 ? `${hours} hr` : `${hours} hr ${rest} min`;
}

function startLabel(start: Date, now: Date): string {
  const minutes = Math.max(1, Math.ceil((start.getTime() - now.getTime()) / MINUTE_MS));

  if (minutes <= soonMinutes) {
    return `In ${minutesLabel(minutes)}`;
  }

  if (isSameDay(start, now)) {
    return `In ${minutesLabel(Math.round(minutes / 15) * 15)}`;
  }

  if (isSameDay(start, addDays(startOfDay(now), 1))) {
    return "Tomorrow";
  }

  return weekdayFormat.format(start);
}

export function upNext(events: readonly Event[], now: Date): UpNext | null {
  const nowMs = now.getTime();
  const candidates = events
    .filter(
      (event) =>
        !event.allDay &&
        event.status !== "cancelled" &&
        !isDeclined(event) &&
        new Date(event.end).getTime() > nowMs &&
        new Date(event.start).getTime() < nowMs + lookaheadMs,
    )
    .toSorted((left, right) => new Date(left.start).getTime() - new Date(right.start).getTime());
  const [event] = candidates;

  if (event === undefined) {
    return null;
  }

  const start = new Date(event.start);

  if (start.getTime() <= nowMs) {
    const left = Math.max(1, Math.ceil((new Date(event.end).getTime() - nowMs) / MINUTE_MS));

    return { event, ongoing: true, label: `Now · ${minutesLabel(left)} left` };
  }

  return { event, ongoing: false, label: startLabel(start, now) };
}
