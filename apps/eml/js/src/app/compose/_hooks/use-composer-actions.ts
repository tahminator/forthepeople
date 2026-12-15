import { useState } from "react";
import { toast } from "sonner";

import { useCloseComposer } from "@/app/compose/_hooks/use-close-composer";
import { sendToastId, showPreparingSend } from "@/lib/pending-send";
import { useDeleteDraft, useScheduleSend } from "@/lib/queries/drafts";

interface EditorHandle {
  flush: () => Promise<boolean>;
  dispose: () => void;
}

export function useComposerActions(draftId: string, editor: EditorHandle) {
  const [sending, setSending] = useState(false);
  const close = useCloseComposer();
  const remove = useDeleteDraft();
  const scheduleSend = useScheduleSend();

  return {
    sending,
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
      if (sending) {
        return;
      }

      setSending(true);
      showPreparingSend(draftId);

      const saved = await editor.flush();

      if (!saved) {
        setSending(false);
        toast.error("Couldn’t save the draft, so it wasn’t sent", { id: sendToastId(draftId) });

        return;
      }

      scheduleSend(draftId);
      close();
    },
  };
}
