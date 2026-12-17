import type { ThreadSelection } from "@/app/_hooks/use-thread-selection";
import { isBin, requestDeleteForever } from "@/lib/delete-forever";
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
      folder === "archive" || folder === "trash" || folder === "spam"
        ? undefined
        : () => {
            moveSelected("archive");
          },
    restore:
      folder === "archive" || folder === "trash" || folder === "spam"
        ? () => {
            moveSelected("inbox");
          }
        : undefined,
    trash: isBin(folder)
      ? () => {
          requestDeleteForever(
            selection.selected.map((summary) => summary.id),
            selection.clear,
          );
        }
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
