import { ClockIcon, XIcon } from "lucide-react";

import { Button } from "@forthepeople/ui/components/ui/button";
import { Spinner } from "@forthepeople/ui/components/ui/spinner";

import { DeclineModeRow } from "@/app/_components/event-form/out-of-office-section";
import { OutOfOfficeTimes } from "@/app/_components/event-form/out-of-office-times";
import { GuestField } from "@/components/guest-field";
import { slotWhenLabel } from "@/lib/calendar-format";
import { outOfOfficeTitle } from "@/lib/draft-fields";
import type { DraftFormState } from "@/lib/draft-fields";
import type { QuickDraft } from "@/lib/hooks/use-quick-create";
import type { SheetSnap } from "@/lib/hooks/use-sheet-drag";

const rowClass =
  "flex min-h-12 w-full items-center gap-3 px-4 text-left type-body outline-none active:bg-fill";

export function QuickCreateHeader({
  snap,
  busy,
  onCancel,
  onSave,
}: {
  snap: SheetSnap;
  busy: boolean;
  onCancel: () => void;
  onSave: () => void;
}) {
  return (
    <div data-sheet-toggle="" className="cursor-grab active:cursor-grabbing">
      <button
        type="button"
        data-sheet-handle=""
        aria-label={snap === "full" ? "Collapse" : "Expand"}
        className="block h-8 w-full pt-2.5 outline-none"
      >
        <span className="mx-auto block h-1.25 w-9 rounded-full bg-label-tertiary" />
      </button>
      <div className="flex items-center justify-between px-4">
        <Button
          variant="ghost"
          size="icon-lg"
          className="rounded-full glass-sm text-foreground"
          aria-label="Discard"
          onClick={onCancel}
        >
          <XIcon />
        </Button>
        <Button className="h-10 rounded-full px-5" disabled={busy} onClick={onSave}>
          {busy ? <Spinner /> : null}
          Save
        </Button>
      </div>
    </div>
  );
}

function TitleField({
  form,
  onChange,
  onSave,
}: {
  form: DraftFormState;
  onChange: (form: DraftFormState) => void;
  onSave: () => void;
}) {
  return (
    <form
      className="px-5 pt-4"
      onSubmit={(event) => {
        event.preventDefault();
        onSave();
      }}
    >
      <input
        aria-label="Title"
        placeholder={form.eventType === "outOfOffice" ? outOfOfficeTitle : "New Event"}
        value={form.summary}
        enterKeyHint="done"
        onChange={(event) => {
          onChange({ ...form, summary: event.target.value });
        }}
        className="w-full bg-transparent type-title2 font-semibold outline-none placeholder:text-muted-foreground"
      />
    </form>
  );
}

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

export function QuickCreatePeekFields({
  draft,
  expanded,
  onChange,
  onExpand,
  onSave,
}: {
  draft: QuickDraft;
  expanded: boolean;
  onChange: (form: DraftFormState) => void;
  onExpand: () => void;
  onSave: () => void;
}) {
  const { form } = draft;

  return (
    <>
      <TitleField form={form} onChange={onChange} onSave={onSave} />
      <div className="mx-4 mt-3 divide-y divide-border/40 overflow-hidden rounded-2xl bg-card/80">
        {form.eventType === "outOfOffice" ? (
          <>
            <OutOfOfficeTimes form={form} onChange={onChange} />
            <DeclineModeRow form={form} onChange={onChange} />
          </>
        ) : (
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
        )}
      </div>
    </>
  );
}
