import { useState } from "react";
import { toast } from "sonner";

import { undoTarget } from "@/lib/mail-folders";
import { useMoveThread } from "@/lib/queries/threads";
import type { MoveTarget, ThreadFolder, ThreadSummary } from "@/lib/types/api";

const destinationLabel: Record<MoveTarget, string> = {
  inbox: "Moved to Inbox",
  archive: "Archived",
  trash: "Moved to Trash",
  spam: "Moved to Spam",
};

export function useThreadSwipeActions(folder: ThreadFolder) {
  const move = useMoveThread();
  const [trashing, setTrashing] = useState<ThreadSummary | null>(null);
  const restoreTo = undoTarget(folder);

  const moveWithUndo = (summary: ThreadSummary, to: MoveTarget) => {
    move.mutate(
      { threadId: summary.id, to, summary },
      {
        onSuccess: () => {
          toast(destinationLabel[to], {
            action:
              restoreTo === null
                ? undefined
                : {
                    label: "Undo",
                    onClick: () => {
                      move.mutate({ threadId: summary.id, to: restoreTo, summary });
                    },
                  },
          });
        },
        onError: () => {
          toast.error("Couldn’t move that conversation");
        },
      },
    );
  };

  const archive = (summary: ThreadSummary) => {
    moveWithUndo(summary, "archive");
  };

  return {
    archive: folder === "archive" ? undefined : archive,
    trash: folder === "trash" ? undefined : setTrashing,
    confirmTrash: {
      open: trashing !== null,
      onCancel: () => {
        setTrashing(null);
      },
      onConfirm: () => {
        if (trashing !== null) {
          moveWithUndo(trashing, "trash");
        }
      },
    },
  };
}
