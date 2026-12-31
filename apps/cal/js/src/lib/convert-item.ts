import { descriptionPreview } from "@/components/event-card/event-format";
import { HOUR_MS, parseDateParam } from "@/lib/calendar-time";
import type { DraftFormState } from "@/lib/draft-fields";
import { newEventStart } from "@/lib/new-event-start";
import { withSlot } from "@/lib/quick-draft";
import type { QuickDraft } from "@/lib/quick-draft";
import { isPendingTask, taskListKey, taskStart } from "@/lib/tasks";
import type { Event, Task } from "@/lib/types/api";

type TaskText = Pick<Task, "title" | "notes" | "due" | "time">;

export function canBecomeTask(event: Event): boolean {
  return event.eventType === "default" && !event.isRecurring && event.attendees.length === 0;
}

export function canBecomeEvent(task: Task, tasks: readonly Task[]): boolean {
  const hasSubtasks = tasks.some(
    (item) => item.parentId === task.id && taskListKey(listOf(item)) === taskListKey(listOf(task)),
  );

  return !isPendingTask(task) && !hasSubtasks;
}

function listOf(task: Task) {
  return { accountId: task.accountId, id: task.listId };
}

export function eventAsTask(event: Event, form: DraftFormState, listKey: string): QuickDraft {
  const slot = withSlot(null, new Date(event.start), new Date(event.end));
  const notes = [descriptionPreview(form.description), form.location.trim()];

  return {
    ...slot,
    source: { kind: "event", event },
    task: {
      due: form.startValue.slice(0, 10),
      time: form.allDay ? "" : form.startValue.slice(11, 16),
      listKey,
    },
    form: {
      ...slot.form,
      summary: form.summary,
      description: notes.filter((part) => part !== "").join("\n\n"),
    },
  };
}

export function taskAsEvent({
  task,
  fields,
  calendarId,
  today,
}: {
  task: Task;
  fields: TaskText;
  calendarId: string;
  today: Date;
}): QuickDraft {
  const start =
    taskStart(fields) ?? newEventStart(parseDateParam(fields.due) ?? today, today, Date.now());
  const slot = withSlot(null, start, new Date(start.getTime() + HOUR_MS));

  return {
    ...slot,
    source: { kind: "task", task },
    form: { ...slot.form, calendarId, summary: fields.title, description: fields.notes },
  };
}
