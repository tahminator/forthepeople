const ease = "cubic-bezier(0.2, 0.8, 0.2, 1)";
const slowest = 360;
const fastest = 180;

export function settleTime(distance: number, velocity: number): number {
  if (globalThis.matchMedia("(prefers-reduced-motion: reduce)").matches) {
    return 0;
  }

  const time = Math.abs(distance) / Math.max(Math.abs(velocity), 1.4);

  return Math.round(Math.min(Math.max(time, fastest), slowest));
}

export function transitionOf(property: "opacity" | "transform", ms: number, delayMs = 0): string {
  return `${property} ${String(ms)}ms ${ease} ${String(delayMs)}ms`;
}

interface Slide {
  axis: "x" | "y";
  offset: number;
  ms?: number;
}

export function slide(element: HTMLElement, { axis, offset, ms = 0 }: Slide): void {
  element.style.transition = ms === 0 ? "none" : transitionOf("transform", ms);
  element.style.transform =
    offset === 0 ? "" : `translate${axis.toUpperCase()}(${String(offset)}px)`;
}

export function stretch(offset: number): number {
  return Math.sign(offset) * Math.sqrt(Math.abs(offset)) * 3;
}
