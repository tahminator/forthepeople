import { ClockIcon, UsersIcon, XIcon } from "lucide-react";

import { Button } from "@/components/ui/button";
import { Spinner } from "@/components/ui/spinner";
import { slotWhenLabel } from "@/lib/calendar-format";
import { useKeyboardInset } from "@/lib/hooks/use-keyboard-inset";
import type { QuickDraft } from "@/lib/hooks/use-quick-create";

interface QuickCreateSheetProps {
  draft: QuickDraft;
  busy: boolean;
  onTitleChange: (title: string) => void;
  onCancel: () => void;
  onSave: () => void;
  onMoreOptions: () => void;
}

export function QuickCreateSheet({
  draft,
  busy,
  onTitleChange,
  onCancel,
  onSave,
  onMoreOptions,
}: QuickCreateSheetProps) {
  const keyboardInset = useKeyboardInset();

  return (
    <section
      aria-label="New event"
      className="fixed inset-x-0 bottom-0 z-40 mx-auto w-full max-w-2xl animate-in rounded-t-[26px] bg-popover/95 pb-[calc(env(safe-area-inset-bottom)+1rem)] text-popover-foreground shadow-[0_-8px_40px_rgba(0,0,0,0.2)] backdrop-blur-xl duration-200 slide-in-from-bottom dark:ring-[0.5px] dark:ring-white/10"
      style={{ bottom: keyboardInset }}
    >
      <button
        type="button"
        aria-label="More options"
        onClick={onMoreOptions}
        className="mx-auto mt-2 block h-5 w-16 outline-none"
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
          value={draft.title}
          enterKeyHint="done"
          onChange={(event) => {
            onTitleChange(event.target.value);
          }}
          className="w-full bg-transparent type-title2 font-semibold outline-none placeholder:text-muted-foreground"
        />
      </form>
      <div className="mx-4 mt-3 divide-y divide-border/40 overflow-hidden rounded-2xl bg-card/80">
        <button
          type="button"
          onClick={onMoreOptions}
          className="flex min-h-12 w-full items-center gap-3 px-4 text-left type-body text-foreground outline-none active:bg-fill"
        >
          <ClockIcon aria-hidden="true" className="size-5 shrink-0 text-muted-foreground" />
          {slotWhenLabel(draft.start, draft.end)}
        </button>
        <button
          type="button"
          onClick={onMoreOptions}
          className="flex min-h-12 w-full items-center gap-3 px-4 text-left type-body text-muted-foreground outline-none active:bg-fill"
        >
          <UsersIcon aria-hidden="true" className="size-5 shrink-0" />
          Add guests
        </button>
      </div>
    </section>
  );
}
