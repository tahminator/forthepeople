import {
  ArchiveIcon,
  CheckCheckIcon,
  MailIcon,
  MailOpenIcon,
  Trash2Icon,
  XIcon,
} from "lucide-react";

import { Button } from "@forthepeople/ui/components/ui/button";

import type { ThreadSelection } from "@/app/_hooks/use-thread-selection";

interface SelectionBarProps {
  selection: ThreadSelection;
  onArchive: (() => void) | undefined;
  onTrash: (() => void) | undefined;
  onToggleRead: () => void;
}

export function SelectionBar({ selection, onArchive, onTrash, onToggleRead }: SelectionBarProps) {
  const anyUnread = selection.selected.some((thread) => thread.unreadCount > 0);

  return (
    <div className="pointer-events-none fixed inset-x-0 bottom-0 z-30 flex justify-center px-4 pb-[max(calc(env(safe-area-inset-bottom)-0.5rem),1rem)]">
      <div
        role="toolbar"
        aria-label="Selected conversations"
        className="pointer-events-auto flex animate-in items-center gap-0.5 rounded-full glass p-1 duration-200 fade-in slide-in-from-bottom-4"
      >
        <Button
          variant="ghost"
          size="icon-lg"
          className="rounded-full text-foreground"
          aria-label="Cancel selection"
          aria-keyshortcuts="Escape"
          onClick={selection.clear}
        >
          <XIcon />
        </Button>
        <span
          className="min-w-20 px-1 text-center type-subheadline font-semibold tabular-nums"
          aria-live="polite"
        >
          {selection.selected.length} selected
        </span>
        <Button
          variant="ghost"
          size="icon-lg"
          className="rounded-full text-foreground"
          aria-label="Select all"
          onClick={selection.selectAll}
        >
          <CheckCheckIcon />
        </Button>
        <span aria-hidden="true" className="mx-1 h-5 w-px bg-foreground/15" />
        <Button
          variant="ghost"
          size="icon-lg"
          className="rounded-full text-foreground"
          aria-label={anyUnread ? "Mark as read" : "Mark as unread"}
          onClick={onToggleRead}
        >
          {anyUnread ? <MailOpenIcon /> : <MailIcon />}
        </Button>
        {onArchive === undefined ? null : (
          <Button
            variant="ghost"
            size="icon-lg"
            className="rounded-full text-foreground"
            aria-label="Archive"
            aria-keyshortcuts="E"
            onClick={onArchive}
          >
            <ArchiveIcon />
          </Button>
        )}
        {onTrash === undefined ? null : (
          <Button
            variant="ghost"
            size="icon-lg"
            className="rounded-full text-destructive"
            aria-label="Move to Trash"
            aria-keyshortcuts="#"
            onClick={onTrash}
          >
            <Trash2Icon />
          </Button>
        )}
      </div>
    </div>
  );
}
