import { useSyncExternalStore } from "react";
import { useLocation } from "react-router";

import type { SongOrder } from "@/lib/song-list";

export interface ListFilter {
  text: string;
  order: SongOrder;
}

export interface ListFilterControls extends ListFilter {
  setText: (text: string) => void;
  setOrder: (order: SongOrder) => void;
}

const everything: ListFilter = { text: "", order: "original" };
const filters = new Map<string, ListFilter>();
const listeners = new Set<() => void>();

function subscribe(listener: () => void) {
  listeners.add(listener);

  return () => {
    listeners.delete(listener);
  };
}

export function useListFilter(): ListFilterControls {
  const { key } = useLocation();
  const filter = useSyncExternalStore(subscribe, () => filters.get(key) ?? everything);

  const change = (next: Partial<ListFilter>) => {
    filters.set(key, { ...(filters.get(key) ?? everything), ...next });

    for (const listener of listeners) {
      listener();
    }
  };

  return {
    ...filter,
    setText: (text) => {
      change({ text: text.trim() });
    },
    setOrder: (order) => {
      change({ order });
    },
  };
}
