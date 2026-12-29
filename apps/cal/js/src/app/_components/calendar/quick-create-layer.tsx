import { QuickCreateSheet } from "@/app/_components/calendar/quick-create-sheet";
import { useQuickCreate } from "@/app/_components/quick-create-provider";

export function QuickCreateLayer() {
  const quick = useQuickCreate();

  return quick.draft === null ? null : (
    <QuickCreateSheet
      draft={quick.draft}
      busy={quick.busy}
      calendarId={quick.calendarId}
      calendars={quick.calendars}
      outOfOfficeCalendars={quick.outOfOfficeCalendars}
      onChange={quick.setForm}
      taskLists={quick.taskLists}
      onTypeChange={quick.setType}
      onTaskChange={quick.setTask}
      onCancel={quick.cancel}
      onSave={quick.save}
    />
  );
}
