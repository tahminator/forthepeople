import type { TouchEvent } from "react";

const lockDistance = 8;
const fullSwipeRatio = 0.6;
const fullSwipeMargin = 0.15;
const fullSwipeMax = 0.85;
const fullHysteresis = 24;

export interface SwipeSide {
  reveal: number;
  full: (() => void) | undefined;
  removes: boolean;
}

export interface Drag {
  startX: number;
  startY: number;
  base: number;
  active: boolean;
  offset: number;
  lastX: number;
  lastTime: number;
  velocity: number;
  full: boolean;
}

interface Point {
  clientX: number;
  clientY: number;
  time: number;
}

function fullAt(width: number, side: SwipeSide): number {
  return Math.min(
    width * fullSwipeMax,
    Math.max(width * fullSwipeRatio, side.reveal + width * fullSwipeMargin),
  );
}

export function startDrag(event: TouchEvent<HTMLElement>, base: number): Drag | null {
  const touch = event.touches.item(0);

  return event.touches.length === 1 && touch !== null
    ? {
        startX: touch.clientX,
        startY: touch.clientY,
        base,
        active: false,
        offset: base,
        lastX: touch.clientX,
        lastTime: event.timeStamp,
        velocity: 0,
        full: false,
      }
    : null;
}

function track(current: Drag, { clientX, time }: Point): Drag {
  const elapsed = time - current.lastTime;

  if (elapsed <= 0) {
    return { ...current, lastX: clientX };
  }

  const instant = (clientX - current.lastX) / elapsed;

  return {
    ...current,
    lastX: clientX,
    lastTime: time,
    velocity: current.velocity * 0.3 + instant * 0.7,
  };
}

export function moveDrag(current: Drag, point: Point): Drag | null {
  const dx = point.clientX - current.startX;
  const dy = point.clientY - current.startY;

  if (current.active) {
    return { ...track(current, point), offset: current.base + dx - Math.sign(dx) * lockDistance };
  }

  if (Math.abs(dy) > lockDistance && Math.abs(dy) >= Math.abs(dx)) {
    return null;
  }

  return { ...track(current, point), active: Math.abs(dx) > lockDistance };
}

export function isFull(drag: Drag, side: SwipeSide, width: number): boolean {
  if (side.full === undefined) {
    return false;
  }

  const threshold = fullAt(width, side);
  const distance = Math.abs(drag.offset);

  return drag.full ? distance > threshold - fullHysteresis : distance > threshold;
}
