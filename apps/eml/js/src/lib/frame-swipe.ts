import type { SwipeTouchHandlers } from "@forthepeople/ui/lib/swipe-touch";

export function forwardFrameSwipes(
  frame: HTMLIFrameElement | null,
  swipe: SwipeTouchHandlers | null,
): void {
  const document = frame?.contentDocument;

  if (swipe === null || document === null || document === undefined) {
    return;
  }

  const options = { passive: true };

  document.addEventListener(
    "touchstart",
    (event) => {
      swipe.onTouchStart(event);
    },
    options,
  );
  document.addEventListener(
    "touchmove",
    (event) => {
      swipe.onTouchMove(event);
    },
    options,
  );
  document.addEventListener("touchend", swipe.onTouchEnd, options);
  document.addEventListener("touchcancel", swipe.onTouchEnd, options);
}
