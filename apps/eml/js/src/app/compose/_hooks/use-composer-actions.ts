import { toast } from "sonner";

import { useCloseComposer } from "@/app/compose/_hooks/use-close-composer";
import { useDeleteDraft, useScheduleSend } from "@/lib/queries/drafts";

interface EditorHandle {
  flush: () => Promise<boolean>;
  dispose: () => void;
}

export function useComposerActions(draftId: string, editor: EditorHandle) {
  const close = useCloseComposer();
  const remove = useDeleteDraft();
  const scheduleSend = useScheduleSend();

  return {
    keep: async () => {
      await editor.flush();

      close();
    },
    discard: () => {
      editor.dispose();
      remove.mutate(
        { params: { path: { draftId } } },
        {
          onError: () => {
            toast.error("Couldn’t delete the draft");
          },
        },
      );
      close();
    },
    send: async () => {
      const saved = await editor.flush();

      if (!saved) {
        toast.error("Couldn’t save the draft, so it wasn’t sent");

        return;
      }

      scheduleSend(draftId);
      close();
    },
  };
}
