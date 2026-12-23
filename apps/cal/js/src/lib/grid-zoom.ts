const storageKey = "cal-grid-zoom";
const minZoom = 0.45;
const maxZoom = 3;
const resistance = 0.25;

const listeners = new Set<() => void>();

export function clampGridZoom(zoom: number): number {
  return Math.min(Math.max(zoom, minZoom), maxZoom);
}

export function resistGridZoom(zoom: number): number {
  const limit = clampGridZoom(zoom);

  return limit * (zoom / limit) ** resistance;
}

export function getGridZoom(): number {
  const stored = Number(globalThis.localStorage.getItem(storageKey));

  return stored > 0 ? clampGridZoom(stored) : 1;
}

export function paintGridZoom(zoom: number) {
  globalThis.document.documentElement.style.setProperty("--grid-zoom", String(zoom));
}

export function saveGridZoom(zoom: number) {
  globalThis.localStorage.setItem(storageKey, String(zoom));

  for (const listener of listeners) {
    listener();
  }
}

export function subscribeGridZoom(listener: () => void): () => void {
  listeners.add(listener);

  return () => {
    listeners.delete(listener);
  };
}
