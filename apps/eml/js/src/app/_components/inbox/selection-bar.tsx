import {
  ArchiveIcon,
  CheckCheckIcon,
  InboxIcon,
  MailIcon,
  MailOpenIcon,
  Trash2Icon,
  XIcon,
} from "lucide-react";
import type { ReactNode } from "react";

import { Button } from "@forthepeople/ui/components/ui/button";
import { cn } from "@forthepeople/ui/lib/utils";

import type { ThreadSelection } from "@/app/_hooks/use-thread-selection";

interface SelectionBarProps {
  selection: ThreadSelection;
  onArchive: (() => void) | undefined;
  onRestore: (() => void) | undefined;
  onTrash: (() => void) | undefined;
  trashLabel: string;
  onToggleRead: () => void;
}

interface BarButtonProps {
  label: string;
  shortcut?: string;
  destructive?: boolean;
  onClick: (() => void) | undefined;
  children: ReactNode;
}

function BarButton({ label, shortcut, destructive = false, onClick, children }: BarButtonProps) {
  if (onClick === undefined) {
    return null;
  }

  return (
    <Button
      variant="ghost"
      size="icon-lg"
      className={cn("rounded-full", destructive ? "text-destructive" : "text-foreground")}
      aria-label={label}
      aria-keyshortcuts={shortcut}
      onClick={onClick}
    >
      {children}
    </Button>
  );
}

export function SelectionBar({
  selection,
  onArchive,
  onRestore,
  onTrash,
  trashLabel,
  onToggleRead,
}: SelectionBarProps) {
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
        <BarButton label="Move to Inbox" onClick={onRestore}>
          <InboxIcon />
        </BarButton>
        <BarButton label="Archive" shortcut="E" onClick={onArchive}>
          <ArchiveIcon />
        </BarButton>
        <BarButton label={trashLabel} shortcut="#" destructive onClick={onTrash}>
          <Trash2Icon />
        </BarButton>
      </div>
    </div>
  );
}
