import { MINUTE_MS, dayRange, rangeMinutes } from "@/lib/calendar-time";
import type { DateRange } from "@/lib/calendar-time";

export type DraftDragMode = "start" | "end" | "move" | "create";

const snapMinutes = 15;
const snapMs = snapMinutes * MINUTE_MS;

export interface GridPoint {
  index: number;
  minutes: number;
}

export interface DraftDragSession {
  mode: DraftDragMode;
  pointerId: number;
  touch: boolean;
  originX: number;
  originY: number;
  origin: GridPoint;
  days: readonly Date[];
  columns: HTMLElement[];
  range: DateRange;
  active: boolean;
  timer: number;
  cleanup?: () => void;
}

export interface DraftDragHandlers {
  onCreate: (start: Date, end: Date) => void;
  onChange: (start: Date, end: Date) => void;
}

function clamp(value: number, min: number, max: number): number {
  return Math.min(Math.max(value, min), max);
}

function snapRound(minutes: number): number {
  return Math.round(minutes / snapMinutes) * snapMinutes;
}

function columnIndexAt(columns: readonly HTMLElement[], clientX: number): number {
  const index = columns.findIndex((column) => clientX < column.getBoundingClientRect().right);

  return index === -1 ? columns.length - 1 : index;
}

export function pointAt(
  session: DraftDragSession,
  event: { clientX: number; clientY: number },
  index?: number,
): GridPoint {
  const column = index ?? columnIndexAt(session.columns, event.clientX);
  const rect = session.columns[column]?.getBoundingClientRect();
  const day = session.days[column];

  if (rect === undefined || day === undefined || rect.height === 0) {
    return session.origin;
  }

  const total = rangeMinutes(dayRange(day));

  return {
    index: column,
    minutes: clamp(((event.clientY - rect.top) / rect.height) * total, 0, total),
  };
}

function dayBounds(session: DraftDragSession, index: number): DateRange {
  return dayRange(session.days[index] ?? session.range.start);
}

function shifted(date: Date, days: number, minutes: number): Date {
  return new Date(
    date.getFullYear(),
    date.getMonth(),
    date.getDate() + days,
    date.getHours(),
    date.getMinutes() + minutes,
  );
}

function createRange(session: DraftDragSession, point: GridPoint): DateRange {
  const bounds = dayBounds(session, session.origin.index);
  const anchor = session.range.start.getTime();
  const current = bounds.start.getTime() + snapRound(point.minutes) * MINUTE_MS;

  if (current <= anchor) {
    return { start: new Date(current), end: new Date(anchor + snapMs) };
  }

  return {
    start: new Date(anchor),
    end: new Date(Math.min(Math.max(current, anchor + snapMs), bounds.end.getTime())),
  };
}

function moveRange(session: DraftDragSession, point: GridPoint): DateRange {
  const { range } = session;
  const length = range.end.getTime() - range.start.getTime();
  const bounds = dayBounds(session, point.index);
  const delta = snapRound(point.minutes - session.origin.minutes);
  const target = shifted(range.start, point.index - session.origin.index, delta).getTime();
  const start = clamp(target, bounds.start.getTime(), bounds.end.getTime() - length);

  return { start: new Date(start), end: new Date(start + length) };
}

function resizeRange(session: DraftDragSession, point: GridPoint): DateRange {
  const { range } = session;
  const bounds = dayBounds(session, session.origin.index);
  const delta = snapRound(point.minutes - session.origin.minutes) * MINUTE_MS;
  const start = range.start.getTime();
  const end = range.end.getTime();

  if (session.mode === "start") {
    return {
      start: new Date(clamp(start + delta, bounds.start.getTime(), end - snapMs)),
      end: range.end,
    };
  }

  return {
    start: range.start,
    end: new Date(clamp(end + delta, start + snapMs, bounds.end.getTime())),
  };
}

export function nextRange(
  session: DraftDragSession,
  event: { clientX: number; clientY: number },
): DateRange {
  if (session.mode === "move") {
    return moveRange(session, pointAt(session, event));
  }

  const point = pointAt(session, event, session.origin.index);

  return session.mode === "create" ? createRange(session, point) : resizeRange(session, point);
}

export function anchorRange(session: DraftDragSession): DateRange {
  const bounds = dayBounds(session, session.origin.index);
  const minutes = Math.min(
    Math.floor(session.origin.minutes / snapMinutes) * snapMinutes,
    rangeMinutes(bounds) - snapMinutes,
  );
  const start = bounds.start.getTime() + minutes * MINUTE_MS;

  return { start: new Date(start), end: new Date(start + snapMs) };
}
