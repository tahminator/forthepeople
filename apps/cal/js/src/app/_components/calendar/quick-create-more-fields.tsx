import { ComposeCalendarSection } from "@/app/_components/event-form/compose-calendar-section";
import { ComposeGuestSection } from "@/app/_components/event-form/compose-guest-section";
import { LocationSection, NotesSection } from "@/app/_components/event-form/compose-text-sections";
import { ComposeTimingFields } from "@/app/_components/event-form/compose-timing-fields";
import { DeclineMessageSection } from "@/app/_components/event-form/out-of-office-section";
import { commonTimeZones } from "@/lib/draft-fields";
import type { DraftFormState } from "@/lib/draft-fields";
import type { Calendar } from "@/lib/types/api";

export function QuickCreateMoreFields({
  form,
  calendarId,
  calendars,
  outOfOfficeCalendars,
  onChange,
}: {
  form: DraftFormState;
  calendarId: string;
  calendars: Calendar[];
  outOfOfficeCalendars: Calendar[];
  onChange: (form: DraftFormState) => void;
}) {
  const outOfOffice = form.eventType === "outOfOffice";
  const writable = outOfOffice ? outOfOfficeCalendars : calendars.filter((cal) => cal.writable);
  const zones = commonTimeZones.includes(form.timeZone)
    ? commonTimeZones
    : [form.timeZone, ...commonTimeZones];

  return (
    <div className="flex flex-col gap-5 pt-5">
      <ComposeTimingFields form={form} zones={zones} withRange={!outOfOffice} onChange={onChange} />
      {writable.length > 0 ? (
        <ComposeCalendarSection
          form={{ ...form, calendarId }}
          writable={writable}
          onChange={onChange}
        />
      ) : null}
      {outOfOffice ? (
        <DeclineMessageSection form={form} onChange={onChange} />
      ) : (
        <>
          <LocationSection form={form} onChange={onChange} />
          <ComposeGuestSection form={form} optionalOnly onChange={onChange} />
        </>
      )}
      <NotesSection form={form} onChange={onChange} />
    </div>
  );
}
