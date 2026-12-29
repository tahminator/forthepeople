import { useId } from "react";

import { ListLabelRow, ListSection } from "@forthepeople/ui/components/list-section";
import { Checkbox } from "@forthepeople/ui/components/ui/checkbox";

import { useShowTasks } from "@/lib/hooks/use-show-tasks";
import { useTasks } from "@/lib/queries/tasks";
import { saveShowTasks } from "@/lib/show-tasks";

export function TasksToggle() {
  const id = useId();
  const show = useShowTasks();
  const board = useTasks().data;

  if (board === undefined || board.lists.length === 0) {
    return null;
  }

  return (
    <ListSection>
      <ListLabelRow
        htmlFor={id}
        leading={
          <span className="flex w-7 justify-center">
            <Checkbox
              id={id}
              className="border-2 border-primary"
              checked={show}
              onCheckedChange={(checked) => {
                saveShowTasks(checked === true);
              }}
            />
          </span>
        }
        title="Tasks"
      />
    </ListSection>
  );
}
