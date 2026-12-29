import { Checkbox } from "@forthepeople/ui/components/ui/checkbox";

import { eventColorStyle } from "@/lib/calendar-colors";
import { isPendingTask } from "@/lib/tasks";
import type { Task } from "@/lib/types/api";

interface TaskCheckProps {
  task: Task;
  color: string | undefined;
  onToggle: (task: Task) => void;
}

export function TaskCheck({ task, color, onToggle }: TaskCheckProps) {
  return (
    <Checkbox
      aria-label={task.completed ? `Reopen ${task.title}` : `Complete ${task.title}`}
      style={eventColorStyle(color)}
      className="size-5.5 border-2 border-event after:-inset-3 data-checked:border-event data-checked:bg-event data-checked:text-event-foreground dark:data-checked:bg-event"
      checked={task.completed}
      disabled={isPendingTask(task)}
      onCheckedChange={() => {
        onToggle(task);
      }}
    />
  );
}
