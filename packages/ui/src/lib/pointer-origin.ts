let origin: { left: number; top: number } | null = null;

globalThis.addEventListener(
  "pointerdown",
  (event) => {
    origin = { left: event.clientX, top: event.clientY };
  },
  { capture: true, passive: true },
);

export function pointerOrigin(): string {
  if (origin === null) {
    return "50% 50%";
  }

  return `${origin.left}px ${origin.top}px`;
}
