import type { Event } from "@/lib/types/calendar";

export type CalendarView = "schedule" | "day" | "threeDay" | "week" | "month";

export interface DateRange {
  start: Date;
  end: Date;
}

export interface DayGroup<Item> {
  day: Date;
  events: Item[];
}

export type EventTiming = Pick<Event, "start" | "end" | "allDay">;

export const SCHEDULE_PAGE_DAYS = 14;

export const MINUTE_MS = 60_000;
export const HOUR_MS = 60 * MINUTE_MS;
export const DAY_MS = 24 * HOUR_MS;

const sunday = 0;
const datePattern = /^(?<year>\d{4})-(?<month>\d{2})-(?<day>\d{2})$/u;

export function startOfDay(date: Date): Date {
  return new Date(date.getFullYear(), date.getMonth(), date.getDate());
}

export function addDays(date: Date, days: number): Date {
  return new Date(date.getFullYear(), date.getMonth(), date.getDate() + days);
}

export function startOfMonth(date: Date): Date {
  return new Date(date.getFullYear(), date.getMonth(), 1);
}

export function addMonths(date: Date, months: number): Date {
  const first = new Date(date.getFullYear(), date.getMonth() + months, 1);
  const lastDay = new Date(first.getFullYear(), first.getMonth() + 1, 0).getDate();

  return new Date(first.getFullYear(), first.getMonth(), Math.min(date.getDate(), lastDay));
}

export function isSameDay(left: Date, right: Date): boolean {
  return (
    left.getFullYear() === right.getFullYear() &&
    left.getMonth() === right.getMonth() &&
    left.getDate() === right.getDate()
  );
}

export function isSameMonth(left: Date, right: Date): boolean {
  return left.getFullYear() === right.getFullYear() && left.getMonth() === right.getMonth();
}

export function dayRange(day: Date): DateRange {
  return { start: startOfDay(day), end: addDays(day, 1) };
}

export function rangeMinutes(range: DateRange): number {
  return (range.end.getTime() - range.start.getTime()) / MINUTE_MS;
}

export function overlaps(left: DateRange, right: DateRange): boolean {
  return left.start.getTime() < right.end.getTime() && left.end.getTime() > right.start.getTime();
}

export function rangeContains(range: DateRange, instant: Date): boolean {
  const time = instant.getTime();

  return time >= range.start.getTime() && time < range.end.getTime();
}

export function rangeQuery(range: DateRange): { from: string; to: string } {
  return { from: range.start.toISOString(), to: range.end.toISOString() };
}

function pad(value: number, length = 2): string {
  return String(value).padStart(length, "0");
}

export function formatDateParam(date: Date): string {
  return `${pad(date.getFullYear(), 4)}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}`;
}

export function parseDateParam(value: string | null): Date | null {
  const groups = value === null ? undefined : datePattern.exec(value)?.groups;

  if (groups === undefined) {
    return null;
  }

  const year = Number(groups["year"]);
  const month = Number(groups["month"]) - 1;
  const day = Number(groups["day"]);
  const date = new Date(2000, 0, 1);

  date.setFullYear(year, month, day);

  return date.getFullYear() === year && date.getMonth() === month && date.getDate() === day
    ? date
    : null;
}

function readFirstDay(value: unknown): number | undefined {
  if (typeof value !== "object" || value === null) {
    return undefined;
  }

  const day: unknown = Reflect.get(value, "firstDay");

  return typeof day === "number" ? day % 7 : undefined;
}

export function weekStartDay(locale?: string): number {
  try {
    const resolved = new Intl.Locale(locale ?? new Intl.DateTimeFormat().resolvedOptions().locale);
    const getWeekInfo: unknown = Reflect.get(resolved, "getWeekInfo");

    if (typeof getWeekInfo === "function") {
      return readFirstDay(getWeekInfo.call(resolved)) ?? sunday;
    }

    return readFirstDay(Reflect.get(resolved, "weekInfo")) ?? sunday;
  } catch {
    return sunday;
  }
}

export function startOfWeek(date: Date, firstDay: number): Date {
  return addDays(date, -((date.getDay() - firstDay + 7) % 7));
}

export function weekDays(date: Date, firstDay: number): Date[] {
  const start = startOfWeek(date, firstDay);

  return Array.from({ length: 7 }, (_item, index) => addDays(start, index));
}

export function monthGrid(date: Date, firstDay: number): Date[][] {
  const start = startOfWeek(startOfMonth(date), firstDay);

  return Array.from({ length: 6 }, (_week, week) =>
    Array.from({ length: 7 }, (_day, day) => addDays(start, week * 7 + day)),
  );
}

export function schedulePageRange(from: Date, page: number): DateRange {
  const start = addDays(from, page * SCHEDULE_PAGE_DAYS);

  return { start, end: addDays(start, SCHEDULE_PAGE_DAYS) };
}

export function viewRange(view: CalendarView, date: Date, firstDay: number): DateRange {
  if (view === "day") {
    return dayRange(date);
  }

  if (view === "threeDay") {
    const start = startOfDay(date);

    return { start, end: addDays(start, 3) };
  }

  if (view === "week") {
    const start = startOfWeek(date, firstDay);

    return { start, end: addDays(start, 7) };
  }

  if (view === "month") {
    const start = startOfWeek(startOfMonth(date), firstDay);

    return { start, end: addDays(start, 42) };
  }

  return schedulePageRange(date, 0);
}

export function shiftDate(view: CalendarView, date: Date, step: number): Date {
  if (view === "day") {
    return addDays(date, step);
  }

  if (view === "threeDay") {
    return addDays(date, step * 3);
  }

  if (view === "week") {
    return addDays(date, step * 7);
  }

  if (view === "month") {
    return addMonths(date, step);
  }

  return addDays(date, step * SCHEDULE_PAGE_DAYS);
}

function utcDateAsLocal(value: string): Date {
  const date = new Date(value);

  return new Date(date.getUTCFullYear(), date.getUTCMonth(), date.getUTCDate());
}

export function eventRange(event: EventTiming): DateRange {
  if (event.allDay) {
    const start = utcDateAsLocal(event.start);
    const end = utcDateAsLocal(event.end);

    return { start, end: end.getTime() > start.getTime() ? end : addDays(start, 1) };
  }

  const start = new Date(event.start);
  const end = new Date(event.end);

  return { start, end: end.getTime() > start.getTime() ? end : new Date(start.getTime() + 1) };
}

export function compareEvents(left: EventTiming, right: EventTiming): number {
  if (left.allDay !== right.allDay) {
    return left.allDay ? -1 : 1;
  }

  const leftRange = eventRange(left);
  const rightRange = eventRange(right);

  return (
    leftRange.start.getTime() - rightRange.start.getTime() ||
    rightRange.end.getTime() - leftRange.end.getTime()
  );
}

export function eventsInRange<Item extends EventTiming>(
  events: readonly Item[],
  range: DateRange,
): Item[] {
  return events.filter((event) => overlaps(eventRange(event), range)).toSorted(compareEvents);
}

export function eventsForDay<Item extends EventTiming>(events: readonly Item[], day: Date): Item[] {
  return eventsInRange(events, dayRange(day));
}

export function scheduleDays<Item extends EventTiming>(
  events: readonly Item[],
  range: DateRange,
  keepDay: (day: Date) => boolean,
): DayGroup<Item>[] {
  const groups: DayGroup<Item>[] = [];

  for (let day = startOfDay(range.start); day < range.end; day = addDays(day, 1)) {
    const dayEvents = eventsForDay(events, day);

    if (dayEvents.length > 0 || keepDay(day)) {
      groups.push({ day, events: dayEvents });
    }
  }

  return groups;
}

export function minutesIntoDay(instant: Date, day: Date): number {
  const range = dayRange(day);
  const minutes = (instant.getTime() - range.start.getTime()) / MINUTE_MS;

  return Math.min(Math.max(minutes, 0), rangeMinutes(range));
}

export function hourMarks(day: Date): Date[] {
  const range = dayRange(day);
  const hours = Math.round((range.end.getTime() - range.start.getTime()) / HOUR_MS);

  return Array.from(
    { length: hours },
    (_item, hour) => new Date(range.start.getTime() + hour * HOUR_MS),
  );
}

export function slotStart(day: Date, fraction: number, stepMinutes = 30): Date {
  const range = dayRange(day);
  const total = rangeMinutes(range);
  const clamped = Math.min(Math.max(fraction, 0), 1);
  const minutes = Math.min(
    Math.floor((clamped * total) / stepMinutes) * stepMinutes,
    total - stepMinutes,
  );

  return new Date(range.start.getTime() + minutes * MINUTE_MS);
}
