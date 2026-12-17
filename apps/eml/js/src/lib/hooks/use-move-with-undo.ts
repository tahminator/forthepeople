import { useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";

import { undoTarget } from "@/lib/mail-folders";
import { findSummary } from "@/lib/queries/thread-cache";
import { useMoveThread } from "@/lib/queries/threads";
import type { MoveTarget, ThreadFolder, ThreadSummary } from "@/lib/types/api";

export interface MovedThread {
  threadId: string;
  summary?: ThreadSummary | undefined;
}

const movedLabel: Record<MoveTarget, string> = {
  inbox: "Moved to Inbox",
  archive: "Archived",
  trash: "Moved to Trash",
  spam: "Moved to Spam",
};

function toastLabel(to: MoveTarget, count: number): string {
  return count === 1 ? movedLabel[to] : `${movedLabel[to]} · ${count} conversations`;
}

export function useMoveWithUndo() {
  const move = useMoveThread();
  const queryClient = useQueryClient();

  const moveAll = (threads: readonly MovedThread[], to: MoveTarget, onFailed: () => void) => {
    for (const { threadId, summary } of threads) {
      void move.mutateAsync({ threadId, to, summary }).catch(onFailed);
    }
  };

  return (threads: readonly MovedThread[], to: MoveTarget, from: ThreadFolder | null) => {
    if (threads.length === 0) {
      return;
    }

    const known = threads.map((thread) => ({
      threadId: thread.threadId,
      summary: thread.summary ?? findSummary(queryClient, thread.threadId),
    }));
    const restoreTo = from === null ? "inbox" : undoTarget(from);
    const toastId = `move-${threads.map((thread) => thread.threadId).join(",")}`;
    let failed = false;

    const onFailed = () => {
      if (!failed) {
        failed = true;
        toast.error("Couldn’t move that conversation", { id: toastId });
      }
    };

    moveAll(known, to, onFailed);
    toast(toastLabel(to, threads.length), {
      id: toastId,
      action:
        restoreTo === null || restoreTo === to
          ? undefined
          : {
              label: "Undo",
              onClick: () => {
                moveAll(known, restoreTo, onFailed);
              },
            },
    });
  };
}
