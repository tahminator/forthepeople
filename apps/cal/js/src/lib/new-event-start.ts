import { HOUR_MS, isSameDay } from "@/lib/calendar-time";

const defaultStartHour = 9;

export function newEventStart(date: Date, today: Date, nowMs: number): Date {
  if (isSameDay(date, today)) {
    return new Date(Math.ceil(nowMs / HOUR_MS) * HOUR_MS);
  }

  return new Date(date.getFullYear(), date.getMonth(), date.getDate(), defaultStartHour);
}
