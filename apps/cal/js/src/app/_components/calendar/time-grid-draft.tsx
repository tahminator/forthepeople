import type { PointerEvent } from "react";

import { minutesToOffset } from "@/lib/calendar-layout";
import type { DraftDragBegin, DraftDragMode } from "@/lib/hooks/use-draft-drag";

function handlersFor(mode: DraftDragMode, onDragStart: DraftDragBegin) {
  return {
    "data-drag-mode": mode,
    onPointerDown: (event: PointerEvent<HTMLElement>) => {
      onDragStart(event, mode);
    },
  };
}

export function DraftBlock({
  start,
  end,
  onDragStart,
}: {
  start: number;
  end: number;
  onDragStart: DraftDragBegin;
}) {
  return (
    <div
      className="absolute inset-x-0 z-2 px-0.5"
      style={{ top: minutesToOffset(start), height: minutesToOffset(end - start) }}
    >
      <div
        {...handlersFor("move", onDragStart)}
        className="h-full touch-none rounded-lg border-2 border-primary bg-primary/12 select-none"
      />
      <span
        {...handlersFor("start", onDragStart)}
        role="presentation"
        className="absolute -top-3 left-0 flex size-6 touch-none items-center justify-center"
      >
        <span className="size-3.5 rounded-full border-2 border-primary bg-background" />
      </span>
      <span
        {...handlersFor("end", onDragStart)}
        role="presentation"
        className="absolute right-0 -bottom-3 flex size-6 touch-none items-center justify-center"
      >
        <span className="size-3.5 rounded-full border-2 border-primary bg-background" />
      </span>
    </div>
  );
}
