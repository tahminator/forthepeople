import { ListIcon } from "lucide-react";
import { useId } from "react";

import { SelectItem } from "@forthepeople/ui/components/ui/select";

import { FormRow } from "@/app/_components/event-form/form-row";
import { TaskWhenRows } from "@/app/_components/event-form/task-when-rows";
import { InlineSelect } from "@/components/inline-select";
import { useAccounts } from "@/lib/queries/accounts";
import type { QuickTask } from "@/lib/quick-draft";
import { taskListKey } from "@/lib/tasks";
import type { TaskList } from "@/lib/types/api";

interface QuickCreateTaskFieldsProps {
  task: QuickTask;
  lists: TaskList[];
  onChange: (task: QuickTask) => void;
}

export function QuickCreateTaskFields({ task, lists, onChange }: QuickCreateTaskFieldsProps) {
  const id = useId();
  const accounts = useAccounts().data?.items ?? [];
  const shared = new Set(lists.map((list) => list.accountId)).size > 1;
  const listLabel = (list: TaskList) => {
    const account = accounts.find((item) => item.id === list.accountId);

    return shared && account !== undefined
      ? `${list.name} · ${account.displayName ?? account.email}`
      : list.name;
  };

  return (
    <ul>
      <TaskWhenRows
        due={task.due}
        time={task.time}
        onChange={(when) => {
          onChange({ ...task, ...when });
        }}
      />
      <FormRow icon={<ListIcon />} label="List" htmlFor={id}>
        <InlineSelect
          id={id}
          name="taskList"
          value={task.listKey}
          onValueChange={(listKey) => {
            onChange({ ...task, listKey });
          }}
        >
          {lists.map((list) => (
            <SelectItem key={taskListKey(list)} value={taskListKey(list)}>
              <span className="block truncate">{listLabel(list)}</span>
            </SelectItem>
          ))}
        </InlineSelect>
      </FormRow>
    </ul>
  );
}
