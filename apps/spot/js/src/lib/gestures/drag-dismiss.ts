import { settleTime, slide } from "@/lib/gestures/motion";
import { attachPan } from "@/lib/gestures/pan";

const bottomSheets = "(width < 40rem)";
const flickVelocity = 0.5;

export function attachDragDismiss(element: HTMLElement, onDismiss: () => void): () => void {
  return attachPan(element, {
    axis: "y",
    canStart: () => element.scrollTop <= 0 && globalThis.matchMedia(bottomSheets).matches,
    canLock: (delta) => delta > 0,
    onMove: (delta) => {
      element.style.animation = "none";
      slide(element, { axis: "y", offset: Math.max(0, delta) });
    },
    onEnd: ({ delta, velocity }) => {
      const height = element.offsetHeight;

      if (delta < height * 0.3 && velocity < flickVelocity) {
        slide(element, { axis: "y", offset: 0, ms: settleTime(delta, velocity) });

        return;
      }

      const ms = settleTime(height - delta, velocity);

      slide(element, { axis: "y", offset: height, ms });
      setTimeout(onDismiss, ms);
    },
  });
}
