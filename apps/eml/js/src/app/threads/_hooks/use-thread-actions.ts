import { useLocation, useNavigate } from "react-router";

import { isBin, requestDeleteForever } from "@/lib/delete-forever";
import { useMoveWithUndo } from "@/lib/hooks/use-move-with-undo";
import { isThreadFolder } from "@/lib/mail-folders";
import { useUpdateThread } from "@/lib/queries/threads";
import type { MoveTarget, Thread, ThreadFolder } from "@/lib/types/api";

function stateFolder(state: unknown): ThreadFolder | null {
  if (typeof state !== "object" || state === null || !("folder" in state)) {
    return null;
  }

  return typeof state.folder === "string" && isThreadFolder(state.folder) ? state.folder : null;
}

export function useThreadActions(thread: Thread) {
  const update = useUpdateThread();
  const moveWithUndo = useMoveWithUndo();
  const navigate = useNavigate();
  const location = useLocation();
  const folder = stateFolder(location.state);
  const params = { path: { threadId: thread.id } };
  const restorable = folder === "archive" || folder === "trash" || folder === "spam";

  const leave = () => {
    if (location.key === "default") {
      void navigate("/", { replace: true });
    } else {
      void navigate(-1);
    }
  };

  const moveAway = (to: MoveTarget) => {
    moveWithUndo([{ threadId: thread.id }], to, folder);
    leave();
  };

  return {
    folder,
    toggleStar: () => {
      update.mutate({ params, body: { starred: !thread.isStarred } });
    },
    markUnread: () => {
      update.mutate({ params, body: { read: false } });
      leave();
    },
    markRead: () => {
      update.mutate({ params, body: { read: true } });
    },
    archive: restorable
      ? undefined
      : () => {
          moveAway("archive");
        },
    restore: restorable
      ? () => {
          moveAway("inbox");
        }
      : undefined,
    trash: isBin(folder)
      ? () => {
          requestDeleteForever([thread.id], leave);
        }
      : () => {
          moveAway("trash");
        },
    leave,
  };
}
