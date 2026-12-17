import { useState } from "react";

import type { ThreadSummary } from "@/lib/types/api";

export interface ThreadSelection {
  selecting: boolean;
  selected: ThreadSummary[];
  isSelected: (threadId: string) => boolean;
  toggle: (threadId: string) => void;
  selectAll: () => void;
  clear: () => void;
}

export function useThreadSelection(threads: readonly ThreadSummary[]): ThreadSelection {
  const [ids, setIds] = useState<ReadonlySet<string>>(() => new Set());
  const selected = threads.filter((thread) => ids.has(thread.id));

  return {
    selecting: selected.length > 0,
    selected,
    isSelected: (threadId) => ids.has(threadId),
    toggle: (threadId) => {
      setIds((current) => {
        const next = new Set(current);

        if (next.has(threadId)) {
          next.delete(threadId);
        } else {
          next.add(threadId);
        }

        return next;
      });
    },
    selectAll: () => {
      setIds(new Set(threads.map((thread) => thread.id)));
    },
    clear: () => {
      setIds(new Set());
    },
  };
}
