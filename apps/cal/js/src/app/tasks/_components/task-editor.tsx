import { AlignLeftIcon, ListIcon, Trash2Icon } from "lucide-react";

import { ConfirmActionButton } from "@forthepeople/ui/components/confirm-action-button";
import { ListRow, ListSection } from "@forthepeople/ui/components/list-section";

import { FormRow } from "@/app/_components/event-form/form-row";
import { TaskDateRow } from "@/app/_components/event-form/task-date-row";
import { TaskLink } from "@/app/tasks/_components/task-link";
import { TaskTitle } from "@/app/tasks/_components/task-title";
import type { useTaskEditor } from "@/app/tasks/_hooks/use-task-editor";
import { useTaskLabels } from "@/lib/hooks/use-task-labels";
import type { Task } from "@/lib/types/api";

interface TaskEditorProps {
  task: Task;
  editor: ReturnType<typeof useTaskEditor>;
}

export function TaskEditor({ task, editor }: TaskEditorProps) {
  const labels = useTaskLabels();

  return (
    <div className="flex flex-col gap-5">
      <TaskTitle task={task} editor={editor} />

      <ListSection>
        <TaskDateRow
          due={editor.fields.due}
          onChange={(due) => {
            editor.edit({ due });
          }}
        />
        <FormRow icon={<ListIcon />} label="List">
          <span className="min-w-0 truncate type-body text-muted-foreground">
            {labels.listOf(task)}
          </span>
        </FormRow>
      </ListSection>

      <ListSection>
        <ListRow className="items-start py-3">
          <AlignLeftIcon
            aria-hidden="true"
            className="mt-0.5 size-5 shrink-0 text-muted-foreground"
          />
          <textarea
            aria-label="Notes"
            placeholder="Notes"
            rows={4}
            value={editor.fields.notes}
            maxLength={8192}
            onChange={(event) => {
              editor.edit({ notes: event.target.value });
            }}
            className="min-w-0 flex-1 resize-none bg-transparent type-body outline-none placeholder:text-muted-foreground"
          />
        </ListRow>
      </ListSection>

      <TaskLink task={task} />

      <ConfirmActionButton
        label="Delete task"
        icon={<Trash2Icon />}
        size="lg"
        className="w-full"
        pending={editor.deleting}
        title="Delete this task?"
        description="It is deleted from Google Tasks too."
        confirmLabel="Delete"
        onConfirm={editor.remove}
      />
    </div>
  );
}
