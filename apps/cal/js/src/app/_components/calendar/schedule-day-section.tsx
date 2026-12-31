import { ListRow, ListSection } from "@forthepeople/ui/components/list-section";

import { ScheduleEventRow } from "@/app/_components/calendar/schedule-row";
import { gridItemKey, scheduleItems } from "@/app/_components/calendar/timed-items";
import { TaskRow } from "@/components/task-row";
import { dayHeading } from "@/lib/calendar-format";
import type { DayGroup } from "@/lib/calendar-time";
import type { Task } from "@/lib/types/api";
import type { Event } from "@/lib/types/calendar";

const noTasks: readonly Task[] = [];

export function ScheduleDaySection({
  group,
  tasks = noTasks,
  today,
  calendarColors,
  onSelectEvent,
}: {
  group: DayGroup<Event>;
  tasks?: readonly Task[];
  today: Date;
  calendarColors: ReadonlyMap<string, string>;
  onSelectEvent: (event: Event) => void;
}) {
  const items = scheduleItems(group.events, tasks, group.day);

  return (
    <ListSection header={dayHeading(group.day, today)}>
      {items.length === 0 ? (
        <ListRow>
          <span className="type-subheadline text-muted-foreground">Nothing scheduled</span>
        </ListRow>
      ) : (
        items.map((item) =>
          item.kind === "task" ? (
            <TaskRow key={gridItemKey(item)} task={item.task} today={today} aligned />
          ) : (
            <ScheduleEventRow
              key={gridItemKey(item)}
              event={item.event}
              day={group.day}
              color={calendarColors.get(item.event.calendarId)}
              onSelect={onSelectEvent}
            />
          ),
        )
      )}
    </ListSection>
  );
}
