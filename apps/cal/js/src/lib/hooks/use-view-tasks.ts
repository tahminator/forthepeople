import { useMemo } from "react";

import { useShowTasks } from "@/lib/hooks/use-show-tasks";
import { useTasks } from "@/lib/queries/tasks";
import type { Task } from "@/lib/types/api";

const none: Task[] = [];

export function useViewTasks(accountId: string | undefined): Task[] {
  const show = useShowTasks();
  const items = useTasks().data?.items ?? none;

  return useMemo(
    () =>
      show
        ? items.filter(
            (task) => task.due !== "" && (accountId === undefined || task.accountId === accountId),
          )
        : none,
    [show, items, accountId],
  );
}
