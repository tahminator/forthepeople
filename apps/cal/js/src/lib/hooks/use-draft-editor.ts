import { useEffect, useRef, useState } from "react";
import type { Dispatch, RefObject, SetStateAction } from "react";
import { useNavigate } from "react-router";
import { toast } from "sonner";

import { draftToFormState, formStateToBody } from "@/lib/draft-fields";
import type { DraftFormState } from "@/lib/draft-fields";
import { errorMessage, problemStatus } from "@/lib/errors";
import { useDebouncedValue } from "@/lib/hooks/use-debounced-value";
import { useDeleteDraft, useDraft, useSaveDraft, useUpdateDraft } from "@/lib/queries/drafts";
import type { EventDraft } from "@/lib/types/api";

const autosaveDelayMs = 600;

interface EditorState {
  draftId: string;
  form: DraftFormState;
  version: number;
  dirty: boolean;
  conflictOpen: boolean;
}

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

  useEffect(() => {
    if (debounced === null || !debounced.dirty || loaded === undefined || savingLock.current) {
      return;
    }

    updateDraft.mutate(
      {
        params: { path: { draftId: loaded.id } },
        body: formStateToBody(debounced.form, loaded, debounced.version),
      },
      {
        onSuccess: (updated) => {
          setEditor((prev) =>
            prev === null ? prev : { ...prev, dirty: false, version: updated.version },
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
  }, [debounced, loaded, savingLock, setEditor, updateDraft]);

  return updateDraft;
}

export function useDraftEditor(draftId: string) {
  const navigate = useNavigate();
  const draft = useDraft(draftId);
  const saveDraft = useSaveDraft();
  const deleteDraft = useDeleteDraft();
  const [editor, setEditor] = useState<EditorState | null>(null);
  const savingLock = useRef(false);
  const loaded = draft.data;
  const activeEditor = resolveActiveEditor(loaded, editor);
  const updateDraft = useAutosaveDraft({ loaded, activeEditor, savingLock, setEditor });

  const save = async () => {
    if (loaded === undefined || activeEditor === null) {
      return;
    }

    savingLock.current = true;

    try {
      const updated = await updateDraft.mutateAsync({
        params: { path: { draftId: loaded.id } },
        body: formStateToBody(activeEditor.form, loaded, activeEditor.version),
      });
      const event = await saveDraft.mutateAsync({ params: { path: { draftId: updated.id } } });

      await navigate(event.id === "" ? "/" : `/events/${event.id}`, { replace: true });
    } catch (error) {
      if (problemStatus(error) === 409) {
        setEditor((prev) => (prev === null ? prev : { ...prev, conflictOpen: true }));
      } else {
        toast.error("Couldn’t save event", { description: errorMessage(error) });
      }
    } finally {
      savingLock.current = false;
    }
  };

  return {
    draft,
    loaded,
    editor: activeEditor,
    saving: saveDraft.isPending,
    autoSaving: updateDraft.isPending,
    deleting: deleteDraft.isPending,
    onChange: (form: DraftFormState) => {
      if (activeEditor !== null) {
        setEditor({ ...activeEditor, form, dirty: true });
      }
    },
    onSave: () => {
      void save();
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
