import { ListTodoIcon } from "lucide-react";

import { EmptyState } from "@forthepeople/ui/components/empty-state";

import { AddTaskRow } from "@/app/tasks/_components/add-task-row";
import { TaskGroups } from "@/app/tasks/_components/task-groups";
import { TasksAccess } from "@/app/tasks/_components/tasks-access";
import type { useCalendarState } from "@/lib/hooks/use-calendar-state";
import { defaultTaskList } from "@/lib/tasks";
import type { TaskBoard } from "@/lib/types/api";

export function TasksBody({
  board,
  cal,
  today,
}: {
  board: TaskBoard;
  cal: ReturnType<typeof useCalendarState>;
  today: Date;
}) {
  const { accountId } = cal.scope;
  const inScope = (item: { accountId: string }) =>
    accountId === undefined || item.accountId === accountId;
  const withAccess = (access: TaskBoard["accounts"][number]["access"]) => {
    const ids = new Set(
      board.accounts.filter((item) => item.access === access).map((item) => item.accountId),
    );

    return cal.accounts.filter(
      (account) => ids.has(account.id) && inScope({ accountId: account.id }),
    );
  };
  const tasks = board.items.filter((task) => inScope(task));
  const list = defaultTaskList(board, cal.accounts, accountId);
  const unavailable = withAccess("unavailable");

  return (
    <>
      <TasksAccess accounts={withAccess("needs_consent")} />
      {list === undefined ? null : <AddTaskRow key={list.id} list={list} />}
      {unavailable.length === 0 ? null : (
        <p className="px-4 type-footnote text-muted-foreground">
          Couldn’t load tasks for{" "}
          {unavailable.map((account) => account.displayName ?? account.email).join(", ")}.
        </p>
      )}
      <TaskGroups tasks={tasks} today={today} />
      {list !== undefined && tasks.length === 0 ? (
        <EmptyState
          icon={<ListTodoIcon />}
          title="No tasks"
          description="Tasks you add here or in Google Tasks show up on their day in every view."
        />
      ) : null}
    </>
  );
}
