import { useState } from "react";
import { toast } from "sonner";

import { initialFields, isBlank } from "@/app/compose/_hooks/draft-fields";
import type { DraftFields } from "@/app/compose/_hooks/draft-fields";
import { useDraftSaver } from "@/app/compose/_hooks/use-draft-saver";
import { errorMessage } from "@/lib/errors";
import { useLatestDraft } from "@/lib/queries/drafts";
import type { Draft } from "@/lib/types/api";

interface EditorView {
  fields: DraftFields;
  touched: boolean;
  seed: number;
  seedHtml: string;
}

function createView(draft: Draft): EditorView {
  const fields = initialFields(draft);

  return { fields, touched: false, seed: 0, seedHtml: fields.html };
}

export function useDraftEditor(draft: Draft) {
  const saver = useDraftSaver(draft);
  const loadLatest = useLatestDraft();
  const [view, setView] = useState(() => createView(draft));

  const resolve = async (keepMine: boolean) => {
    try {
      const latest = await loadLatest(draft.id);

      if (keepMine) {
        await saver.resume(latest, view.fields);

        return;
      }

      const theirs = initialFields(latest);

      await saver.resume(latest, null);
      setView((current) => ({
        fields: theirs,
        touched: false,
        seed: current.seed + 1,
        seedHtml: theirs.html,
      }));
    } catch (error) {
      toast.error(errorMessage(error));
    }
  };

  return {
    ...view,
    status: saver.status,
    conflict: saver.conflict,
    flush: saver.flush,
    dispose: saver.dispose,
    setFields: (patch: Partial<DraftFields>) => {
      const fields = { ...view.fields, ...patch };

      saver.mark(fields);
      setView((current) => ({ ...current, fields, touched: true }));
    },
    keepMine: () => resolve(true),
    loadTheirs: () => resolve(false),
    hasContent: (attachments: number) =>
      attachments > 0 ||
      (draft.mode === "new" ? !isBlank(view.fields) : view.touched || draft.version > 1),
  };
}
