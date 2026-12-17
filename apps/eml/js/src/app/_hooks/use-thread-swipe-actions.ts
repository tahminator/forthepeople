import { useMoveWithUndo } from "@/lib/hooks/use-move-with-undo";
import type { ThreadFolder, ThreadSummary } from "@/lib/types/api";

export function useThreadSwipeActions(folder: ThreadFolder) {
  const moveWithUndo = useMoveWithUndo();

  return {
    archive:
      folder === "archive"
        ? undefined
        : (summary: ThreadSummary) => {
            moveWithUndo([{ threadId: summary.id, summary }], "archive", folder);
          },
    trash:
      folder === "trash"
        ? undefined
        : (summary: ThreadSummary) => {
            moveWithUndo([{ threadId: summary.id, summary }], "trash", folder);
          },
  };
}
