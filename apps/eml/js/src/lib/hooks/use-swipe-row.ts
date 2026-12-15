import { useRef } from "react";
import type { RefObject, TouchEvent, TransitionEvent } from "react";

const lockDistance = 10;
const commitRatio = 0.35;
const overscrollResistance = 6;
const settle = "transform 220ms cubic-bezier(0.2, 0.8, 0.2, 1)";

export type SwipeDirection = "right" | "left";

interface Drag {
  startX: number;
  startY: number;
  active: boolean;
  offset: number;
}

interface SwipeActions {
  onRight: (() => void) | undefined;
  onLeft: (() => void) | undefined;
}

function prefersReducedMotion(): boolean {
  return globalThis.matchMedia("(prefers-reduced-motion: reduce)").matches;
}

function directionOf(offset: number): SwipeDirection | "" {
  if (offset === 0) {
    return "";
  }

  return offset > 0 ? "right" : "left";
}

interface Elements {
  row: HTMLElement | null;
  frame: HTMLElement | null;
}

function place({ row, frame }: Elements, offset: number, animate: boolean) {
  if (row === null || frame === null) {
    return;
  }

  row.style.transition = animate ? settle : "none";
  row.style.transform = offset === 0 ? "" : `translateX(${offset}px)`;
  frame.dataset["swipe"] = directionOf(offset);
}

function startDrag(event: TouchEvent<HTMLElement>): Drag | null {
  const touch = event.touches.item(0);

  return event.touches.length === 1
    ? { startX: touch.clientX, startY: touch.clientY, active: false, offset: 0 }
    : null;
}

function moveDrag(current: Drag, touch: { clientX: number; clientY: number }): Drag | null {
  const dx = touch.clientX - current.startX;
  const dy = touch.clientY - current.startY;

  if (current.active) {
    return { ...current, offset: dx };
  }

  if (Math.abs(dy) > Math.abs(dx) && Math.abs(dy) > lockDistance) {
    return null;
  }

  return { ...current, active: Math.abs(dx) > lockDistance };
}

export function useSwipeRow({ onRight, onLeft }: SwipeActions) {
  const rowRef: RefObject<HTMLDivElement | null> = useRef(null);
  const frameRef: RefObject<HTMLLIElement | null> = useRef(null);
  const drag = useRef<Drag | null>(null);
  const committed = useRef<SwipeDirection | null>(null);

  const allowed = (direction: SwipeDirection) =>
    (direction === "right" ? onRight : onLeft) !== undefined;

  const move = (offset: number, animate: boolean) => {
    place({ row: rowRef.current, frame: frameRef.current }, offset, animate);
  };

  const finish = (direction: SwipeDirection) => {
    committed.current = null;
    move(0, false);
    (direction === "right" ? onRight : onLeft)?.();
  };

  const commit = (direction: SwipeDirection, width: number) => {
    if (prefersReducedMotion()) {
      finish(direction);

      return;
    }

    committed.current = direction;
    move(direction === "right" ? width : -width, true);
  };

  const onTouchStart = (event: TouchEvent<HTMLElement>) => {
    drag.current = committed.current === null ? startDrag(event) : null;
  };

  const onTouchMove = (event: TouchEvent<HTMLElement>) => {
    const { current } = drag;

    if (current === null) {
      return;
    }

    const next = moveDrag(current, event.touches.item(0));

    drag.current = next;

    if (next?.active === true) {
      const direction = next.offset > 0 ? "right" : "left";

      move(allowed(direction) ? next.offset : next.offset / overscrollResistance, false);
    }
  };

  const onTouchEnd = () => {
    const { current } = drag;
    const width = rowRef.current?.offsetWidth ?? 0;

    drag.current = null;

    if (current?.active !== true) {
      return;
    }

    const direction = current.offset > 0 ? "right" : "left";

    if (allowed(direction) && Math.abs(current.offset) > width * commitRatio) {
      commit(direction, width);
    } else {
      move(0, true);
    }
  };

  const onTransitionEnd = (event: TransitionEvent<HTMLElement>) => {
    if (event.target === rowRef.current && committed.current !== null) {
      finish(committed.current);
    }
  };

  return {
    rowRef,
    frameRef,
    handlers: {
      onTouchStart,
      onTouchMove,
      onTouchEnd,
      onTouchCancel: onTouchEnd,
      onTransitionEnd,
    },
  };
}
