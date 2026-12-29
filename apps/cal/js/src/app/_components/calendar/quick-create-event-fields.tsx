import { ClockIcon } from "lucide-react";

import { DeclineModeRow } from "@/app/_components/event-form/out-of-office-section";
import { OutOfOfficeTimes } from "@/app/_components/event-form/out-of-office-times";
import { GuestField } from "@/components/guest-field";
import { slotWhenLabel } from "@/lib/calendar-format";
import type { DraftFormState } from "@/lib/draft-fields";
import type { QuickDraft } from "@/lib/quick-draft";

const rowClass =
  "flex min-h-12 w-full items-center gap-3 px-4 text-left type-body outline-none active:bg-fill";

const dayRangeFormat = new Intl.DateTimeFormat(undefined, {
  weekday: "short",
  month: "short",
  day: "numeric",
});

function whenLabel(draft: QuickDraft): string {
  if (draft.form.allDay) {
    const first = new Date(`${draft.form.startValue.slice(0, 10)}T00:00`);
    const last = new Date(`${draft.form.endValue.slice(0, 10)}T00:00`);

    return last > first
      ? `${dayRangeFormat.formatRange(first, last)} · All day`
      : slotWhenLabel(first, first, true);
  }

  return slotWhenLabel(draft.start, draft.end);
}

export function QuickCreateEventFields({
  draft,
  expanded,
  onChange,
  onExpand,
}: {
  draft: QuickDraft;
  expanded: boolean;
  onChange: (form: DraftFormState) => void;
  onExpand: () => void;
}) {
  const { form } = draft;

  if (form.eventType === "outOfOffice") {
    return (
      <>
        <OutOfOfficeTimes form={form} onChange={onChange} />
        <DeclineModeRow form={form} onChange={onChange} />
      </>
    );
  }

  return (
    <>
      <button
        type="button"
        aria-expanded={expanded}
        onClick={onExpand}
        className={`${rowClass} text-foreground`}
      >
        <ClockIcon aria-hidden="true" className="size-5 shrink-0 text-muted-foreground" />
        {whenLabel(draft)}
      </button>
      <GuestField
        label="Guests"
        guests={form.requiredGuests}
        onChange={(requiredGuests) => {
          onChange({ ...form, requiredGuests });
        }}
      />
    </>
  );
}
