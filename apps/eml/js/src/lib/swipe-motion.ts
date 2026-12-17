import type { RefObject } from "react";

const overscrollResistance = 6;
const minSettle = 160;
const maxSettle = 320;
const collapseMs = 200;
const releaseAfter = 800;
const swallowWindow = 600;
const ease = "cubic-bezier(0.2, 0.8, 0.2, 1)";

export type SwipeDirection = "right" | "left";

export interface SwipeRowElements {
  row: RefObject<HTMLDivElement | null>;
  frame: RefObject<HTMLLIElement | null>;
}

interface Placement {
  duration: number;
  full?: boolean;
}

interface Settle {
  from: number;
  to: number;
  velocity: number;
}

interface TransitionWait {
  element: HTMLElement;
  property: string;
  ms: number;
}

export function prefersReducedMotion(): boolean {
  return globalThis.matchMedia("(prefers-reduced-motion: reduce)").matches;
}

function directionOf(offset: number): SwipeDirection | "" {
  if (offset === 0) {
    return "";
  }

  return offset > 0 ? "right" : "left";
}

export function settleTime({ from, to, velocity }: Settle): number {
  if (prefersReducedMotion()) {
    return 0;
  }

  const time = Math.abs(to - from) / Math.max(Math.abs(velocity), 0.6);

  return Math.round(Math.min(Math.max(time, minSettle), maxSettle));
}

export function place(
  elements: SwipeRowElements,
  offset: number,
  { duration, full = false }: Placement,
) {
  const row = elements.row.current;
  const frame = elements.frame.current;

  if (row === null || frame === null) {
    return;
  }

  row.style.transition = duration > 0 ? `transform ${duration}ms ${ease}` : "none";
  row.style.transform = offset === 0 ? "" : `translate3d(${offset}px, 0, 0)`;
  frame.style.setProperty("--swipe-duration", `${duration}ms`);
  frame.style.setProperty("--swipe-left", `${Math.max(-offset, 0)}px`);
  frame.style.setProperty("--swipe-right", `${Math.max(offset, 0)}px`);
  frame.dataset["swipe"] = directionOf(offset);
  frame.dataset["full"] = full ? "true" : "";
  frame.dataset["dragging"] = duration > 0 ? "" : "true";
}

export function rubberBand(offset: number, limit: number): number {
  const distance = Math.abs(offset);

  if (distance <= limit) {
    return offset;
  }

  return Math.sign(offset) * (limit + (distance - limit) / overscrollResistance);
}

export function resist(offset: number): number {
  return offset / overscrollResistance;
}

export function afterTransition({ element, property, ms }: TransitionWait, done: () => void) {
  let finished = false;

  const onEnd = (event: TransitionEvent) => {
    if (event.target === element && event.propertyName === property) {
      finish();
    }
  };

  function finish() {
    if (!finished) {
      finished = true;
      element.removeEventListener("transitionend", onEnd);
      done();
    }
  }

  element.addEventListener("transitionend", onEnd);
  globalThis.setTimeout(finish, ms + 80);
}

export function restoreRow(elements: SwipeRowElements) {
  const frame = elements.frame.current;

  place(elements, 0, { duration: 0 });

  if (frame !== null) {
    frame.style.transition = "";
    frame.style.height = "";
    frame.style.minHeight = "";
  }
}

export function collapseRow(elements: SwipeRowElements, action: () => void, done: () => void) {
  const frame = elements.frame.current;

  if (frame === null || prefersReducedMotion()) {
    action();
    done();

    return;
  }

  frame.style.height = `${frame.offsetHeight}px`;
  frame.style.minHeight = "0";
  frame.getBoundingClientRect();
  frame.style.transition = `height ${collapseMs}ms ${ease}`;
  frame.style.height = "0px";
  afterTransition({ element: frame, property: "height", ms: collapseMs }, () => {
    action();
    globalThis.setTimeout(done, releaseAfter);
  });
}

function swallowClick(event: MouseEvent) {
  event.preventDefault();
  event.stopPropagation();
  document.removeEventListener("click", swallowClick, true);
}

export function swallowNextClick() {
  document.addEventListener("click", swallowClick, true);
  globalThis.setTimeout(() => {
    document.removeEventListener("click", swallowClick, true);
  }, swallowWindow);
}
