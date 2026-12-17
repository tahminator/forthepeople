import type { ThreadSelection } from "@/app/_hooks/use-thread-selection";
import { useMoveWithUndo } from "@/lib/hooks/use-move-with-undo";
import { useUpdateThread } from "@/lib/queries/threads";
import type { MoveTarget, ThreadFolder } from "@/lib/types/api";

export function useBulkActions(folder: ThreadFolder, selection: ThreadSelection) {
  const moveWithUndo = useMoveWithUndo();
  const update = useUpdateThread();

  const moveSelected = (to: MoveTarget) => {
    moveWithUndo(
      selection.selected.map((summary) => ({ threadId: summary.id, summary })),
      to,
      folder,
    );
    selection.clear();
  };

  return {
    archive:
      folder === "archive"
        ? undefined
        : () => {
            moveSelected("archive");
          },
    trash:
      folder === "trash"
        ? undefined
        : () => {
            moveSelected("trash");
          },
    toggleRead: () => {
      const read = selection.selected.some((thread) => thread.unreadCount > 0);

      for (const thread of selection.selected) {
        update.mutate({ params: { path: { threadId: thread.id } }, body: { read } });
      }

      selection.clear();
    },
  };
}
