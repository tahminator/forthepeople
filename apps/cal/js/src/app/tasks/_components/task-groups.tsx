import { useState } from "react";

import { ListButtonRow, ListSection } from "@forthepeople/ui/components/list-section";

import { TaskRow } from "@/components/task-row";
import { taskGroups, taskKey } from "@/lib/tasks";
import type { TaskGroup } from "@/lib/tasks";
import type { Task } from "@/lib/types/api";

const datedGroups = new Set(["overdue", "upcoming"]);

function CompletedSection({ group, today }: { group: TaskGroup; today: Date }) {
  const [open, setOpen] = useState(false);

  return (
    <ListSection>
      <ListButtonRow
        tone="primary"
        aria-expanded={open}
        title={open ? "Hide completed" : `Show ${group.tasks.length} completed`}
        onClick={() => {
          setOpen((prev) => !prev);
        }}
      />
      {open
        ? group.tasks.map((task) => (
            <TaskRow key={taskKey(task)} task={task} today={today} showDue />
          ))
        : null}
    </ListSection>
  );
}

export function TaskGroups({ tasks, today }: { tasks: Task[]; today: Date }) {
  return taskGroups(tasks, today).map((group) =>
    group.key === "completed" ? (
      <CompletedSection key={group.key} group={group} today={today} />
    ) : (
      <ListSection key={group.key} header={group.title}>
        {group.tasks.map((task) => (
          <TaskRow
            key={taskKey(task)}
            task={task}
            today={today}
            showDue={datedGroups.has(group.key)}
          />
        ))}
      </ListSection>
    ),
  );
}
