import type { RefObject } from "react";
import { useEffect } from "react";

interface RootStyles {
  overflow: string;
  overscrollBehavior: string;
  paddingRight: string;
}

let lockCount = 0;
let savedRootStyles: RootStyles | null = null;

function lockRootScroll() {
  if (lockCount === 0) {
    const root = globalThis.document.documentElement;
    const scrollbarWidth = globalThis.innerWidth - root.clientWidth;

    savedRootStyles = {
      overflow: root.style.overflow,
      overscrollBehavior: root.style.overscrollBehavior,
      paddingRight: root.style.paddingRight,
    };

    root.style.overflow = "hidden";
    root.style.overscrollBehavior = "none";

    if (scrollbarWidth > 0) {
      root.style.paddingRight = `${scrollbarWidth}px`;
    }
  }

  lockCount += 1;
}

function unlockRootScroll() {
  lockCount = Math.max(0, lockCount - 1);

  if (lockCount > 0 || savedRootStyles === null) {
    return;
  }

  const root = globalThis.document.documentElement;

  root.style.overflow = savedRootStyles.overflow;
  root.style.overscrollBehavior = savedRootStyles.overscrollBehavior;
  root.style.paddingRight = savedRootStyles.paddingRight;
  savedRootStyles = null;
}

function isOwnedTarget(target: EventTarget | null, boundary: HTMLElement): target is Element {
  return target instanceof Element && target.closest("[data-scroll-lock]") === boundary;
}

function hasActiveSelection(target: Element): boolean {
  const selection = globalThis.getSelection();

  if (selection === null || selection.isCollapsed || selection.anchorNode === null) {
    return false;
  }

  return selection.anchorNode.contains(target) || target.contains(selection.anchorNode);
}

function isScrollableY(element: Element): boolean {
  if (element.tagName === "TEXTAREA") {
    return true;
  }

  const { overflowY } = globalThis.getComputedStyle(element);

  return overflowY === "auto" || overflowY === "scroll";
}

function canElementScrollY(element: Element, deltaY: number): boolean {
  if (!isScrollableY(element)) {
    return false;
  }

  const { scrollTop, scrollHeight, clientHeight } = element;

  if (scrollHeight <= clientHeight) {
    return false;
  }

  if (deltaY > 0) {
    return scrollHeight - clientHeight - scrollTop > 0.5;
  }

  return scrollTop > 0;
}

function canScrollWithin(target: Element, boundary: HTMLElement, deltaY: number): boolean {
  if (hasActiveSelection(target) || target.closest("[data-slot='slider']") !== null) {
    return true;
  }

  let current: Element | null = target;

  while (current !== null) {
    if (canElementScrollY(current, deltaY)) {
      return true;
    }

    if (current === boundary) {
      break;
    }

    current = current.parentElement;
  }

  return false;
}

function attachScrollGuard(container: HTMLElement): () => void {
  let lastTouch: { clientX: number; clientY: number } | null = null;

  const onTouchStart = (event: TouchEvent) => {
    const touch = event.touches.item(0);

    if (event.touches.length !== 1 || touch === null || !isOwnedTarget(event.target, container)) {
      lastTouch = null;

      return;
    }

    lastTouch = { clientX: touch.clientX, clientY: touch.clientY };
  };

  const onTouchMove = (event: TouchEvent) => {
    const touch = event.touches.item(0);

    if (
      lastTouch === null ||
      event.touches.length !== 1 ||
      touch === null ||
      !isOwnedTarget(event.target, container)
    ) {
      return;
    }

    const deltaX = touch.clientX - lastTouch.clientX;
    const deltaY = touch.clientY - lastTouch.clientY;

    lastTouch = { clientX: touch.clientX, clientY: touch.clientY };

    if (deltaY === 0 || Math.abs(deltaX) > Math.abs(deltaY)) {
      return;
    }

    if (!canScrollWithin(event.target, container, -deltaY) && event.cancelable) {
      event.preventDefault();
    }
  };

  const onTouchEnd = () => {
    lastTouch = null;
  };

  const onWheel = (event: WheelEvent) => {
    if (
      event.ctrlKey ||
      !isOwnedTarget(event.target, container) ||
      event.deltaY === 0 ||
      Math.abs(event.deltaX) > Math.abs(event.deltaY)
    ) {
      return;
    }

    if (!canScrollWithin(event.target, container, event.deltaY) && event.cancelable) {
      event.preventDefault();
    }
  };

  container.addEventListener("touchstart", onTouchStart, { passive: true });
  container.addEventListener("touchmove", onTouchMove, { passive: false });
  container.addEventListener("touchend", onTouchEnd);
  container.addEventListener("touchcancel", onTouchEnd);
  container.addEventListener("wheel", onWheel, { passive: false });

  return () => {
    container.removeEventListener("touchstart", onTouchStart);
    container.removeEventListener("touchmove", onTouchMove);
    container.removeEventListener("touchend", onTouchEnd);
    container.removeEventListener("touchcancel", onTouchEnd);
    container.removeEventListener("wheel", onWheel);
  };
}

export function useScrollLock(containerRef: RefObject<HTMLElement | null>, enabled = true) {
  useEffect(() => {
    if (enabled) {
      lockRootScroll();

      const container = containerRef.current;
      const detach = container === null ? undefined : attachScrollGuard(container);

      return () => {
        detach?.();
        unlockRootScroll();
      };
    }

    return () => {};
  }, [containerRef, enabled]);
}
