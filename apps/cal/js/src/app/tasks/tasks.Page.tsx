import { QueryContent } from "@forthepeople/ui/components/query-content";
import { ListSkeleton } from "@forthepeople/ui/components/skeletons";

import { NoAccountsState } from "@/app/_components/calendar/no-accounts-state";
import { TasksBody } from "@/app/tasks/_components/tasks-body";
import { TasksHeader } from "@/app/tasks/_components/tasks-header";
import { useCalendarState } from "@/lib/hooks/use-calendar-state";
import { useFocusedDate } from "@/lib/hooks/use-focused-date";
import { useTasks } from "@/lib/queries/tasks";

export function TasksPage() {
  const cal = useCalendarState();
  const { today } = useFocusedDate();
  const tasks = useTasks();

  return (
    <>
      <TasksHeader cal={cal} />
      {cal.accountsLoaded && cal.accounts.length === 0 ? (
        <NoAccountsState />
      ) : (
        <QueryContent
          query={{ ...tasks, isError: tasks.isError && tasks.data === undefined }}
          skeleton={<ListSkeleton rows={6} trailing={false} />}
          errorTitle="Couldn’t load tasks"
        >
          {(board) => <TasksBody board={board} cal={cal} today={today} />}
        </QueryContent>
      )}
    </>
  );
}
