import { useRef } from "react";
import type { PointerEvent } from "react";

import { minutesToOffset } from "@/lib/calendar-layout";

type DragMode = "start" | "end" | "move";

interface DragState {
  mode: DragMode;
  originY: number;
  start: number;
  end: number;
  pxPerMinute: number;
}

const snapMinutes = 15;

function isDragMode(value: string | undefined): value is DragMode {
  return value === "start" || value === "end" || value === "move";
}

function snap(minutes: number): number {
  return Math.round(minutes / snapMinutes) * snapMinutes;
}

function nextRange(drag: DragState, delta: number, total: number): { start: number; end: number } {
  if (drag.mode === "start") {
    return {
      start: Math.min(Math.max(drag.start + delta, 0), drag.end - snapMinutes),
      end: drag.end,
    };
  }

  if (drag.mode === "end") {
    return {
      start: drag.start,
      end: Math.max(Math.min(drag.end + delta, total), drag.start + snapMinutes),
    };
  }

  const length = drag.end - drag.start;
  const start = Math.min(Math.max(drag.start + delta, 0), total - length);

  return { start, end: start + length };
}

export function DraftBlock({
  start,
  end,
  total,
  onChange,
}: {
  start: number;
  end: number;
  total: number;
  onChange: (start: number, end: number) => void;
}) {
  const drag = useRef<DragState | null>(null);

  const begin = (event: PointerEvent<HTMLElement>) => {
    const column = event.currentTarget.closest("[data-day-column]");
    const { dragMode } = event.currentTarget.dataset;

    if (!(column instanceof HTMLElement) || !isDragMode(dragMode)) {
      return;
    }

    event.stopPropagation();
    event.currentTarget.setPointerCapture(event.pointerId);
    drag.current = {
      mode: dragMode,
      originY: event.clientY,
      start,
      end,
      pxPerMinute: column.getBoundingClientRect().height / total,
    };
  };

  const move = (event: PointerEvent<HTMLElement>) => {
    const { current } = drag;

    if (current === null) {
      return;
    }

    const range = nextRange(
      current,
      snap((event.clientY - current.originY) / current.pxPerMinute),
      total,
    );

    if (range.start !== start || range.end !== end) {
      onChange(range.start, range.end);
    }
  };

  const release = () => {
    drag.current = null;
  };

  const handlers = {
    onPointerDown: begin,
    onPointerMove: move,
    onPointerUp: release,
    onPointerCancel: release,
  };

  return (
    <div
      className="absolute inset-x-0 z-2 px-0.5"
      style={{ top: minutesToOffset(start), height: minutesToOffset(end - start) }}
    >
      <div
        {...handlers}
        data-drag-mode="move"
        className="h-full touch-none rounded-lg border-2 border-primary bg-primary/12"
      />
      <span
        {...handlers}
        role="presentation"
        data-drag-mode="start"
        className="absolute -top-3 left-0 flex size-6 touch-none items-center justify-center"
      >
        <span className="size-3.5 rounded-full border-2 border-primary bg-background" />
      </span>
      <span
        {...handlers}
        role="presentation"
        data-drag-mode="end"
        className="absolute right-0 -bottom-3 flex size-6 touch-none items-center justify-center"
      >
        <span className="size-3.5 rounded-full border-2 border-primary bg-background" />
      </span>
    </div>
  );
}
