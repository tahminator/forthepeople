import { CircleCheckIcon, CircleIcon } from "lucide-react";
import { Link } from "react-router";

import { cn } from "@forthepeople/ui/lib/utils";

import { eventColorStyle } from "@/lib/calendar-colors";
import { useTaskActions } from "@/lib/hooks/use-task-actions";
import { useTaskLabels } from "@/lib/hooks/use-task-labels";
import { taskTimeLabel } from "@/lib/tasks";
import type { Task } from "@/lib/types/api";

const chipClass =
  "flex w-full min-w-0 items-center gap-1 overflow-hidden rounded-lg px-1 py-0.5 text-left type-caption2 font-medium text-foreground";

export function TaskChip({
  task,
  interactive = false,
  className,
}: {
  task: Task;
  interactive?: boolean;
  className?: string;
}) {
  const { colorOf } = useTaskLabels();
  const actions = useTaskActions();
  const time = taskTimeLabel(task);
  const Icon = task.completed ? CircleCheckIcon : CircleIcon;
  const classes = cn(
    chipClass,
    "border border-event/45 bg-card",
    task.completed && "text-muted-foreground opacity-70",
  );
  const content = (
    <>
      <Icon aria-hidden="true" className="size-3 shrink-0 text-event" strokeWidth={2.5} />
      <span className={cn("truncate", task.completed && "line-through")}>{task.title}</span>
    </>
  );

  if (!interactive) {
    return (
      <div style={eventColorStyle(colorOf(task))} className={classes}>
        {content}
      </div>
    );
  }

  return (
    <button
      type="button"
      aria-label={[
        "Task: ",
        task.title,
        time === "" ? "" : `, ${time}`,
        task.completed ? ", completed" : "",
      ].join("")}
      style={eventColorStyle(colorOf(task))}
      className={cn(classes, "transition-opacity active:opacity-80", className)}
      onClick={() => {
        actions.open(task);
      }}
    >
      {content}
    </button>
  );
}

export function MoreTasksChip({ count }: { count: number }) {
  return (
    <Link
      to="/tasks"
      aria-label={`${count} more tasks`}
      className={cn(chipClass, "text-muted-foreground active:opacity-80")}
    >
      <span className="truncate">+{count}</span>
    </Link>
  );
}

export function TaskDot({ task }: { task: Task }) {
  const { colorOf } = useTaskLabels();

  return (
    <span
      aria-hidden="true"
      style={eventColorStyle(colorOf(task))}
      className={cn(
        "inline-block size-1.75 shrink-0 rounded-full border-[1.5px] border-event",
        task.completed && "opacity-40",
      )}
    />
  );
}
