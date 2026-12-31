import { useEffect, useLayoutEffect, useRef } from "react";
import type { RefObject } from "react";

const readingMs = 4000;
const restingPlace = 0.35;

function targetTop(scroller: HTMLElement, current: number): number {
  const line = scroller.querySelector(`[data-line="${String(current)}"]`);

  if (line === null) {
    return 0;
  }

  const offset = line.getBoundingClientRect().top - scroller.getBoundingClientRect().top;

  return scroller.scrollTop + offset - scroller.clientHeight * restingPlace;
}

function prefersStill(): boolean {
  return globalThis.matchMedia("(prefers-reduced-motion: reduce)").matches;
}

export function useFollowLine(scrollerRef: RefObject<HTMLElement | null>, current: number): void {
  const following = useRef(false);
  const readUntil = useRef(0);

  useEffect(() => {
    const scroller = scrollerRef.current;

    if (scroller === null) {
      return () => {};
    }

    if (document.activeElement === document.body) {
      scroller.focus({ preventScroll: true });
    }

    const onScrollByHand = () => {
      readUntil.current = performance.now() + readingMs;
    };

    scroller.addEventListener("wheel", onScrollByHand, { passive: true });
    scroller.addEventListener("touchmove", onScrollByHand, { passive: true });

    return () => {
      scroller.removeEventListener("wheel", onScrollByHand);
      scroller.removeEventListener("touchmove", onScrollByHand);
    };
  }, [scrollerRef]);

  useLayoutEffect(() => {
    const scroller = scrollerRef.current;

    if (scroller === null || performance.now() < readUntil.current) {
      return;
    }

    scroller.scrollTo({
      top: targetTop(scroller, current),
      behavior: following.current && !prefersStill() ? "smooth" : "instant",
    });
    following.current = true;
  }, [scrollerRef, current]);
}
