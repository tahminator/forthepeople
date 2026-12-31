import { DetailPanel } from "@forthepeople/ui/components/detail-panel";
import { Button } from "@forthepeople/ui/components/ui/button";
import { Spinner } from "@forthepeople/ui/components/ui/spinner";
import { useBackLabel } from "@forthepeople/ui/lib/hooks/use-back-label";

import { TaskAsEvent } from "@/app/tasks/_components/task-as-event";
import { TaskEditor } from "@/app/tasks/_components/task-editor";
import { useTaskEditor } from "@/app/tasks/_hooks/use-task-editor";
import type { Task } from "@/lib/types/api";

export function TaskPanel({ task }: { task: Task }) {
  const backLabel = useBackLabel("Tasks");
  const editor = useTaskEditor(task);

  return (
    <DetailPanel
      backLabel={backLabel}
      backTo="/tasks"
      motion="zoom"
      trailing={
        <Button
          className="h-10 rounded-full px-5"
          disabled={!editor.canSave || editor.saving}
          onClick={editor.save}
        >
          {editor.saving ? <Spinner /> : null}
          Save
        </Button>
      }
    >
      <TaskAsEvent task={task} fields={editor.fields} />
      <TaskEditor task={task} editor={editor} />
    </DetailPanel>
  );
}
