import { ClockIcon, SlidersHorizontalIcon, XIcon } from "lucide-react";
import { createPortal } from "react-dom";

import { GuestField } from "@/components/guest-field";
import { Button } from "@/components/ui/button";
import { Spinner } from "@/components/ui/spinner";
import { slotWhenLabel } from "@/lib/calendar-format";
import type { GuestChip } from "@/lib/guests";
import { useKeyboardInset } from "@/lib/hooks/use-keyboard-inset";
import type { QuickDraft } from "@/lib/hooks/use-quick-create";
import { useSheetDrag } from "@/lib/hooks/use-sheet-drag";

function TitleField({
  title,
  onTitleChange,
  onSave,
}: {
  title: string;
  onTitleChange: (title: string) => void;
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
        placeholder="New Event"
        value={title}
        enterKeyHint="done"
        onChange={(event) => {
          onTitleChange(event.target.value);
        }}
        className="w-full bg-transparent type-title2 font-semibold outline-none placeholder:text-muted-foreground"
      />
    </form>
  );
}

interface QuickCreateSheetProps {
  draft: QuickDraft;
  busy: boolean;
  onTitleChange: (title: string) => void;
  onGuestsChange: (guests: GuestChip[]) => void;
  onCancel: () => void;
  onSave: () => void;
  onMoreOptions: () => void;
}

const rowClass =
  "flex min-h-12 w-full items-center gap-3 px-4 text-left type-body outline-none active:bg-fill";

export function QuickCreateSheet({
  draft,
  busy,
  onTitleChange,
  onGuestsChange,
  onCancel,
  onSave,
  onMoreOptions,
}: QuickCreateSheetProps) {
  const keyboardInset = useKeyboardInset();
  const { sheetRef, peekRef, snap, dragHandlers } = useSheetDrag(onCancel);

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
      <div ref={peekRef} className="shrink-0 pb-[calc(env(safe-area-inset-bottom)+1rem)]">
        <div
          {...dragHandlers}
          className="cursor-grab touch-none select-none active:cursor-grabbing"
        >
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
        <TitleField title={draft.title} onTitleChange={onTitleChange} onSave={onSave} />
        <div className="mx-4 mt-3 divide-y divide-border/40 overflow-hidden rounded-2xl bg-card/80">
          <button type="button" onClick={onMoreOptions} className={`${rowClass} text-foreground`}>
            <ClockIcon aria-hidden="true" className="size-5 shrink-0 text-muted-foreground" />
            {slotWhenLabel(draft.start, draft.end)}
          </button>
          <GuestField label="Guests" guests={draft.guests} onChange={onGuestsChange} />
        </div>
      </div>
      <div className="min-h-0 flex-1 overflow-y-auto px-4 pb-[calc(env(safe-area-inset-bottom)+1rem)]">
        <div className="overflow-hidden rounded-2xl bg-card/80">
          <button type="button" onClick={onMoreOptions} className={`${rowClass} text-primary`}>
            <SlidersHorizontalIcon aria-hidden="true" className="size-5 shrink-0" />
            Location, notes, repeat and more
          </button>
        </div>
      </div>
    </section>,
    document.body,
  );
}
