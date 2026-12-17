import { useEffect, useRef, useState } from "react";
import type { Dispatch, RefObject, SetStateAction } from "react";
import { useNavigate } from "react-router";
import { toast } from "sonner";

import { errorMessage, problemStatus } from "@forthepeople/ui/lib/errors";
import { useDebouncedValue } from "@forthepeople/ui/lib/hooks/use-debounced-value";

import { latestVersion } from "@/lib/draft-editor-state";
import type { EditorState } from "@/lib/draft-editor-state";
import { draftToFormState, formStateToBody } from "@/lib/draft-fields";
import type { DraftFormState } from "@/lib/draft-fields";
import { useCommitDraft } from "@/lib/hooks/use-commit-draft";
import { useDeleteDraft, useDraft, useUpdateDraft } from "@/lib/queries/drafts";
import type { EventDraft } from "@/lib/types/api";

const autosaveDelayMs = 600;

function resolveActiveEditor(
  loaded: EventDraft | undefined,
  editor: EditorState | null,
): EditorState | null {
  if (loaded === undefined) {
    return null;
  }

  if (editor !== null && editor.draftId === loaded.id) {
    return editor;
  }

  return {
    draftId: loaded.id,
    form: draftToFormState(loaded),
    version: loaded.version,
    dirty: false,
    conflictOpen: false,
  };
}

function useAutosaveDraft({
  loaded,
  activeEditor,
  savingLock,
  setEditor,
}: {
  loaded: EventDraft | undefined;
  activeEditor: EditorState | null;
  savingLock: RefObject<boolean>;
  setEditor: Dispatch<SetStateAction<EditorState | null>>;
}) {
  const updateDraft = useUpdateDraft();
  const debounced = useDebouncedValue(activeEditor, autosaveDelayMs);
  const sent = useRef<EditorState | null>(null);
  const pending = updateDraft.isPending;

  useEffect(() => {
    if (
      debounced === null ||
      !debounced.dirty ||
      loaded === undefined ||
      savingLock.current ||
      pending ||
      sent.current === debounced
    ) {
      return;
    }

    sent.current = debounced;
    updateDraft.mutate(
      {
        params: { path: { draftId: loaded.id } },
        body: formStateToBody(debounced.form, loaded, latestVersion(debounced, loaded)),
      },
      {
        onSuccess: (updated) => {
          setEditor((prev) =>
            prev === null
              ? prev
              : {
                  ...prev,
                  dirty: prev.form !== debounced.form,
                  version: updated.version,
                },
          );
        },
        onError: (error) => {
          if (problemStatus(error) === 409) {
            setEditor((prev) => (prev === null ? prev : { ...prev, conflictOpen: true }));

            return;
          }

          toast.error("Couldn’t autosave draft", { description: errorMessage(error) });
        },
      },
    );
  }, [debounced, loaded, pending, savingLock, setEditor, updateDraft]);

  return updateDraft;
}

export function useDraftEditor(draftId: string) {
  const navigate = useNavigate();
  const draft = useDraft(draftId);
  const deleteDraft = useDeleteDraft();
  const [editor, setEditor] = useState<EditorState | null>(null);
  const savingLock = useRef(false);
  const loaded = draft.data;
  const activeEditor = resolveActiveEditor(loaded, editor);
  const updateDraft = useAutosaveDraft({ loaded, activeEditor, savingLock, setEditor });

  const save = useCommitDraft({
    loaded,
    editor: activeEditor,
    savingLockRef: savingLock,
    setEditor,
    updateDraft,
  });

  return {
    draft,
    loaded,
    editor: activeEditor,
    saving: save.saving,
    autoSaving: updateDraft.isPending,
    deleting: deleteDraft.isPending,
    onChange: (form: DraftFormState) => {
      if (activeEditor !== null) {
        setEditor({ ...activeEditor, form, dirty: true });
      }
    },
    onSave: () => {
      void save.run();
    },
    onDelete: () => {
      if (loaded !== undefined) {
        deleteDraft.mutate(
          { params: { path: { draftId: loaded.id } } },
          {
            onSuccess: () => {
              void navigate(-1);
            },
            onError: (error) => {
              toast.error("Couldn’t discard draft", { description: errorMessage(error) });
            },
          },
        );
      }
    },
    setConflictOpen: (open: boolean) => {
      setEditor((prev) => (prev === null ? prev : { ...prev, conflictOpen: open }));
    },
    reloadDraft: async () => {
      const result = await draft.refetch();

      if (result.data !== undefined) {
        setEditor({
          draftId: result.data.id,
          form: draftToFormState(result.data),
          version: result.data.version,
          dirty: false,
          conflictOpen: false,
        });
      }
    },
  };
}
