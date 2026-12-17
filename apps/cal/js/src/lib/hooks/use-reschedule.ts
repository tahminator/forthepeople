import { useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "@forthepeople/ui/lib/errors";

import { draftToFormState, formStateToBody } from "@/lib/draft-fields";
import type { DragTarget } from "@/lib/hooks/use-event-drag";
import { useCreateDraft, useDeleteDraft, useSaveDraft, useUpdateDraft } from "@/lib/queries/drafts";
import { useOptimisticEvents } from "@/lib/queries/optimistic-events";
import type { Calendar, Event } from "@/lib/types/api";

export interface PendingMove {
  event: Event;
  start: Date;
  end: Date;
  rollback: () => void;
}

export function useReschedule(calendars: readonly Calendar[]) {
  const [pending, setPending] = useState<PendingMove | null>(null);
  const createDraft = useCreateDraft();
  const updateDraft = useUpdateDraft();
  const saveDraft = useSaveDraft();
  const deleteDraft = useDeleteDraft();
  const cache = useOptimisticEvents();

  const commit = async (move: PendingMove, sendUpdates: boolean) => {
    setPending(null);

    const draft = await createDraft
      .mutateAsync({ body: { mode: "edit", eventId: move.event.id, scope: "instance" } })
      .catch((error: unknown) => {
        move.rollback();
        toast.error("Couldn’t move event", { description: errorMessage(error) });
      });

    if (draft === undefined) {
      return;
    }

    try {
      const body = formStateToBody(
        { ...draftToFormState(draft), sendUpdates },
        draft,
        draft.version,
      );
      const updated = await updateDraft.mutateAsync({
        params: { path: { draftId: draft.id } },
        body: { ...body, start: move.start.toISOString(), end: move.end.toISOString() },
      });

      await saveDraft.mutateAsync({ params: { path: { draftId: updated.id } } });
      toast.success("Event moved");
    } catch (error) {
      move.rollback();
      deleteDraft.mutate({ params: { path: { draftId: draft.id } } });
      toast.error("Couldn’t move event", { description: errorMessage(error) });
    }
  };

  const writable = new Set(calendars.filter((item) => item.writable).map((item) => item.id));

  return {
    pending,
    handlerFor: (event: Event) =>
      writable.has(event.calendarId) && !event.allDay
        ? (moved: Event, target: DragTarget) => {
            setPending({
              event: moved,
              start: target.start,
              end: target.end,
              rollback: cache.patch(moved.id, {
                start: target.start.toISOString(),
                end: target.end.toISOString(),
              }),
            });
          }
        : undefined,
    cancel: () => {
      pending?.rollback();
      setPending(null);
    },
    confirm: (sendUpdates: boolean) => {
      if (pending !== null) {
        void commit(pending, sendUpdates);
      }
    },
  };
}
