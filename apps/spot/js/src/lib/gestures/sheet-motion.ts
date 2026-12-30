import { settleTime, stretch, transitionOf } from "@/lib/gestures/motion";

const fadeDistance = 80;
const fadeMs = 120;

export class SheetMotion {
  private readonly element: HTMLElement;
  private readonly closedAt: number;
  private readonly fades: boolean;
  private offset: number;
  private timer: ReturnType<typeof setTimeout> | undefined;

  constructor(element: HTMLElement, dockTop: number | null) {
    this.element = element;
    this.closedAt = dockTop ?? element.offsetHeight;
    this.fades = dockTop !== null;
    this.offset = this.closedAt;
    this.place(this.closedAt);
  }

  grab(): number {
    const { transform } = globalThis.getComputedStyle(this.element);

    clearTimeout(this.timer);
    this.place(transform === "none" ? 0 : new DOMMatrixReadOnly(transform).m42);

    return this.offset;
  }

  place(offset: number): void {
    const { style } = this.element;

    this.offset = offset < 0 ? stretch(offset) : offset;
    style.transition = "none";
    style.transform = `translateY(${String(this.offset)}px)`;
    style.opacity = this.fades
      ? String(Math.min(1, Math.max(0, (this.closedAt - this.offset) / fadeDistance)))
      : "";
  }

  opensFrom(base: number, velocity: number): boolean {
    const projected = this.offset + velocity * 160;
    const threshold = base > this.closedAt / 2 ? 0.75 : 0.25;

    return projected < this.closedAt * threshold;
  }

  settle(open: boolean, velocity: number, done: () => void): void {
    const target = open ? 0 : this.closedAt;
    const ms = settleTime(target - this.offset, velocity);
    const { style } = this.element;

    clearTimeout(this.timer);
    this.element.getBoundingClientRect();
    style.transition = [
      transitionOf("transform", ms),
      transitionOf("opacity", Math.min(ms, fadeMs), open ? 0 : Math.max(0, ms - fadeMs)),
    ].join(", ");
    style.transform = open ? "translateY(0)" : `translateY(${String(target)}px)`;
    style.opacity = open || !this.fades ? "1" : "0";
    this.offset = target;
    this.timer = setTimeout(done, ms);
  }

  stop(): void {
    clearTimeout(this.timer);
  }
}
