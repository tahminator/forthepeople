import type { ThreadFolder } from "@/lib/types/api";

export interface DeleteForeverRequest {
  threadIds: readonly string[];
  onDeleted?: (() => void) | undefined;
}

let current: DeleteForeverRequest | null = null;
const listeners = new Set<() => void>();

function publish(next: DeleteForeverRequest | null) {
  current = next;

  for (const listener of listeners) {
    listener();
  }
}

export function requestDeleteForever(threadIds: readonly string[], onDeleted?: () => void): void {
  if (threadIds.length > 0) {
    publish({ threadIds, onDeleted });
  }
}

export function closeDeleteForever(): void {
  publish(null);
}

export function subscribeDeleteForever(listener: () => void): () => void {
  listeners.add(listener);

  return () => {
    listeners.delete(listener);
  };
}

export function deleteForeverSnapshot(): DeleteForeverRequest | null {
  return current;
}

export function isBin(folder: ThreadFolder | null | undefined): boolean {
  return folder === "trash" || folder === "spam";
}

export function trashLabel(folder: ThreadFolder | null | undefined): string {
  return isBin(folder) ? "Delete forever" : "Move to Trash";
}
