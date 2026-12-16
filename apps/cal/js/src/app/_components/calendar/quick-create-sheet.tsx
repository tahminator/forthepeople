import { UsersIcon, XIcon } from "lucide-react";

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
      className="fixed inset-x-0 bottom-0 z-40 mx-auto w-full max-w-2xl animate-in rounded-t-[34px] bg-popover pb-[calc(env(safe-area-inset-bottom)+1rem)] text-popover-foreground shadow-[0_-8px_48px_rgba(0,0,0,0.25)] duration-200 slide-in-from-bottom dark:ring-[0.5px] dark:ring-white/10"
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
        <Button className="h-11 rounded-full px-5" disabled={busy} onClick={onSave}>
          {busy ? <Spinner /> : null}
          Save
        </Button>
      </div>
      <form
        className="flex flex-col gap-1 pt-4 pr-5 pl-16"
        onSubmit={(event) => {
          event.preventDefault();
          onSave();
        }}
      >
        <input
          aria-label="Title"
          placeholder="Add title"
          value={draft.title}
          enterKeyHint="done"
          onChange={(event) => {
            onTitleChange(event.target.value);
          }}
          className="w-full bg-transparent type-title1 outline-none placeholder:text-muted-foreground"
        />
        <button
          type="button"
          onClick={onMoreOptions}
          className="text-left type-body text-foreground outline-none"
        >
          {slotWhenLabel(draft.start, draft.end)}
        </button>
      </form>
      <button
        type="button"
        onClick={onMoreOptions}
        className="mt-3 flex min-h-12 w-full items-center gap-5 px-5 text-left type-body text-muted-foreground outline-none active:bg-fill"
      >
        <UsersIcon aria-hidden="true" className="size-6 shrink-0" />
        Add guests
      </button>
    </section>
  );
}
