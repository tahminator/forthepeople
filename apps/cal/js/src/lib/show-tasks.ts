const storageKey = "cal-show-tasks";
const hidden = "off";

const listeners = new Set<() => void>();

export function getShowTasks(): boolean {
  return globalThis.localStorage.getItem(storageKey) !== hidden;
}

export function saveShowTasks(show: boolean) {
  if (show) {
    globalThis.localStorage.removeItem(storageKey);
  } else {
    globalThis.localStorage.setItem(storageKey, hidden);
  }

  for (const listener of listeners) {
    listener();
  }
}

export function subscribeShowTasks(listener: () => void): () => void {
  listeners.add(listener);

  return () => {
    listeners.delete(listener);
  };
}
