import { placementStyle } from "@/app/_components/calendar/placement-style";
import { TaskChip } from "@/components/task-chip";
import type { TimedPlacement } from "@/lib/calendar-layout";
import type { Task } from "@/lib/types/api";

export function PlacedTask({
  placement,
  task,
}: {
  placement: TimedPlacement<unknown>;
  task: Task;
}) {
  return (
    <div
      className="absolute z-1 min-h-[calc(15*var(--type-unit))] px-px pb-0.5"
      style={placementStyle(placement)}
    >
      <TaskChip task={task} interactive className="h-full items-start" />
    </div>
  );
}
