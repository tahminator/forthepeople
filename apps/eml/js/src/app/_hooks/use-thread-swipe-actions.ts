import { isBin, requestDeleteForever } from "@/lib/delete-forever";
import { useMoveWithUndo } from "@/lib/hooks/use-move-with-undo";
import { useUpdateThread } from "@/lib/queries/threads";
import type { MoveTarget, ThreadFolder, ThreadSummary } from "@/lib/types/api";

const restorable: ReadonlySet<ThreadFolder> = new Set(["archive", "trash", "spam"]);

export function useThreadSwipeActions(folder: ThreadFolder) {
  const moveWithUndo = useMoveWithUndo();
  const update = useUpdateThread();

  const mover = (to: MoveTarget) => (summary: ThreadSummary) => {
    moveWithUndo([{ threadId: summary.id, summary }], to, folder);
  };

  return {
    archive: restorable.has(folder) ? undefined : mover("archive"),
    restore: restorable.has(folder) ? mover("inbox") : undefined,
    trash: isBin(folder)
      ? (summary: ThreadSummary) => {
          requestDeleteForever([summary.id]);
        }
      : mover("trash"),
    toggleRead: (summary: ThreadSummary) => {
      update.mutate({
        params: { path: { threadId: summary.id } },
        body: { read: summary.unreadCount > 0 },
      });
    },
  };
}
