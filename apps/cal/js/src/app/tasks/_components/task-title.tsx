import { ListRow, ListSection } from "@forthepeople/ui/components/list-section";

import type { useTaskEditor } from "@/app/tasks/_hooks/use-task-editor";
import { TaskCheck } from "@/components/task-check";
import { useTaskActions } from "@/lib/hooks/use-task-actions";
import { useTaskLabels } from "@/lib/hooks/use-task-labels";
import type { Task } from "@/lib/types/api";

export function TaskTitle({
  task,
  editor,
}: {
  task: Task;
  editor: ReturnType<typeof useTaskEditor>;
}) {
  const labels = useTaskLabels();
  const actions = useTaskActions();

  return (
    <ListSection>
      <ListRow className="py-3">
        <TaskCheck task={task} color={labels.colorOf(task)} onToggle={actions.toggle} />
        <input
          aria-label="Title"
          placeholder="Title"
          value={editor.fields.title}
          maxLength={1024}
          onChange={(event) => {
            editor.edit({ title: event.target.value });
          }}
          className="w-full min-w-0 bg-transparent type-title3 font-semibold outline-none placeholder:text-muted-foreground"
        />
      </ListRow>
    </ListSection>
  );
}
