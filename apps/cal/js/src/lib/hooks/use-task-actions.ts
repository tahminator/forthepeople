import { useLocation, useNavigate } from "react-router";
import { toast } from "sonner";

import { useShell } from "@forthepeople/ui/lib/hooks/use-shell";

import { useUpdateTask } from "@/lib/queries/tasks";
import { isPendingTask, taskPath } from "@/lib/tasks";
import type { Task } from "@/lib/types/api";

export function useTaskActions() {
  const navigate = useNavigate();
  const location = useLocation();
  const { titleFor } = useShell();
  const update = useUpdateTask();

  const setCompleted = (task: Task, completed: boolean) => {
    update.mutate({
      params: { path: { accountId: task.accountId, listId: task.listId, taskId: task.id } },
      body: { completed },
    });
  };

  return {
    toggle: (task: Task) => {
      if (isPendingTask(task)) {
        return;
      }

      setCompleted(task, !task.completed);

      if (!task.completed) {
        toast.success("Task completed", {
          id: "task-completed",
          action: {
            label: "Undo",
            onClick: () => {
              setCompleted(task, false);
            },
          },
        });
      }
    },
    open: (task: Task) => {
      if (!isPendingTask(task)) {
        void navigate(taskPath(task), { state: { backLabel: titleFor(location.pathname) } });
      }
    },
  };
}
