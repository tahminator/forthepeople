import { isSameDay } from "@/lib/calendar-time";

const defaultStartHour = 9;

export function newEventPath(date: Date, today: Date): string {
  if (isSameDay(date, today)) {
    return "/compose/new";
  }

  const start = new Date(date.getFullYear(), date.getMonth(), date.getDate(), defaultStartHour);

  return `/compose/new?start=${encodeURIComponent(start.toISOString())}`;
}
