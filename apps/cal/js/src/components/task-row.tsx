import { ListRow } from "@forthepeople/ui/components/list-section";
import { cn } from "@forthepeople/ui/lib/utils";

import { TaskCheck } from "@/components/task-check";
import { eventColorStyle } from "@/lib/calendar-colors";
import { formatDateParam } from "@/lib/calendar-time";
import { useTaskActions } from "@/lib/hooks/use-task-actions";
import { useTaskLabels } from "@/lib/hooks/use-task-labels";
import { taskDueLabel, taskTimeLabel } from "@/lib/tasks";
import type { Task } from "@/lib/types/api";

interface TaskRowProps {
  task: Task;
  today: Date;
  aligned?: boolean;
  showDue?: boolean;
}

export function TaskRow({ task, today, aligned = false, showDue = false }: TaskRowProps) {
  const labels = useTaskLabels();
  const actions = useTaskActions();
  const color = labels.colorOf(task);
  const due = [showDue ? taskDueLabel(task.due, today) : "", taskTimeLabel(task)]
    .filter((part) => part !== "")
    .join(", ");
  const overdue = !task.completed && task.due < formatDateParam(today);
  const place = [labels.listOf(task), labels.parentOf(task)]
    .filter((part) => part !== "")
    .join(" · ");

  return (
    <ListRow
      style={eventColorStyle(color)}
      className={cn(
        "gap-0 p-0",
        aligned ? "not-first:before:left-4" : "not-first:before:left-12.5",
        task.completed && "opacity-60",
      )}
    >
      <span className={cn("flex shrink-0 pl-4", aligned && "w-23")}>
        <TaskCheck task={task} color={color} onToggle={actions.toggle} />
      </span>
      <button
        type="button"
        onClick={() => {
          actions.open(task);
        }}
        className={cn(
          "flex min-h-13 min-w-0 flex-1 items-center gap-3 self-stretch py-2.5 pr-4 text-left outline-none focus-visible:bg-fill active:bg-fill",
          aligned ? null : "pl-3",
        )}
      >
        {aligned ? (
          <span aria-hidden="true" className="w-1 shrink-0 self-stretch rounded-full bg-event" />
        ) : null}
        <span className="flex min-w-0 flex-1 flex-col">
          <span className={cn("truncate type-body font-medium", task.completed && "line-through")}>
            {task.title === "" ? "Untitled task" : task.title}
          </span>
          {place === "" ? null : (
            <span className="truncate type-subheadline text-muted-foreground">{place}</span>
          )}
        </span>
        {due === "" ? null : (
          <span
            className={cn(
              "shrink-0 type-subheadline tabular-nums",
              overdue ? "text-destructive" : "text-muted-foreground",
            )}
          >
            {due}
          </span>
        )}
      </button>
    </ListRow>
  );
}
