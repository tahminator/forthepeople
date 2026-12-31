import { TaskDateRow } from "@/app/_components/event-form/task-date-row";
import { TaskTimeRow } from "@/app/_components/event-form/task-time-row";
import type { TaskWhen } from "@/lib/tasks";

export function TaskWhenRows({
  due,
  time,
  onChange,
}: TaskWhen & { onChange: (when: TaskWhen) => void }) {
  return (
    <>
      <TaskDateRow
        due={due}
        onChange={(next) => {
          onChange({ due: next, time: next === "" ? "" : time });
        }}
      />
      {due === "" ? null : (
        <TaskTimeRow
          time={time}
          onChange={(next) => {
            onChange({ due, time: next });
          }}
        />
      )}
    </>
  );
}
