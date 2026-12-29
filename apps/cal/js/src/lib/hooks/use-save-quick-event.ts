import { allDayRange, draftSummary, formStateToBody } from "@/lib/draft-fields";
import { useCreateDraft, useSaveDraft, useUpdateDraft } from "@/lib/queries/drafts";
import { placeholderEvent, useOptimisticEvents } from "@/lib/queries/optimistic-events";
import type { QuickDraft } from "@/lib/quick-draft";

function placeholderFor(quick: QuickDraft) {
  const { form } = quick;
  const range = form.allDay ? allDayRange(form, quick.start) : quick;

  return placeholderEvent({
    start: range.start,
    end: range.end,
    summary: draftSummary(form) || "New event",
    allDay: form.allDay,
    eventType: form.eventType,
  });
}

export function useSaveQuickEvent() {
  const createDraft = useCreateDraft();
  const updateDraft = useUpdateDraft();
  const saveDraft = useSaveDraft();
  const cache = useOptimisticEvents();

  const saveEvent = async (quick: QuickDraft, calendarId: string) => {
    const rollback = cache.insert(placeholderFor(quick));

    try {
      const created = await createDraft.mutateAsync({
        body: {
          mode: "new",
          ...(calendarId === "" ? {} : { calendarId }),
          start: quick.start.toISOString(),
          end: quick.end.toISOString(),
          allDay: false,
          timeZone: quick.form.timeZone,
          eventType: quick.form.eventType,
        },
      });
      const stored = await updateDraft.mutateAsync({
        params: { path: { draftId: created.id } },
        body: formStateToBody(
          { ...quick.form, summary: draftSummary(quick.form), calendarId },
          created,
          created.version,
        ),
      });

      await saveDraft.mutateAsync({ params: { path: { draftId: stored.id } } });
    } catch (error) {
      rollback();
      throw error;
    }
  };

  return { saveEvent, saving: createDraft.isPending || updateDraft.isPending };
}
