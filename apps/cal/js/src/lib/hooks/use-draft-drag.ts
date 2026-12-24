import { useRef } from "react";
import type { PointerEvent, RefObject } from "react";

import type { DateRange } from "@/lib/calendar-time";
import { anchorRange, nextRange, pointAt } from "@/lib/draft-drag-range";
import type { DraftDragHandlers, DraftDragMode, DraftDragSession } from "@/lib/draft-drag-range";
import { suppressNextClick } from "@/lib/hooks/use-event-drag";

export type { DraftDragMode } from "@/lib/draft-drag-range";

const holdMs = 250;
const touchSlop = 8;
const mouseSlop = 4;

function blockTouch(event: TouchEvent) {
  event.preventDefault();
  event.stopPropagation();
}

function startDraftSession(
  event: PointerEvent<HTMLElement>,
  grid: HTMLElement,
  setup: { mode: DraftDragMode; days: readonly Date[]; range: DateRange | null },
): DraftDragSession | null {
  const columns = [...grid.querySelectorAll<HTMLElement>(":scope > [data-day-column]")];
  const column = event.currentTarget.closest<HTMLElement>("[data-day-column]");
  const index = column === null ? -1 : columns.indexOf(column);

  if (event.button !== 0 || index === -1 || (setup.mode !== "create" && setup.range === null)) {
    return null;
  }

  const session: DraftDragSession = {
    mode: setup.mode,
    pointerId: event.pointerId,
    touch: event.pointerType === "touch",
    originX: event.clientX,
    originY: event.clientY,
    origin: { index, minutes: 0 },
    days: setup.days,
    columns,
    range: setup.range ?? { start: new Date(), end: new Date() },
    active: false,
    timer: 0,
  };

  session.origin = pointAt(session, event, index);

  return session;
}

function activate(session: DraftDragSession, handlers: DraftDragHandlers) {
  session.active = true;

  if (session.touch) {
    globalThis.addEventListener("touchmove", blockTouch, { capture: true, passive: false });
    if ("vibrate" in navigator) {
      navigator.vibrate(8);
    }
  }

  if (session.mode === "create") {
    session.range = anchorRange(session);
    handlers.onCreate(session.range.start, session.range.end);
  }
}

function passedSlop(session: DraftDragSession, event: globalThis.PointerEvent): boolean {
  const distance = Math.hypot(event.clientX - session.originX, event.clientY - session.originY);

  return distance >= (session.touch ? touchSlop : mouseSlop);
}

function runSession(session: DraftDragSession, handlers: DraftDragHandlers) {
  const onMove = (event: globalThis.PointerEvent) => {
    if (event.pointerId !== session.pointerId || (!session.active && !passedSlop(session, event))) {
      return;
    }

    if (!session.active && session.touch) {
      session.cleanup?.();

      return;
    }

    if (!session.active) {
      activate(session, handlers);
    }

    const range = nextRange(session, event);

    handlers.onChange(range.start, range.end);
  };

  const onUp = (event: globalThis.PointerEvent) => {
    if (event.pointerId !== session.pointerId) {
      return;
    }

    session.cleanup?.();

    if (session.active) {
      suppressNextClick();
    }
  };

  session.cleanup = () => {
    clearTimeout(session.timer);
    globalThis.removeEventListener("pointermove", onMove);
    globalThis.removeEventListener("pointerup", onUp);
    globalThis.removeEventListener("pointercancel", onUp);
    globalThis.removeEventListener("touchmove", blockTouch, { capture: true });
  };

  globalThis.addEventListener("pointermove", onMove);
  globalThis.addEventListener("pointerup", onUp);
  globalThis.addEventListener("pointercancel", onUp);
}

export function useDraftDrag(
  gridRef: RefObject<HTMLDivElement | null>,
  {
    days,
    draft,
    ...handlers
  }: { days: readonly Date[]; draft: DateRange | null } & DraftDragHandlers,
) {
  const session = useRef<DraftDragSession | null>(null);

  const begin = (event: PointerEvent<HTMLElement>, mode: DraftDragMode) => {
    if (!event.isPrimary) {
      return;
    }

    const grid = gridRef.current;
    const next =
      grid === null ? null : startDraftSession(event, grid, { mode, days, range: draft });

    if (next === null) {
      return;
    }

    session.current?.cleanup?.();
    session.current = next;
    runSession(next, handlers);

    if (mode !== "create") {
      event.stopPropagation();
      activate(next, handlers);
    } else if (next.touch) {
      next.timer = globalThis.setTimeout(() => {
        if (grid?.closest("[data-pinching]") === null) {
          activate(next, handlers);
        }
      }, holdMs);
    } else {
      event.preventDefault();
    }
  };

  return begin;
}

export type DraftDragBegin = ReturnType<typeof useDraftDrag>;
