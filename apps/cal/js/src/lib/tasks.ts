import { formatMonthDay, formatTime, formatWeekday } from "@/lib/calendar-format";
import { addDays, formatDateParam, isSameDay, parseDateParam } from "@/lib/calendar-time";
import type { Account, Task, TaskBoard, TaskList } from "@/lib/types/api";

export type TaskRef = Pick<Task, "id" | "accountId" | "listId">;

export type TaskListRef = Pick<TaskList, "id" | "accountId">;

export type TaskGroupKey = "overdue" | "today" | "tomorrow" | "upcoming" | "undated" | "completed";

export type TaskWhen = Pick<Task, "due" | "time">;

export const TASK_MINUTES = 30;

export interface TaskGroup {
  key: TaskGroupKey;
  title: string;
  tasks: Task[];
}

const pendingPrefix = "pending:";

const groupTitles: Record<TaskGroupKey, string> = {
  overdue: "Overdue",
  today: "Today",
  tomorrow: "Tomorrow",
  upcoming: "Upcoming",
  undated: "No date",
  completed: "Completed",
};

const groupOrder: readonly TaskGroupKey[] = [
  "overdue",
  "today",
  "tomorrow",
  "upcoming",
  "undated",
  "completed",
];

export function taskKey(task: TaskRef): string {
  return `${task.accountId}/${task.listId}/${task.id}`;
}

export function taskListKey(list: TaskListRef): string {
  return `${list.accountId}/${list.id}`;
}

export function taskPath(task: TaskRef): string {
  return `/tasks/${task.accountId}/${encodeURIComponent(task.listId)}/${encodeURIComponent(task.id)}`;
}

export function isPendingTask(task: Pick<Task, "id">): boolean {
  return task.id.startsWith(pendingPrefix);
}

export function placeholderTask(
  list: TaskListRef,
  fields: Pick<Task, "title" | "notes" | "due" | "time">,
): Task {
  return {
    id: `${pendingPrefix}${crypto.randomUUID()}`,
    accountId: list.accountId,
    listId: list.id,
    parentId: "",
    completed: false,
    completedAt: "",
    position: "",
    webViewLink: "",
    ...fields,
  };
}

function compareText(left: string, right: string): number {
  if (left === right) {
    return 0;
  }

  return left < right ? -1 : 1;
}

export function compareTasks(left: Task, right: Task): number {
  if (left.completed !== right.completed) {
    return left.completed ? 1 : -1;
  }

  return (
    (left.completed ? compareText(right.completedAt, left.completedAt) : 0) ||
    compareText(left.due, right.due) ||
    compareText(left.time, right.time) ||
    compareText(left.position, right.position) ||
    compareText(left.title, right.title)
  );
}

export function taskStart({ due, time }: TaskWhen): Date | null {
  const day = parseDateParam(due);

  if (day === null || !time) {
    return null;
  }

  const [hours = 0, minutes = 0] = time.split(":").map(Number);

  return new Date(day.getFullYear(), day.getMonth(), day.getDate(), hours, minutes);
}

export function taskTimeLabel(when: TaskWhen): string {
  const start = taskStart(when);

  return start === null ? "" : formatTime(start);
}

export function tasksForDay(tasks: readonly Task[], day: Date): Task[] {
  const due = formatDateParam(day);

  return tasks.filter((task) => task.due === due).toSorted(compareTasks);
}

function groupKey(task: Task, today: string, tomorrow: string): TaskGroupKey {
  if (task.completed) {
    return "completed";
  }

  if (task.due === "") {
    return "undated";
  }

  if (task.due < today) {
    return "overdue";
  }

  if (task.due === today) {
    return "today";
  }

  return task.due === tomorrow ? "tomorrow" : "upcoming";
}

export function taskGroups(tasks: readonly Task[], today: Date): TaskGroup[] {
  const first = formatDateParam(today);
  const second = formatDateParam(addDays(today, 1));
  const sorted = tasks.toSorted(compareTasks);

  return groupOrder.flatMap((key) => {
    const items = sorted.filter((task) => groupKey(task, first, second) === key);

    return items.length === 0 ? [] : [{ key, title: groupTitles[key], tasks: items }];
  });
}

export function taskDueLabel(due: string, today: Date): string {
  const day = parseDateParam(due);

  if (day === null) {
    return "";
  }

  if (isSameDay(day, today)) {
    return "Today";
  }

  if (isSameDay(day, addDays(today, 1))) {
    return "Tomorrow";
  }

  if (isSameDay(day, addDays(today, -1))) {
    return "Yesterday";
  }

  return `${formatWeekday(day)}, ${formatMonthDay(day)}`;
}

export function defaultTaskList(
  board: TaskBoard | undefined,
  accounts: readonly Account[],
  accountId?: string,
): TaskList | undefined {
  const lists = board?.lists ?? [];
  const preferred = accountId ?? accounts.find((account) => account.isDefault)?.id;

  return (
    lists.find((list) => list.accountId === preferred) ??
    (accountId === undefined ? lists[0] : undefined)
  );
}
