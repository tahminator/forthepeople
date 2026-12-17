import { useEffect, useRef } from "react";
import type { RefObject } from "react";

const axisLockDistance = 4;
const idleMs = 140;
const tailQuietMs = 180;
const lineHeight = 16;
const liftCommitRatio = 0.5;
const maxOffsetRatio = 0.95;
const decayRatio = 0.5;

export interface WheelSwipeHandlers {
  isSettling: () => boolean;
  move: (dx: number) => void;
  release: (elapsedMs: number) => void;
}

type Axis = "x" | "y" | "pending";

interface WheelDelta {
  dx: number;
  dy: number;
}

interface WheelGesture {
  axis: Axis;
  sumX: number;
  sumY: number;
  dx: number;
  peak: number;
  startTime: number;
  lastTime: number;
}

function deltaScale(event: WheelEvent, width: number): number {
  if (event.deltaMode === WheelEvent.DOM_DELTA_LINE) {
    return lineHeight;
  }

  return event.deltaMode === WheelEvent.DOM_DELTA_PAGE ? width : 1;
}

function wheelDelta(event: WheelEvent, width: number): WheelDelta {
  const scale = deltaScale(event, width);

  return { dx: event.deltaX * scale, dy: event.deltaY * scale };
}

function canScrollX(element: Element, direction: number): boolean {
  const { overflowX } = getComputedStyle(element);

  if (overflowX !== "auto" && overflowX !== "scroll") {
    return false;
  }

  return direction > 0
    ? element.scrollLeft + element.clientWidth < element.scrollWidth - 1
    : element.scrollLeft > 0;
}

function nestedTargetTakesX(
  target: EventTarget | null,
  root: HTMLElement | null,
  direction: number,
): boolean {
  let node = target instanceof Element ? target : null;

  while (node !== null && node !== root) {
    if (
      (node instanceof HTMLElement && "dragMode" in node.dataset) ||
      canScrollX(node, direction)
    ) {
      return true;
    }

    node = node.parentElement;
  }

  return false;
}

function lockAxis(gesture: WheelGesture, delta: WheelDelta): Axis {
  gesture.sumX += delta.dx;
  gesture.sumY += delta.dy;

  if (Math.abs(gesture.sumX) + Math.abs(gesture.sumY) < axisLockDistance) {
    return "pending";
  }

  return Math.abs(gesture.sumX) > Math.abs(gesture.sumY) ? "x" : "y";
}

function newGesture(now: number): WheelGesture {
  return { axis: "pending", sumX: 0, sumY: 0, dx: 0, peak: 0, startTime: now, lastTime: now };
}

function shouldCommitEarly(gesture: WheelGesture, deltaX: number, width: number): boolean {
  const distance = Math.abs(gesture.dx);

  if (distance >= width * maxOffsetRatio) {
    return true;
  }

  return distance >= width * liftCommitRatio && Math.abs(deltaX) < gesture.peak * decayRatio;
}

class WheelSwipe {
  private gesture: WheelGesture | null = null;
  private tailUntil = 0;
  private timer: ReturnType<typeof setTimeout> | undefined;

  private readonly track: RefObject<HTMLDivElement | null>;
  private readonly handlers: RefObject<WheelSwipeHandlers>;

  constructor(track: RefObject<HTMLDivElement | null>, handlers: RefObject<WheelSwipeHandlers>) {
    this.track = track;
    this.handlers = handlers;
  }

  readonly onWheel = (event: WheelEvent) => {
    const now = performance.now();

    if (event.ctrlKey || this.swallowTail(event, now)) {
      return;
    }

    const width = this.track.current?.offsetWidth ?? 0;
    const delta = wheelDelta(event, width);
    const gesture = this.touch(now);

    if (gesture.axis === "pending") {
      gesture.axis = this.resolveAxis(gesture, delta, event.target);
    }

    if (gesture.axis === "y") {
      return;
    }

    event.preventDefault();

    if (gesture.axis === "x") {
      this.follow(gesture, delta.dx, width);
    }
  };

  dispose() {
    clearTimeout(this.timer);
  }

  private touch(now: number): WheelGesture {
    const gesture = this.gesture ?? newGesture(now);

    this.gesture = gesture;
    clearTimeout(this.timer);
    this.timer = setTimeout(this.finish, idleMs);

    return gesture;
  }

  private resolveAxis(gesture: WheelGesture, delta: WheelDelta, target: EventTarget | null): Axis {
    const axis = lockAxis(gesture, delta);

    if (axis === "x" && nestedTargetTakesX(target, this.track.current, Math.sign(gesture.sumX))) {
      return "y";
    }

    return axis;
  }

  private follow(gesture: WheelGesture, deltaX: number, width: number) {
    const limit = width * maxOffsetRatio;

    gesture.dx = Math.max(-limit, Math.min(limit, gesture.dx - deltaX));
    gesture.peak = Math.max(gesture.peak, Math.abs(deltaX));
    gesture.lastTime = performance.now();
    this.handlers.current.move(gesture.dx);

    if (shouldCommitEarly(gesture, deltaX, width)) {
      this.finish();
    }
  }

  private readonly finish = () => {
    const { gesture } = this;

    clearTimeout(this.timer);
    this.gesture = null;

    if (gesture?.axis !== "x") {
      return;
    }

    this.tailUntil = performance.now() + tailQuietMs;
    this.handlers.current.release(gesture.lastTime - gesture.startTime);
  };

  private swallowTail(event: WheelEvent, now: number): boolean {
    if (now > this.tailUntil && !this.handlers.current.isSettling()) {
      return false;
    }

    this.tailUntil = now + tailQuietMs;

    if (Math.abs(event.deltaX) >= Math.abs(event.deltaY)) {
      event.preventDefault();
    }

    return true;
  }
}

function useLockedOverscrollX() {
  useEffect(() => {
    const root = document.documentElement;
    const previous = root.style.overscrollBehaviorX;

    root.style.overscrollBehaviorX = "none";

    return () => {
      root.style.overscrollBehaviorX = previous;
    };
  }, []);
}

export function useWheelSwipe(
  trackRef: RefObject<HTMLDivElement | null>,
  handlers: WheelSwipeHandlers,
) {
  const latest = useRef(handlers);

  useLockedOverscrollX();

  useEffect(() => {
    latest.current = handlers;
  });

  useEffect(() => {
    const { current: track } = trackRef;
    const swipe = new WheelSwipe(trackRef, latest);

    track?.addEventListener("wheel", swipe.onWheel, { passive: false });

    return () => {
      track?.removeEventListener("wheel", swipe.onWheel);
      swipe.dispose();
    };
  }, [trackRef]);
}
