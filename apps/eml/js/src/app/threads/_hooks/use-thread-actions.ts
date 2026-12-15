import { useLocation, useNavigate } from "react-router";
import { toast } from "sonner";

import { useMoveThread, useUpdateThread } from "@/lib/queries/threads";
import type { MoveTarget, Thread } from "@/lib/types/api";

const movedLabel: Record<MoveTarget, string> = {
  inbox: "Moved to Inbox",
  archive: "Archived",
  trash: "Moved to Trash",
  spam: "Moved to Spam",
};

export function useThreadActions(thread: Thread) {
  const update = useUpdateThread();
  const move = useMoveThread();
  const navigate = useNavigate();
  const location = useLocation();
  const params = { path: { threadId: thread.id } };

  const leave = () => {
    if (location.key === "default") {
      void navigate("/", { replace: true });
    } else {
      void navigate(-1);
    }
  };

  const moveAway = (to: MoveTarget) => {
    move.mutate(
      { threadId: thread.id, to },
      {
        onSuccess: () => {
          toast(movedLabel[to], {
            action: {
              label: "Undo",
              onClick: () => {
                move.mutate({ threadId: thread.id, to: "inbox" });
              },
            },
          });
        },
        onError: () => {
          toast.error("Couldn’t move that conversation");
        },
      },
    );
    leave();
  };

  return {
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
    archive: () => {
      moveAway("archive");
    },
    trash: () => {
      moveAway("trash");
    },
  };
}
