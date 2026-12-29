import { ListRow, ListSection } from "@forthepeople/ui/components/list-section";

import { ScheduleEventRow } from "@/app/_components/calendar/schedule-row";
import { TaskRow } from "@/components/task-row";
import { dayHeading } from "@/lib/calendar-format";
import { formatDateParam } from "@/lib/calendar-time";
import type { DayGroup } from "@/lib/calendar-time";
import { taskKey, tasksForDay } from "@/lib/tasks";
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
  const dayTasks = tasksForDay(tasks, group.day);

  return (
    <ListSection header={dayHeading(group.day, today)}>
      {group.events.length === 0 && dayTasks.length === 0 ? (
        <ListRow>
          <span className="type-subheadline text-muted-foreground">Nothing scheduled</span>
        </ListRow>
      ) : (
        group.events.map((event) => (
          <ScheduleEventRow
            key={`${event.id === "" ? event.externalId : event.id}-${formatDateParam(group.day)}`}
            event={event}
            day={group.day}
            color={calendarColors.get(event.calendarId)}
            onSelect={onSelectEvent}
          />
        ))
      )}
      {dayTasks.map((task) => (
        <TaskRow key={taskKey(task)} task={task} today={today} aligned />
      ))}
    </ListSection>
  );
}
