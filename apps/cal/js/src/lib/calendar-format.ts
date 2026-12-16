import {
  DAY_MS,
  MINUTE_MS,
  addDays,
  dayRange,
  eventRange,
  isSameDay,
  weekDays,
} from "@/lib/calendar-time";
import type { CalendarView, EventTiming } from "@/lib/calendar-time";

export interface EventTimeLabel {
  start: string;
  end: string;
}

export interface DateTileParts {
  month: string;
  day: string;
  weekday: string;
}

const timeFormat = new Intl.DateTimeFormat(undefined, { hour: "numeric", minute: "2-digit" });
const hourFormat = new Intl.DateTimeFormat(undefined, { hour: "numeric" });
const weekdayShortFormat = new Intl.DateTimeFormat(undefined, { weekday: "short" });
const weekdayNarrowFormat = new Intl.DateTimeFormat(undefined, { weekday: "narrow" });
const dayOfMonthFormat = new Intl.DateTimeFormat(undefined, { day: "numeric" });
const monthYearFormat = new Intl.DateTimeFormat(undefined, { month: "long", year: "numeric" });
const monthDayFormat = new Intl.DateTimeFormat(undefined, { month: "short", day: "numeric" });

function yearOptions(date: Date, today: Date): Intl.DateTimeFormatOptions {
  return date.getFullYear() === today.getFullYear() ? {} : { year: "numeric" };
}

export function formatTime(instant: Date): string {
  return timeFormat.format(instant);
}

export function formatHour(instant: Date): string {
  return hourFormat.format(instant);
}

export function formatTimeRange(start: Date, end: Date): string {
  return end.getTime() > start.getTime()
    ? timeFormat.formatRange(start, end)
    : timeFormat.format(start);
}

export function formatWeekday(day: Date, width: "short" | "narrow" = "short"): string {
  return (width === "short" ? weekdayShortFormat : weekdayNarrowFormat).format(day);
}

export function formatDayOfMonth(day: Date): string {
  return dayOfMonthFormat.format(day);
}

export function formatMonthDay(day: Date): string {
  return monthDayFormat.format(day);
}

export function formatLongDate(day: Date, today: Date = new Date()): string {
  return new Intl.DateTimeFormat(undefined, {
    weekday: "long",
    month: "long",
    day: "numeric",
    ...yearOptions(day, today),
  }).format(day);
}

export function dayHeading(day: Date, today: Date): string {
  if (isSameDay(day, today)) {
    return "Today";
  }

  if (isSameDay(day, addDays(today, 1))) {
    return "Tomorrow";
  }

  if (isSameDay(day, addDays(today, -1))) {
    return "Yesterday";
  }

  return formatLongDate(day, today);
}

export function periodTitle(
  view: CalendarView,
  date: Date,
  options?: { firstDay?: number; today?: Date },
): string {
  const firstDay = options?.firstDay ?? 0;
  const today = options?.today ?? new Date();

  if (view === "day") {
    return new Intl.DateTimeFormat(undefined, {
      weekday: "short",
      month: "short",
      day: "numeric",
      ...yearOptions(date, today),
    }).format(date);
  }

  if (view === "week") {
    const days = weekDays(date, firstDay);
    const first = days[0] ?? date;
    const last = days[6] ?? date;
    const format = new Intl.DateTimeFormat(undefined, {
      month: "short",
      day: "numeric",
      ...yearOptions(last, today),
    });

    return format.formatRange(first, last);
  }

  return monthYearFormat.format(date);
}

export function eventTimeLabel(event: EventTiming, day: Date): EventTimeLabel {
  const range = eventRange(event);
  const bounds = dayRange(day);
  const startsToday = range.start.getTime() >= bounds.start.getTime();
  const endsToday = range.end.getTime() <= bounds.end.getTime();

  if (event.allDay || (!startsToday && !endsToday)) {
    return { start: "All day", end: "" };
  }

  if (!startsToday) {
    return { start: "Until", end: formatTime(range.end) };
  }

  if (!endsToday) {
    return { start: formatTime(range.start), end: formatWeekday(range.end) };
  }

  const timed = range.end.getTime() - range.start.getTime() >= MINUTE_MS;

  return { start: formatTime(range.start), end: timed ? formatTime(range.end) : "" };
}

export function dateTileParts(event: EventTiming): DateTileParts {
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

function allDayWhen(start: Date, end: Date, today: Date): string {
  const last = new Date(Math.max(start.getTime(), end.getTime() - DAY_MS));
  const formatter = new Intl.DateTimeFormat(undefined, {
    weekday: "short",
    month: "short",
    day: "numeric",
    timeZone: "UTC",
    ...yearOptions(start, today),
  });

  return last.getTime() === start.getTime()
    ? `${formatter.format(start)} · All\u00A0day`
    : `${formatter.formatRange(start, last)} · All\u00A0day`;
}

export function eventWhenLabel(event: EventTiming, today: Date = new Date()): string {
  const start = new Date(event.start);
  const end = new Date(event.end);

  if (event.allDay) {
    return allDayWhen(start, end, today);
  }

  const formatter = new Intl.DateTimeFormat(undefined, {
    weekday: "short",
    month: "short",
    day: "numeric",
    hour: "numeric",
    minute: "2-digit",
    timeZoneName: "short",
    ...yearOptions(start, today),
  });

  return end.getTime() > start.getTime()
    ? formatter.formatRange(start, end)
    : formatter.format(start);
}
