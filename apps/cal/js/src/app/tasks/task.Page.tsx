import { useParams } from "react-router";

import { MissingTaskPanel } from "@/app/tasks/_components/missing-task-panel";
import { TaskPanel } from "@/app/tasks/_components/task-panel";
import { useTasks } from "@/lib/queries/tasks";
import { taskKey } from "@/lib/tasks";

export function TaskPage() {
  const { accountId = "", listId = "", taskId = "" } = useParams();
  const key = taskKey({ accountId, listId, id: taskId });
  const task = useTasks().data?.items.find((item) => taskKey(item) === key);

  return task === undefined ? <MissingTaskPanel /> : <TaskPanel key={key} task={task} />;
}
