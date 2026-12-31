import { useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "@forthepeople/ui/lib/errors";

import { HOUR_MS } from "@/lib/calendar-time";
import type { DraftFormState } from "@/lib/draft-fields";
import { useNewEventCalendars } from "@/lib/hooks/use-new-event-calendars";
import { useSaveQuickDraft } from "@/lib/hooks/use-save-quick-draft";
import { newEventStart } from "@/lib/new-event-start";
import { gridDraft, withForm, withQuickType, withSlot } from "@/lib/quick-draft";
import type { QuickCreateType, QuickDraft, QuickTask } from "@/lib/quick-draft";

export function useQuickCreateState() {
  const { taskLists, defaultListKey, saveDraft, saving } = useSaveQuickDraft();
  const { calendars, outOfOfficeCalendars, defaultCalendarId } = useNewEventCalendars();
  const [draft, setDraft] = useState<QuickDraft | null>(null);
  const defaults = {
    calendarId: defaultCalendarId,
    listKey: defaultListKey,
    outOfOfficeCalendars,
  };

  const update = (change: (prev: QuickDraft) => QuickDraft) => {
    setDraft((prev) => (prev === null ? prev : change(prev)));
  };

  const save = async (pending: QuickDraft) => {
    if (pending.task !== null && pending.form.summary.trim() === "") {
      toast.error("Give the task a title");

      return;
    }

    setDraft(null);

    try {
      await saveDraft(pending, pending.form.calendarId || defaultCalendarId);
    } catch (error) {
      setDraft(pending);
      toast.error(pending.task === null ? "Couldn’t save event" : "Couldn’t save task", {
        description: errorMessage(error),
      });
    }
  };

  return {
    draft,
    gridDraft: gridDraft(draft),
    busy: saving,
    calendars,
    outOfOfficeCalendars,
    taskLists,
    defaultListKey,
    calendarId: draft === null ? "" : draft.form.calendarId || defaultCalendarId,
    begin: (start: Date, end = new Date(start.getTime() + HOUR_MS)) => {
      setDraft((prev) => ({ ...withSlot(prev, start, end), timed: true }));
    },
    beginOn: (date: Date, today: Date, type: QuickCreateType = "default") => {
      const start = newEventStart(date, today, Date.now());
      const slot = withSlot(null, start, new Date(start.getTime() + HOUR_MS));

      setDraft((prev) => {
        if (prev === null) {
          return withQuickType(slot, type, defaults);
        }

        return prev.task === null
          ? { ...withSlot(prev, slot.start, slot.end), timed: prev.timed }
          : prev;
      });
    },
    convert: (next: QuickDraft) => {
      setDraft(next);
    },
    setType: (type: QuickCreateType) => {
      update((prev) => withQuickType(prev, type, defaults));
    },
    setTask: (task: QuickTask) => {
      update((prev) => ({ ...prev, task }));
    },
    setRange: (start: Date, end: Date) => {
      update((prev) => withSlot(prev, start, end));
    },
    setForm: (form: DraftFormState) => {
      update((prev) => withForm(prev, form));
    },
    cancel: () => {
      setDraft(null);
    },
    save: () => {
      if (draft !== null) {
        void save(draft);
      }
    },
  };
}

export type QuickCreate = ReturnType<typeof useQuickCreateState>;
