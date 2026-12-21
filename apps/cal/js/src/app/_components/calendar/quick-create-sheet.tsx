import { createPortal } from "react-dom";

import { useKeyboardInset } from "@forthepeople/ui/lib/hooks/use-keyboard-inset";

import { EventTypeSwitch } from "@/app/_components/calendar/event-type-switch";
import { QuickCreateMoreFields } from "@/app/_components/calendar/quick-create-more-fields";
import {
  QuickCreateHeader,
  QuickCreatePeekFields,
} from "@/app/_components/calendar/quick-create-peek-fields";
import type { DraftEventType, DraftFormState } from "@/lib/draft-fields";
import type { QuickDraft } from "@/lib/hooks/use-quick-create";
import { useSheetDrag } from "@/lib/hooks/use-sheet-drag";
import type { Calendar } from "@/lib/types/api";

interface QuickCreateSheetProps {
  draft: QuickDraft;
  busy: boolean;
  calendarId: string;
  calendars: Calendar[];
  outOfOfficeCalendars: Calendar[];
  onChange: (form: DraftFormState) => void;
  onTypeChange: (eventType: DraftEventType) => void;
  onCancel: () => void;
  onSave: () => void;
}

export function QuickCreateSheet({
  draft,
  busy,
  calendarId,
  calendars,
  outOfOfficeCalendars,
  onChange,
  onTypeChange,
  onCancel,
  onSave,
}: QuickCreateSheetProps) {
  const keyboardInset = useKeyboardInset();
  const { sheetRef, peekRef, snap, expand, dragHandlers } = useSheetDrag(onCancel);

  return createPortal(
    <section
      ref={sheetRef}
      aria-label="New event"
      data-snap={snap}
      data-scroll-lock=""
      className="fixed inset-x-0 bottom-0 z-40 mx-auto flex w-full max-w-2xl flex-col overflow-hidden overscroll-contain rounded-t-[26px] bg-popover/95 text-popover-foreground shadow-[0_-8px_40px_rgba(0,0,0,0.2)] backdrop-blur-xl will-change-transform dark:ring-[0.5px] dark:ring-white/10"
      style={{
        bottom: keyboardInset,
        height: `calc(100dvh - env(safe-area-inset-top) - 0.75rem - ${keyboardInset}px)`,
      }}
    >
      <div
        ref={peekRef}
        {...dragHandlers}
        className="shrink-0 touch-none pb-[calc(env(safe-area-inset-bottom)+1rem)] select-none"
      >
        <QuickCreateHeader snap={snap} busy={busy} onCancel={onCancel} onSave={onSave} />
        {outOfOfficeCalendars.length > 0 ? (
          <EventTypeSwitch value={draft.form.eventType} onChange={onTypeChange} />
        ) : null}
        <QuickCreatePeekFields
          draft={draft}
          expanded={snap === "full"}
          onChange={onChange}
          onExpand={expand}
          onSave={onSave}
        />
      </div>
      <div className="min-h-0 flex-1 overflow-y-auto px-4 pb-[calc(env(safe-area-inset-bottom)+1rem)]">
        <QuickCreateMoreFields
          form={draft.form}
          calendarId={calendarId}
          calendars={calendars}
          outOfOfficeCalendars={outOfOfficeCalendars}
          onChange={onChange}
        />
      </div>
    </section>,
    document.body,
  );
}
