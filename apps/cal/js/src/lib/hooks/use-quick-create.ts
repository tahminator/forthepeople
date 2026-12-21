import { useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "@forthepeople/ui/lib/errors";

import { HOUR_MS } from "@/lib/calendar-time";
import {
  allDayRange,
  draftSummary,
  formStateToBody,
  fromInputValue,
  newEventFormState,
  withEventType,
  withTimedRange,
} from "@/lib/draft-fields";
import type { DraftEventType, DraftFormState } from "@/lib/draft-fields";
import { useNewEventCalendars } from "@/lib/hooks/use-new-event-calendars";
import { newEventStart } from "@/lib/new-event-start";
import { useCreateDraft, useSaveDraft, useUpdateDraft } from "@/lib/queries/drafts";
import { placeholderEvent, useOptimisticEvents } from "@/lib/queries/optimistic-events";
import type { EventDraft } from "@/lib/types/api";

export interface QuickDraft {
  start: Date;
  end: Date;
  form: DraftFormState;
}

function timedRange(form: DraftFormState, prev: QuickDraft): { start: Date; end: Date } {
  if (form.allDay) {
    return { start: prev.start, end: prev.end };
  }

  const start = new Date(fromInputValue(form.startValue, false, prev.start.toISOString()));
  const end = new Date(fromInputValue(form.endValue, false, prev.end.toISOString()));

  return end > start ? { start, end } : { start, end: new Date(start.getTime() + HOUR_MS) };
}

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

function usePersistQuickDraft() {
  const createDraft = useCreateDraft();
  const updateDraft = useUpdateDraft();

  const persist = async (quick: QuickDraft, calendarId: string): Promise<EventDraft> => {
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

    return updateDraft.mutateAsync({
      params: { path: { draftId: created.id } },
      body: formStateToBody(
        { ...quick.form, summary: draftSummary(quick.form), calendarId },
        created,
        created.version,
      ),
    });
  };

  return { persist, persisting: createDraft.isPending || updateDraft.isPending };
}

export function useQuickCreateState() {
  const { persist, persisting } = usePersistQuickDraft();
  const saveDraft = useSaveDraft();
  const cache = useOptimisticEvents();
  const { calendars, outOfOfficeCalendars, defaultCalendarId } = useNewEventCalendars();
  const [draft, setDraft] = useState<QuickDraft | null>(null);

  const save = async () => {
    if (draft === null) {
      return;
    }

    const pending = draft;
    const rollback = cache.insert(placeholderFor(pending));

    setDraft(null);

    try {
      const stored = await persist(pending, pending.form.calendarId || defaultCalendarId);

      await saveDraft.mutateAsync({ params: { path: { draftId: stored.id } } });
    } catch (error) {
      rollback();
      setDraft(pending);
      toast.error("Couldn’t save event", { description: errorMessage(error) });
    }
  };

  const begin = (start: Date, end = new Date(start.getTime() + HOUR_MS)) => {
    setDraft((prev) => ({
      start,
      end,
      form:
        prev === null
          ? newEventFormState(start, end)
          : withTimedRange({ ...prev.form, allDay: false }, start, end),
    }));
  };

  const setType = (eventType: DraftEventType) => {
    setDraft((prev) =>
      prev === null
        ? prev
        : {
            ...prev,
            form: withEventType(
              { ...prev.form, calendarId: prev.form.calendarId || defaultCalendarId },
              eventType,
              outOfOfficeCalendars,
            ),
          },
    );
  };

  return {
    draft,
    busy: persisting,
    calendars,
    outOfOfficeCalendars,
    setType,
    calendarId: draft === null ? "" : draft.form.calendarId || defaultCalendarId,
    begin,
    beginOn: (date: Date, today: Date) => {
      begin(newEventStart(date, today, Date.now()));
    },
    setRange: (start: Date, end: Date) => {
      setDraft((prev) =>
        prev === null ? prev : { start, end, form: withTimedRange(prev.form, start, end) },
      );
    },
    setForm: (form: DraftFormState) => {
      setDraft((prev) => (prev === null ? prev : { ...timedRange(form, prev), form }));
    },
    cancel: () => {
      setDraft(null);
    },
    save: () => {
      void save();
    },
  };
}

export type QuickCreate = ReturnType<typeof useQuickCreateState>;
