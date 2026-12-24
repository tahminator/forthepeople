import { useRef } from "react";
import type { MouseEvent, PointerEvent } from "react";

import { formatTimeRange } from "@/lib/calendar-format";

const holdMs = 320;
const touchSlop = 8;
const mouseSlop = 4;
const snapMinutes = 15;

interface DragSession {
  element: HTMLElement;
  pointerId: number;
  originX: number;
  originY: number;
  columns: HTMLElement[];
  originIndex: number;
  pxPerMinute: number;
  start: Date;
  end: Date;
  active: boolean;
  timer: number;
  dayDelta: number;
  minuteDelta: number;
}

export interface DragTarget {
  start: Date;
  end: Date;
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

function blockTouchScroll(event: TouchEvent) {
  event.preventDefault();
}

function stopClick(event: globalThis.MouseEvent) {
  event.stopPropagation();
  event.preventDefault();
}

export function suppressNextClick() {
  const stop = stopClick;

  globalThis.addEventListener("click", stop, { capture: true, once: true });
  globalThis.setTimeout(() => {
    globalThis.removeEventListener("click", stop, { capture: true });
  }, 400);
}

function columnIndexAt(session: DragSession, clientX: number): number {
  const index = session.columns.findIndex((column) => {
    const rect = column.getBoundingClientRect();

    return clientX >= rect.left && clientX < rect.right;
  });

  return index === -1 ? session.originIndex + session.dayDelta : index;
}

function render(session: DragSession) {
  const origin = session.columns[session.originIndex];
  const target = session.columns[session.originIndex + session.dayDelta];
  const dx =
    origin === undefined || target === undefined
      ? 0
      : target.getBoundingClientRect().left - origin.getBoundingClientRect().left;
  const dy = session.minuteDelta * session.pxPerMinute;
  const start = shifted(session.start, session.dayDelta, session.minuteDelta);
  const end = shifted(session.end, session.dayDelta, session.minuteDelta);

  session.element.style.transform = `translate(${dx}px, ${dy}px)`;
  session.element.dataset["dragTime"] = formatTimeRange(start, end);
}

function activate(session: DragSession) {
  session.active = true;
  session.element.dataset["dragging"] = "";
  session.element.setPointerCapture(session.pointerId);
  globalThis.addEventListener("touchmove", blockTouchScroll, { passive: false });
  if ("vibrate" in navigator) {
    navigator.vibrate(8);
  }
  render(session);
}

function finish(session: DragSession) {
  clearTimeout(session.timer);
  globalThis.removeEventListener("touchmove", blockTouchScroll);
  session.element.style.transform = "";
  delete session.element.dataset["dragging"];
  delete session.element.dataset["dragTime"];
}

function startSession(event: PointerEvent<HTMLElement>, range: DragTarget): DragSession | null {
  const element = event.currentTarget;
  const column = element.closest<HTMLElement>("[data-day-column]");
  const grid = column?.parentElement;

  if (column === null || grid === null || grid === undefined || event.button !== 0) {
    return null;
  }

  const columns = [...grid.querySelectorAll<HTMLElement>(":scope > [data-day-column]")];
  const next: DragSession = {
    element,
    pointerId: event.pointerId,
    originX: event.clientX,
    originY: event.clientY,
    columns,
    originIndex: columns.indexOf(column),
    pxPerMinute: column.getBoundingClientRect().height / (24 * 60),
    start: range.start,
    end: range.end,
    active: false,
    timer: 0,
    dayDelta: 0,
    minuteDelta: 0,
  };

  if (event.pointerType === "touch") {
    next.timer = globalThis.setTimeout(() => {
      if (element.closest("[data-pinching]") === null) {
        activate(next);
      }
    }, holdMs);
  }

  return next;
}

function moveSession(current: DragSession, event: PointerEvent<HTMLElement>): boolean {
  const dx = event.clientX - current.originX;
  const dy = event.clientY - current.originY;

  if (!current.active) {
    const slop = event.pointerType === "touch" ? touchSlop : mouseSlop;

    if (Math.hypot(dx, dy) < slop) {
      return true;
    }

    if (event.pointerType === "touch") {
      clearTimeout(current.timer);

      return false;
    }

    activate(current);
  }

  current.minuteDelta = Math.round(dy / current.pxPerMinute / snapMinutes) * snapMinutes;
  current.dayDelta = columnIndexAt(current, event.clientX) - current.originIndex;
  render(current);

  return true;
}

function dropTarget(current: DragSession): DragTarget | null {
  if (current.dayDelta === 0 && current.minuteDelta === 0) {
    return null;
  }

  const start = shifted(current.start, current.dayDelta, current.minuteDelta);

  return {
    start,
    end: new Date(start.getTime() + (current.end.getTime() - current.start.getTime())),
  };
}

export function useEventDrag(
  range: DragTarget,
  onDrop: ((target: DragTarget) => void) | undefined,
) {
  const session = useRef<DragSession | null>(null);

  if (onDrop === undefined) {
    return {};
  }

  const onPointerDown = (event: PointerEvent<HTMLElement>) => {
    if (!event.isPrimary) {
      return;
    }

    if (event.button !== 0) {
      session.current = null;

      return;
    }

    session.current = startSession(event, range);
  };

  const onPointerMove = (event: PointerEvent<HTMLElement>) => {
    const { current } = session;

    if (current !== null && !moveSession(current, event)) {
      session.current = null;
    }
  };

  const onPointerUp = () => {
    const { current } = session;

    session.current = null;

    if (current === null) {
      return;
    }

    finish(current);

    if (!current.active) {
      return;
    }

    suppressNextClick();

    const target = dropTarget(current);

    if (target !== null) {
      onDrop(target);
    }
  };

  return {
    onPointerDown,
    onPointerMove,
    onPointerUp,
    onPointerCancel: onPointerUp,
    onContextMenu: (event: MouseEvent<HTMLElement>) => {
      event.preventDefault();
    },
  };
}
