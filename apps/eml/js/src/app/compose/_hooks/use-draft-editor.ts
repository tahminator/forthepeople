import { useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "@forthepeople/ui/lib/errors";

import { initialFields, isBlank } from "@/app/compose/_hooks/draft-fields";
import type { DraftFields } from "@/app/compose/_hooks/draft-fields";
import { useDraftSaver } from "@/app/compose/_hooks/use-draft-saver";
import { useSignatures } from "@/lib/hooks/use-signatures";
import { useLatestDraft } from "@/lib/queries/drafts";
import { applyInitialSignature, htmlPlainText, swapSignature } from "@/lib/signatures";
import type { Draft } from "@/lib/types/api";

interface EditorView {
  fields: DraftFields;
  touched: boolean;
  seed: number;
  seedHtml: string;
}

function createView(draft: Draft, signature: string): EditorView {
  const base = initialFields(draft);

  if (draft.version !== 1 || signature.trim() === "") {
    return { fields: base, touched: false, seed: 0, seedHtml: base.html };
  }

  const applied = applyInitialSignature({
    html: base.html,
    text: base.text,
    signature,
    isNew: draft.mode === "new",
  });
  const fields = { ...base, html: applied.html, text: applied.text };

  return { fields, touched: false, seed: 0, seedHtml: fields.html };
}

function nextEditorView(
  current: EditorView,
  patch: Partial<DraftFields>,
  getSignature: (mailboxId: string) => string,
): EditorView {
  const fields = { ...current.fields, ...patch };

  if (patch.mailboxId === undefined || patch.mailboxId === current.fields.mailboxId) {
    return { ...current, fields, touched: true };
  }

  const prevSig = getSignature(current.fields.mailboxId);
  const nextSig = getSignature(patch.mailboxId);
  const swappedHtml = swapSignature(fields.html, prevSig, nextSig);

  if (swappedHtml === fields.html) {
    return { ...current, fields, touched: true };
  }

  const text = htmlPlainText(swappedHtml);
  const html = text.length === 0 ? "" : swappedHtml;

  return {
    fields: { ...fields, html, text },
    touched: true,
    seed: current.seed + 1,
    seedHtml: html,
  };
}

export function useDraftEditor(draft: Draft) {
  const saver = useDraftSaver(draft);
  const loadLatest = useLatestDraft();
  const { getSignature } = useSignatures();
  const [view, setView] = useState(() => createView(draft, getSignature(draft.mailboxId)));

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
    signature: getSignature(view.fields.mailboxId),
    status: saver.status,
    conflict: saver.conflict,
    flush: saver.flush,
    dispose: saver.dispose,
    setFields: (patch: Partial<DraftFields>) => {
      const next = nextEditorView(view, patch, getSignature);

      saver.mark(next.fields);
      setView(next);
    },
    keepMine: () => resolve(true),
    loadTheirs: () => resolve(false),
    hasContent: (attachments: number) =>
      attachments > 0 ||
      (draft.mode === "new"
        ? !isBlank(view.fields, getSignature(view.fields.mailboxId))
        : view.touched || draft.version > 1),
  };
}
