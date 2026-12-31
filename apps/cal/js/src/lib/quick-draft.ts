import { HOUR_MS, formatDateParam } from "@/lib/calendar-time";
import {
  fromInputValue,
  newEventFormState,
  withEventType,
  withTimedRange,
} from "@/lib/draft-fields";
import type { DraftEventType, DraftFormState } from "@/lib/draft-fields";
import type { Event, Task } from "@/lib/types/api";

export interface QuickTask {
  due: string;
  listKey: string;
}

export type QuickSource = { kind: "event"; event: Event } | { kind: "task"; task: Task };

export interface QuickDraft {
  start: Date;
  end: Date;
  form: DraftFormState;
  task: QuickTask | null;
  source: QuickSource | null;
}

export type QuickCreateType = DraftEventType | "task";

interface QuickDefaults {
  calendarId: string;
  listKey: string;
  outOfOfficeCalendars: readonly { id: string }[];
}

export function quickCreateType(draft: QuickDraft): QuickCreateType {
  return draft.task === null ? draft.form.eventType : "task";
}

function timedRange(form: DraftFormState, prev: QuickDraft): { start: Date; end: Date } {
  if (form.allDay) {
    return { start: prev.start, end: prev.end };
  }

  const start = new Date(fromInputValue(form.startValue, false, prev.start.toISOString()));
  const end = new Date(fromInputValue(form.endValue, false, prev.end.toISOString()));

  return end > start ? { start, end } : { start, end: new Date(start.getTime() + HOUR_MS) };
}

export function gridDraft(draft: QuickDraft | null): QuickDraft | null {
  return draft === null || draft.task !== null || draft.form.allDay ? null : draft;
}

export function withForm(prev: QuickDraft, form: DraftFormState): QuickDraft {
  return { ...prev, ...timedRange(form, prev), form };
}

export function withSlot(prev: QuickDraft | null, start: Date, end: Date): QuickDraft {
  if (prev === null) {
    return { start, end, task: null, source: null, form: newEventFormState(start, end) };
  }

  return {
    start,
    end,
    source: prev.source,
    task: prev.task === null ? null : { ...prev.task, due: formatDateParam(start) },
    form: withTimedRange({ ...prev.form, allDay: false }, start, end),
  };
}

export function withQuickType(
  prev: QuickDraft,
  type: QuickCreateType,
  defaults: QuickDefaults,
): QuickDraft {
  if (type === "task") {
    return {
      ...prev,
      task: { due: prev.form.startValue.slice(0, 10), listKey: defaults.listKey },
    };
  }

  return {
    ...prev,
    task: null,
    form: withEventType(
      { ...prev.form, calendarId: prev.form.calendarId || defaults.calendarId },
      type,
      defaults.outOfOfficeCalendars,
    ),
  };
}
