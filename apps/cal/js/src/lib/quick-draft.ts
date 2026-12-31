import { HOUR_MS, MINUTE_MS } from "@/lib/calendar-time";
import type { DateRange } from "@/lib/calendar-time";
import {
  fromInputValue,
  newEventFormState,
  withEventType,
  withTimedRange,
} from "@/lib/draft-fields";
import type { DraftEventType, DraftFormState } from "@/lib/draft-fields";
import { TASK_MINUTES, taskStart } from "@/lib/tasks";
import type { TaskWhen } from "@/lib/tasks";
import type { Event, Task } from "@/lib/types/api";

export interface QuickTask extends TaskWhen {
  listKey: string;
}

export type QuickSource = { kind: "event"; event: Event } | { kind: "task"; task: Task };

export interface QuickDraft {
  start: Date;
  end: Date;
  form: DraftFormState;
  task: QuickTask | null;
  source: QuickSource | null;
  timed: boolean;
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

export function gridDraft(draft: QuickDraft | null): DateRange | null {
  if (draft === null) {
    return null;
  }

  if (draft.task === null) {
    return draft.form.allDay ? null : draft;
  }

  const start = taskStart(draft.task);

  return start === null
    ? null
    : { start, end: new Date(start.getTime() + TASK_MINUTES * MINUTE_MS) };
}

function whenOf(form: DraftFormState, timed: boolean): TaskWhen {
  return {
    due: form.startValue.slice(0, 10),
    time: timed && !form.allDay ? form.startValue.slice(11, 16) : "",
  };
}

export function withForm(prev: QuickDraft, form: DraftFormState): QuickDraft {
  const timed = prev.timed || form.startValue !== prev.form.startValue;

  return { ...prev, ...timedRange(form, prev), form, timed };
}

export function withSlot(prev: QuickDraft | null, start: Date, end: Date): QuickDraft {
  if (prev === null) {
    return {
      start,
      end,
      task: null,
      source: null,
      timed: false,
      form: newEventFormState(start, end),
    };
  }

  const form = withTimedRange({ ...prev.form, allDay: false }, start, end);

  return {
    ...prev,
    start,
    end,
    form,
    timed: true,
    task: prev.task === null ? null : { ...prev.task, ...whenOf(form, true) },
  };
}

function rangeFromTask(prev: QuickDraft): QuickDraft {
  if (prev.task === null || prev.task.due === "") {
    return prev;
  }

  const start = taskStart({
    due: prev.task.due,
    time: prev.task.time || prev.form.startValue.slice(11, 16) || "09:00",
  });

  if (start === null || prev.form.allDay) {
    return prev;
  }

  const end = new Date(start.getTime() + prev.end.getTime() - prev.start.getTime());

  return {
    ...prev,
    start,
    end,
    form: withTimedRange(prev.form, start, end),
    timed: prev.task.time !== "",
  };
}

export function withQuickType(
  prev: QuickDraft,
  type: QuickCreateType,
  defaults: QuickDefaults,
): QuickDraft {
  if (type === quickCreateType(prev)) {
    return prev;
  }

  if (type === "task") {
    return { ...prev, task: { ...whenOf(prev.form, prev.timed), listKey: defaults.listKey } };
  }

  const next = rangeFromTask(prev);

  return {
    ...next,
    task: null,
    form: withEventType(
      { ...next.form, calendarId: next.form.calendarId || defaults.calendarId },
      type,
      defaults.outOfOfficeCalendars,
    ),
  };
}
