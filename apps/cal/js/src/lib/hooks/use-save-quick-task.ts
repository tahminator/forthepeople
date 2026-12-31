import type { DraftFormState } from "@/lib/draft-fields";
import { useAccounts } from "@/lib/queries/accounts";
import { useCreateTask, useTasks } from "@/lib/queries/tasks";
import type { QuickTask } from "@/lib/quick-draft";
import { defaultTaskList, taskListKey } from "@/lib/tasks";

export function useSaveQuickTask() {
  const board = useTasks().data;
  const accounts = useAccounts().data?.items ?? [];
  const createTask = useCreateTask();
  const taskLists = board?.lists ?? [];
  const fallback = defaultTaskList(board, accounts);

  const saveTask = async (task: QuickTask, form: DraftFormState) => {
    const list = taskLists.find((item) => taskListKey(item) === task.listKey);

    if (list === undefined) {
      throw new Error("Choose a task list.");
    }

    await createTask.mutateAsync({
      params: { path: { accountId: list.accountId, listId: list.id } },
      body: { title: form.summary.trim(), notes: form.description, due: task.due, time: task.time },
    });
  };

  return {
    taskLists,
    defaultListKey: fallback === undefined ? "" : taskListKey(fallback),
    saveTask,
  };
}
