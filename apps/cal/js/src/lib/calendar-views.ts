import {
  addDays,
  rangeQuery,
  startOfDay,
  viewRange,
  weekDays,
  weekStartDay,
} from "@/lib/calendar-time";
import type { CalendarView } from "@/lib/calendar-time";

export type { CalendarView } from "@/lib/calendar-time";

export interface CalendarViewEntry {
  view: CalendarView;
  path: string;
  label: string;
}

export const calendarViews: readonly CalendarViewEntry[] = [
  { view: "schedule", path: "/schedule", label: "Schedule" },
  { view: "day", path: "/day", label: "Day" },
  { view: "threeDay", path: "/three-day", label: "3 Day" },
  { view: "week", path: "/", label: "Week" },
  { view: "month", path: "/month", label: "Month" },
];

export const viewShortcuts: Record<CalendarView, string> = {
  schedule: "s",
  day: "d",
  threeDay: "x",
  week: "w",
  month: "m",
};

const timeGridViews = new Set<CalendarView>(["day", "threeDay", "week"]);

export function viewForPath(pathname: string): CalendarView | null {
  return calendarViews.find((entry) => entry.path === pathname)?.view ?? null;
}

export function isTimeGridPath(pathname: string): boolean {
  const view = viewForPath(pathname);

  return view !== null && timeGridViews.has(view);
}

export function preservedViewSearch(search: string): string {
  const params = new URLSearchParams(search);
  const kept = new URLSearchParams();

  for (const key of ["account"]) {
    const value = params.get(key);

    if (value !== null && value !== "") {
      kept.set(key, value);
    }
  }

  const encoded = kept.toString();

  return encoded === "" ? "" : `?${encoded}`;
}

export function viewDays(view: CalendarView, date: Date): Date[] {
  if (view === "week") {
    return weekDays(date, weekStartDay());
  }

  if (view === "threeDay") {
    return Array.from({ length: 3 }, (_item, index) => addDays(date, index));
  }

  return [startOfDay(date)];
}

export function viewQuery(view: CalendarView, date: Date): { from: string; to: string } {
  return rangeQuery(viewRange(view, date, weekStartDay()));
}
