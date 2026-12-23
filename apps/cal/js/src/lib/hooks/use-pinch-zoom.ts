import { useEffect, useLayoutEffect } from "react";
import type { RefObject } from "react";

import {
  clampGridZoom,
  getGridZoom,
  paintGridZoom,
  resistGridZoom,
  saveGridZoom,
} from "@/lib/grid-zoom";
import { useGridZoom } from "@/lib/hooks/use-grid-zoom";

const settleMs = 220;
const minSpan = 24;

interface Fingers {
  span: number;
  middle: number;
}

interface Pinch {
  startSpan: number;
  startZoom: number;
  anchor: number;
  middle: number;
  zoom: number;
}

function fingersOf(event: TouchEvent): Fingers | null {
  const first = event.touches.item(0);
  const second = event.touches.item(1);

  if (first === null || second === null || event.touches.length !== 2) {
    return null;
  }

  return {
    span: Math.max(
      minSpan,
      Math.hypot(first.clientX - second.clientX, first.clientY - second.clientY),
    ),
    middle: (first.clientY + second.clientY) / 2,
  };
}

function prefersReducedMotion(): boolean {
  return globalThis.matchMedia("(prefers-reduced-motion: reduce)").matches;
}

class PinchZoom {
  private pinch: Pinch | null = null;
  private frame = 0;

  private readonly grid: HTMLElement;

  constructor(grid: HTMLElement) {
    this.grid = grid;
    grid.addEventListener("touchstart", this.onTouchStart, { passive: false });
    grid.addEventListener("touchmove", this.onTouchMove, { passive: false });
    grid.addEventListener("touchend", this.finish);
    grid.addEventListener("touchcancel", this.finish);
  }

  private readonly onTouchStart = (event: TouchEvent) => {
    const fingers = fingersOf(event);

    if (fingers === null || this.grid.querySelector("[data-dragging]") !== null) {
      this.finish();

      return;
    }

    if (event.cancelable) {
      event.preventDefault();
    }

    this.begin(fingers);
  };

  private readonly onTouchMove = (event: TouchEvent) => {
    const { pinch } = this;
    const fingers = fingersOf(event);

    if (pinch === null || fingers === null) {
      return;
    }

    if (event.cancelable) {
      event.preventDefault();
    }

    pinch.middle = fingers.middle;
    this.paint(pinch, resistGridZoom((pinch.startZoom * fingers.span) / pinch.startSpan));
  };

  dispose() {
    this.grid.removeEventListener("touchstart", this.onTouchStart);
    this.grid.removeEventListener("touchmove", this.onTouchMove);
    this.grid.removeEventListener("touchend", this.finish);
    this.grid.removeEventListener("touchcancel", this.finish);
    cancelAnimationFrame(this.frame);

    if (this.pinch !== null) {
      this.commit(clampGridZoom(this.pinch.zoom));
    }
  }

  private begin(fingers: Fingers) {
    const rect = this.grid.getBoundingClientRect();
    const zoom = this.pinch?.zoom ?? getGridZoom();

    cancelAnimationFrame(this.frame);
    this.grid.dataset["pinching"] = "";
    this.pinch = {
      startSpan: fingers.span,
      startZoom: zoom,
      anchor: (fingers.middle - rect.top) / rect.height,
      middle: fingers.middle,
      zoom,
    };
  }

  private paint(pinch: Pinch, zoom: number) {
    pinch.zoom = zoom;
    paintGridZoom(zoom);

    const rect = this.grid.getBoundingClientRect();

    globalThis.scrollBy({
      top: rect.top + pinch.anchor * rect.height - pinch.middle,
      behavior: "instant",
    });
  }

  private readonly finish = () => {
    const { pinch } = this;

    if (pinch === null || this.grid.dataset["pinching"] === undefined) {
      return;
    }

    delete this.grid.dataset["pinching"];

    const from = pinch.zoom;
    const target = clampGridZoom(from);

    if (from === target || prefersReducedMotion()) {
      this.paint(pinch, target);
      this.commit(target);

      return;
    }

    const startTime = performance.now();
    const step = (now: number) => {
      const progress = Math.min(1, Math.max(0, now - startTime) / settleMs);

      this.paint(pinch, target + (from - target) * (1 - progress) ** 3);

      if (progress < 1) {
        this.frame = requestAnimationFrame(step);
      } else {
        this.commit(target);
      }
    };

    this.frame = requestAnimationFrame(step);
  };

  private commit(zoom: number) {
    this.pinch = null;
    saveGridZoom(zoom);
  }
}

export function usePinchZoom(gridRef: RefObject<HTMLElement | null>) {
  const zoom = useGridZoom();

  useLayoutEffect(() => {
    paintGridZoom(zoom);
  }, [zoom]);

  useEffect(() => {
    const pinch = gridRef.current === null ? null : new PinchZoom(gridRef.current);

    return () => {
      pinch?.dispose();
    };
  }, [gridRef]);
}
