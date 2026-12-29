import { useMemo } from "react";

import { accountColorValue } from "@/lib/account-colors";
import { useAccounts } from "@/lib/queries/accounts";
import { useTasks } from "@/lib/queries/tasks";
import { taskKey, taskListKey } from "@/lib/tasks";
import type { Task } from "@/lib/types/api";

export function useTaskLabels() {
  const accounts = useAccounts().data?.items;
  const board = useTasks().data;

  return useMemo(() => {
    const colors = new Map(
      accounts?.map((account) => [account.id, accountColorValue[account.color]]),
    );
    const lists = new Map(board?.lists.map((list) => [taskListKey(list), list.name]));
    const titles = new Map(board?.items.map((task) => [taskKey(task), task.title]));

    return {
      colorOf: (task: Task) => colors.get(task.accountId),
      listOf: (task: Task) =>
        lists.get(taskListKey({ accountId: task.accountId, id: task.listId })) ?? "",
      parentOf: (task: Task) =>
        task.parentId === "" ? "" : (titles.get(taskKey({ ...task, id: task.parentId })) ?? ""),
    };
  }, [accounts, board]);
}
