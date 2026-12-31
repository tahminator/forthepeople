import { createPortal } from "react-dom";

import { useKeyboardInset } from "@forthepeople/ui/lib/hooks/use-keyboard-inset";

import { EventTypeSwitch } from "@/app/_components/calendar/event-type-switch";
import { QuickCreateMoreFields } from "@/app/_components/calendar/quick-create-more-fields";
import {
  QuickCreateHeader,
  QuickCreatePeekFields,
} from "@/app/_components/calendar/quick-create-peek-fields";
import { NotesSection } from "@/app/_components/event-form/compose-text-sections";
import type { DraftFormState } from "@/lib/draft-fields";
import { useSheetDrag } from "@/lib/hooks/use-sheet-drag";
import { quickCreateType } from "@/lib/quick-draft";
import type { QuickCreateType, QuickDraft, QuickTask } from "@/lib/quick-draft";
import type { Calendar, TaskList } from "@/lib/types/api";

interface QuickCreateSheetProps {
  draft: QuickDraft;
  busy: boolean;
  calendarId: string;
  calendars: Calendar[];
  outOfOfficeCalendars: Calendar[];
  onChange: (form: DraftFormState) => void;
  taskLists: TaskList[];
  onTypeChange: (type: QuickCreateType) => void;
  onTaskChange: (task: QuickTask) => void;
  onCancel: () => void;
  onSave: () => void;
}

export function QuickCreateSheet({
  draft,
  busy,
  calendarId,
  calendars,
  outOfOfficeCalendars,
  taskLists,
  onChange,
  onTypeChange,
  onTaskChange,
  onCancel,
  onSave,
}: QuickCreateSheetProps) {
  const keyboardInset = useKeyboardInset();
  const types: QuickCreateType[] = [
    ...(calendars.some((cal) => cal.writable) ? (["default"] as const) : []),
    ...(taskLists.length > 0 ? (["task"] as const) : []),
    ...(outOfOfficeCalendars.length > 0 ? (["outOfOffice"] as const) : []),
  ];
  const { sheetRef, peekRef, snap, expand, dragHandlers } = useSheetDrag(onCancel);

  return createPortal(
    <section
      ref={sheetRef}
      aria-label={draft.task === null ? "New event" : "New task"}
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
        {types.length > 1 && draft.source === null ? (
          <div className="mx-4 mt-3">
            <EventTypeSwitch value={quickCreateType(draft)} types={types} onChange={onTypeChange} />
          </div>
        ) : null}
        {draft.source === null ? null : (
          <p className="px-5 pt-3 type-footnote text-muted-foreground">
            {draft.source.kind === "event"
              ? "Saving turns the event into this task."
              : "Saving turns the task into this event."}
          </p>
        )}
        <QuickCreatePeekFields
          draft={draft}
          expanded={snap === "full"}
          taskLists={taskLists}
          onTaskChange={onTaskChange}
          onChange={onChange}
          onExpand={expand}
          onSave={onSave}
        />
      </div>
      <div className="min-h-0 flex-1 overflow-y-auto px-4 pb-[calc(env(safe-area-inset-bottom)+1rem)]">
        {draft.task === null ? (
          <QuickCreateMoreFields
            form={draft.form}
            calendarId={calendarId}
            calendars={calendars}
            outOfOfficeCalendars={outOfOfficeCalendars}
            onChange={onChange}
          />
        ) : (
          <div className="pt-5">
            <NotesSection form={draft.form} onChange={onChange} />
          </div>
        )}
      </div>
    </section>,
    document.body,
  );
}
