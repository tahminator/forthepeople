import { ComposeCalendarSection } from "@/app/_components/event-form/compose-calendar-section";
import { ComposeGuestSection } from "@/app/_components/event-form/compose-guest-section";
import { LocationSection, NotesSection } from "@/app/_components/event-form/compose-text-sections";
import { ComposeTimingFields } from "@/app/_components/event-form/compose-timing-fields";
import { commonTimeZones } from "@/lib/draft-fields";
import type { DraftFormState } from "@/lib/draft-fields";
import type { Calendar } from "@/lib/types/api";

export function QuickCreateMoreFields({
  form,
  calendarId,
  calendars,
  onChange,
}: {
  form: DraftFormState;
  calendarId: string;
  calendars: Calendar[];
  onChange: (form: DraftFormState) => void;
}) {
  const writable = calendars.filter((cal) => cal.writable);
  const zones = commonTimeZones.includes(form.timeZone)
    ? commonTimeZones
    : [form.timeZone, ...commonTimeZones];

  return (
    <div className="flex flex-col gap-5 pt-5">
      <ComposeTimingFields form={form} zones={zones} onChange={onChange} />
      {writable.length > 0 ? (
        <ComposeCalendarSection
          form={{ ...form, calendarId }}
          writable={writable}
          onChange={onChange}
        />
      ) : null}
      <LocationSection form={form} onChange={onChange} />
      <ComposeGuestSection form={form} optionalOnly onChange={onChange} />
      <NotesSection form={form} onChange={onChange} />
    </div>
  );
}
