import { useNavigate } from "react-router";

import { ConvertSwitch } from "@/app/_components/convert-switch";
import { useQuickCreate } from "@/app/_components/quick-create-provider";
import { parseDateParam } from "@/lib/calendar-time";
import { canBecomeEvent, taskAsEvent } from "@/lib/convert-item";
import { useFocusedDate } from "@/lib/hooks/use-focused-date";
import { useTasks } from "@/lib/queries/tasks";
import type { Task } from "@/lib/types/api";

export function TaskAsEvent({
  task,
  fields,
}: {
  task: Task;
  fields: Pick<Task, "title" | "notes" | "due" | "time">;
}) {
  const navigate = useNavigate();
  const quick = useQuickCreate();
  const { today, setDate } = useFocusedDate();
  const tasks = useTasks().data?.items ?? [];

  const writable = quick.calendars.filter((cal) => cal.writable);
  const own = writable.find((cal) => cal.isPrimary && cal.accountId === task.accountId);

  if (writable.length === 0 || !canBecomeEvent(task, tasks)) {
    return null;
  }

  return (
    <ConvertSwitch
      value="task"
      onConvert={() => {
        quick.convert(taskAsEvent({ task, fields, calendarId: own?.id ?? "", today }));
        setDate(parseDateParam(fields.due));
        void navigate("/");
      }}
    />
  );
}
