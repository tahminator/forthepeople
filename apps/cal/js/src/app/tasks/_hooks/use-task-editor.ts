import { useState } from "react";
import { useNavigate } from "react-router";

import { useDeleteTask, useUpdateTask } from "@/lib/queries/tasks";
import type { Task } from "@/lib/types/api";

type TaskFields = Pick<Task, "title" | "notes" | "due" | "time">;

export function useTaskEditor(task: Task) {
  const navigate = useNavigate();
  const update = useUpdateTask();
  const remove = useDeleteTask();
  const [edits, setEdits] = useState<Partial<TaskFields>>({});
  const path = { accountId: task.accountId, listId: task.listId, taskId: task.id };
  const fields: TaskFields = {
    title: edits.title ?? task.title,
    notes: edits.notes ?? task.notes,
    due: edits.due ?? task.due,
    time: edits.time ?? task.time,
  };
  const changes = {
    ...(fields.title.trim() === task.title ? {} : { title: fields.title.trim() }),
    ...(fields.notes === task.notes ? {} : { notes: fields.notes }),
    ...(fields.due === task.due ? {} : { due: fields.due }),
    ...(fields.time === task.time ? {} : { time: fields.time }),
  };

  return {
    fields,
    canSave: Object.keys(changes).length > 0 && fields.title.trim() !== "",
    saving: update.isPending,
    deleting: remove.isPending,
    edit: (next: Partial<TaskFields>) => {
      setEdits((prev) => ({ ...prev, ...next }));
    },
    save: () => {
      update.mutate(
        { params: { path }, body: changes },
        {
          onSuccess: () => {
            setEdits({});
            void navigate(-1);
          },
        },
      );
    },
    remove: () => {
      remove.mutate({ params: { path } });
      void navigate(-1);
    },
  };
}
