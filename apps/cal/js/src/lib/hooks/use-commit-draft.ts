import type { Dispatch, RefObject, SetStateAction } from "react";
import { useNavigate } from "react-router";
import { toast } from "sonner";

import { errorMessage, problemStatus } from "@forthepeople/ui/lib/errors";

import { latestVersion } from "@/lib/draft-editor-state";
import type { EditorState } from "@/lib/draft-editor-state";
import { formStateToBody } from "@/lib/draft-fields";
import { useSaveDraft } from "@/lib/queries/drafts";
import type { useUpdateDraft } from "@/lib/queries/drafts";
import { useOptimisticEvents } from "@/lib/queries/optimistic-events";
import type { EventDraft, UpdateDraftBody } from "@/lib/types/api";

interface CommitDraftOptions {
  loaded: EventDraft | undefined;
  editor: EditorState | null;
  savingLockRef: RefObject<boolean>;
  setEditor: Dispatch<SetStateAction<EditorState | null>>;
  updateDraft: ReturnType<typeof useUpdateDraft>;
}

function patchEdited(
  cache: ReturnType<typeof useOptimisticEvents>,
  loaded: EventDraft,
  body: UpdateDraftBody,
) {
  const eventId = loaded.mode === "edit" ? loaded.eventId : undefined;

  if (eventId === undefined) {
    return { eventId, rollback: undefined };
  }

  return {
    eventId,
    rollback: cache.patch(eventId, {
      summary: body.summary,
      description: body.description,
      location: body.location,
      start: body.start,
      end: body.end,
      allDay: body.allDay,
    }),
  };
}

function reportFailure(
  error: unknown,
  canResolve: boolean,
  setEditor: Dispatch<SetStateAction<EditorState | null>>,
) {
  if (problemStatus(error) === 409 && canResolve) {
    setEditor((prev) => (prev === null ? prev : { ...prev, conflictOpen: true }));
  } else {
    toast.error("Couldn’t save event", { description: errorMessage(error) });
  }
}

export function useCommitDraft({
  loaded,
  editor,
  savingLockRef,
  setEditor,
  updateDraft,
}: CommitDraftOptions) {
  const navigate = useNavigate();
  const saveDraft = useSaveDraft();
  const cache = useOptimisticEvents();

  const run = async () => {
    if (loaded === undefined || editor === null) {
      return;
    }

    const body = formStateToBody(editor.form, loaded, latestVersion(editor, loaded));
    const { eventId, rollback } = patchEdited(cache, loaded, body);

    savingLockRef.current = true;

    if (eventId !== undefined) {
      void navigate(`/events/${eventId}`, { replace: true });
    }

    try {
      const updated = await updateDraft.mutateAsync({
        params: { path: { draftId: loaded.id } },
        body,
      });
      const event = await saveDraft.mutateAsync({ params: { path: { draftId: updated.id } } });

      if (eventId === undefined) {
        await navigate(event.id === "" ? "/" : `/events/${event.id}`, { replace: true });
      }
    } catch (error) {
      rollback?.();
      reportFailure(error, eventId === undefined, setEditor);
    } finally {
      savingLockRef.current = false;
    }
  };

  return { run, saving: saveDraft.isPending };
}
