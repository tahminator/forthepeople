import { ComposeCalendarSection } from "@/app/_components/event-form/compose-calendar-section";
import { ComposeGuestSection } from "@/app/_components/event-form/compose-guest-section";
import { NotesSection, TitleSection } from "@/app/_components/event-form/compose-text-sections";
import { ComposeTimingFields } from "@/app/_components/event-form/compose-timing-fields";
import { OutOfOfficeSection } from "@/app/_components/event-form/out-of-office-section";
import { ComposeFooter } from "@/app/compose/_components/compose-footer";
import { EventAsTask } from "@/app/compose/_components/event-as-task";
import { commonTimeZones, outOfOfficeTitle } from "@/lib/draft-fields";
import type { DraftFormState } from "@/lib/draft-fields";
import { useNewEventCalendars } from "@/lib/hooks/use-new-event-calendars";
import type { Calendar, EventDraft } from "@/lib/types/api";

interface ComposeFormProps {
  draft: EventDraft;
  form: DraftFormState;
  calendars: Calendar[];
  deleting: boolean;
  onChange: (next: DraftFormState) => void;
  onDelete: () => void;
}

export function ComposeForm({
  draft,
  form,
  calendars,
  deleting,
  onChange,
  onDelete,
}: ComposeFormProps) {
  const outOfOffice = form.eventType === "outOfOffice";
  const eligible = useNewEventCalendars().outOfOfficeCalendars;
  const writable = outOfOffice ? eligible : calendars.filter((cal) => cal.writable);
  const zones = commonTimeZones.includes(form.timeZone)
    ? commonTimeZones
    : [form.timeZone, ...commonTimeZones];

  return (
    <div className="flex flex-col gap-5 pb-8">
      <EventAsTask draft={draft} form={form} />
      <TitleSection
        form={form}
        withLocation={!outOfOffice}
        placeholder={outOfOffice ? outOfOfficeTitle : "Title"}
        onChange={onChange}
      />
      <ComposeTimingFields form={form} zones={zones} onChange={onChange} />
      {draft.mode === "new" && writable.length > 0 ? (
        <ComposeCalendarSection form={form} writable={writable} onChange={onChange} />
      ) : null}
      {outOfOffice ? (
        <OutOfOfficeSection form={form} onChange={onChange} />
      ) : (
        <ComposeGuestSection form={form} onChange={onChange} />
      )}
      <NotesSection form={form} onChange={onChange} />
      <ComposeFooter editing={draft.mode === "edit"} deleting={deleting} onDelete={onDelete} />
    </div>
  );
}
