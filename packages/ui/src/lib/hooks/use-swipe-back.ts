import { useRef } from "react";
import type { TouchEvent, TransitionEvent } from "react";

const edgeWidth = 32;
const lockDistance = 8;
const backThreshold = 0.33;
const settle = "transform 280ms cubic-bezier(0.2, 0.8, 0.2, 1)";
const shrink = "transform 220ms cubic-bezier(0.4, 0, 0.6, 1), opacity 200ms ease-in";

export type PanelMotion = "push" | "zoom" | "still";

interface Drag {
  startX: number;
  startY: number;
  offset: number;
  active: boolean;
}

function prefersReducedMotion(): boolean {
  return globalThis.matchMedia("(prefers-reduced-motion: reduce)").matches;
}

function edgeDrag(event: TouchEvent<HTMLDivElement>, leaving: boolean): Drag | null {
  if (event.touches.length !== 1) {
    return null;
  }

  const touch = event.touches.item(0);

  if (touch === null || touch.clientX > edgeWidth) {
    return null;
  }

  event.stopPropagation();

  return leaving
    ? null
    : { startX: touch.clientX, startY: touch.clientY, offset: 0, active: false };
}

function advanceDrag(current: Drag, touch: { clientX: number; clientY: number }): boolean | null {
  const dx = touch.clientX - current.startX;
  const dy = touch.clientY - current.startY;

  if (!current.active) {
    if (Math.abs(dx) < lockDistance && Math.abs(dy) < lockDistance) {
      return false;
    }

    if (Math.abs(dy) > Math.abs(dx) || dx < 0) {
      return null;
    }

    current.active = true;
  }

  current.offset = Math.max(0, dx);

  return true;
}

function keepOriginInView(panel: HTMLElement) {
  const { top } = panel.getBoundingClientRect();

  if (top === 0) {
    return;
  }

  const [left = "50%", height = "0px"] = globalThis
    .getComputedStyle(panel)
    .transformOrigin.split(" ");

  panel.style.transformOrigin = `${left} calc(${height} - ${top}px)`;
}

export function useSwipeBack(onBack: () => void, motion: PanelMotion = "push") {
  const panelRef = useRef<HTMLDivElement>(null);
  const drag = useRef<Drag | null>(null);
  const leaving = useRef(false);

  function setOffset(offset: number, animate: boolean) {
    const panel = panelRef.current;

    if (panel === null) {
      return;
    }

    panel.style.transition = animate ? settle : "none";
    panel.style.transform = offset === 0 ? "" : `translateX(${offset}px)`;
  }

  function back() {
    if (leaving.current) {
      return;
    }

    leaving.current = true;

    if (prefersReducedMotion() || panelRef.current === null) {
      onBack();

      return;
    }

    if (motion !== "push") {
      keepOriginInView(panelRef.current);
      panelRef.current.style.transition = shrink;
      panelRef.current.style.transform = "scale(0.9)";
      panelRef.current.style.opacity = "0";

      return;
    }

    setOffset(panelRef.current.offsetWidth, true);
  }

  function onTouchStart(event: TouchEvent<HTMLDivElement>) {
    drag.current = edgeDrag(event, leaving.current);
  }

  function onTouchMove(event: TouchEvent<HTMLDivElement>) {
    const { current } = drag;
    const touch = event.touches.item(0);

    if (current === null || event.touches.length === 0 || touch === null) {
      return;
    }

    const active = advanceDrag(current, touch);

    if (active === null) {
      drag.current = null;

      return;
    }

    if (active) {
      setOffset(current.offset, false);
    }
  }

  function onTouchEnd() {
    const { current } = drag;
    drag.current = null;

    if (current === null || !current.active || panelRef.current === null) {
      return;
    }

    if (current.offset > panelRef.current.offsetWidth * backThreshold) {
      back();
    } else {
      setOffset(0, true);
    }
  }

  function onTransitionEnd(event: TransitionEvent<HTMLDivElement>) {
    if (
      event.target === panelRef.current &&
      leaving.current &&
      event.propertyName === "transform"
    ) {
      onBack();
    }
  }

  return {
    panelRef,
    back,
    handlers: { onTouchStart, onTouchMove, onTouchEnd, onTouchCancel: onTouchEnd, onTransitionEnd },
  };
}
