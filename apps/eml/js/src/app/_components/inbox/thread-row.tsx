import { ArchiveIcon, Trash2Icon } from "lucide-react";

import { ListRow } from "@forthepeople/ui/components/list-section";
import { cn } from "@forthepeople/ui/lib/utils";

import { ThreadRowLink } from "@/app/_components/inbox/thread-row-link";
import { EmailContextMenu } from "@/components/email-context-menu";
import type { EmailContextTarget } from "@/lib/hooks/use-email-context-actions";
import { useSwipeRow } from "@/lib/hooks/use-swipe-row";
import type { SwipeDirection } from "@/lib/hooks/use-swipe-row";
import { mailboxColorClass } from "@/lib/mailbox-colors";
import type { Mailbox, ThreadFolder, ThreadSummary } from "@/lib/types/api";

interface ThreadRowProps {
  thread: ThreadSummary;
  folder: ThreadFolder;
  mailbox: Mailbox | null;
  now: number;
  backLabel: string;
  selecting: boolean;
  selected: boolean;
  onToggleSelect: (threadId: string) => void;
  onArchive: ((thread: ThreadSummary) => void) | undefined;
  onTrash: ((thread: ThreadSummary) => void) | undefined;
  onPasteSearch: (query: string) => void;
}

function SwipeBackdrop({ onRun }: { onRun: (direction: SwipeDirection) => void }) {
  return (
    <div className="absolute inset-0 flex items-stretch justify-between text-white group-data-[swipe=left]/row:bg-destructive group-data-[swipe=right]/row:bg-success">
      <button
        type="button"
        tabIndex={-1}
        aria-label="Archive"
        className="invisible flex w-22 items-center justify-center group-data-[swipe=right]/row:visible"
        onClick={() => {
          onRun("right");
        }}
      >
        <ArchiveIcon className="size-5" />
      </button>
      <button
        type="button"
        tabIndex={-1}
        aria-label="Move to Trash"
        className="invisible flex w-22 items-center justify-center group-data-[swipe=left]/row:visible"
        onClick={() => {
          onRun("left");
        }}
      >
        <Trash2Icon className="size-5" />
      </button>
    </div>
  );
}

type RowContextOptions = Pick<
  ThreadRowProps,
  | "thread"
  | "folder"
  | "backLabel"
  | "selecting"
  | "onToggleSelect"
  | "onArchive"
  | "onTrash"
  | "onPasteSearch"
>;

function rowContextTarget({
  thread,
  folder,
  backLabel,
  selecting,
  onToggleSelect,
  onArchive,
  onTrash,
  onPasteSearch,
}: RowContextOptions): EmailContextTarget {
  return {
    threadId: thread.id,
    messageId: thread.latestMessageId,
    subject: thread.subject,
    snippet: thread.snippet,
    from: thread.from,
    isStarred: thread.isStarred,
    isUnread: thread.unreadCount > 0,
    folder,
    summary: thread,
    backLabel,
    showOpen: true,
    onArchive:
      onArchive === undefined
        ? undefined
        : () => {
            onArchive(thread);
          },
    onTrash:
      onTrash === undefined
        ? undefined
        : () => {
            onTrash(thread);
          },
    onPaste: onPasteSearch,
    onSelectThread: selecting
      ? undefined
      : () => {
          onToggleSelect(thread.id);
        },
  };
}

export function ThreadRow({
  thread,
  folder,
  mailbox,
  now,
  backLabel,
  selecting,
  selected,
  onToggleSelect,
  onArchive,
  onTrash,
  onPasteSearch,
}: ThreadRowProps) {
  const { rowRef, frameRef, run, handlers } = useSwipeRow({
    onRight:
      selecting || onArchive === undefined
        ? undefined
        : () => {
            onArchive(thread);
          },
    onLeft:
      selecting || onTrash === undefined
        ? undefined
        : () => {
            onTrash(thread);
          },
  });

  return (
    <ListRow
      ref={frameRef}
      className="group/row touch-pan-y overflow-hidden p-0 not-first:before:right-4 not-first:before:left-4 not-first:before:z-10 not-first:before:scale-y-100 not-first:before:bg-foreground/10"
    >
      <SwipeBackdrop onRun={run} />
      <EmailContextMenu
        target={rowContextTarget({
          thread,
          folder,
          backLabel,
          selecting,
          onToggleSelect,
          onArchive,
          onTrash,
          onPasteSearch,
        })}
      >
        <div
          ref={rowRef}
          className={cn(
            "relative w-full bg-card",
            selected && "bg-[color-mix(in_srgb,var(--primary)_12%,var(--card))]",
          )}
          {...handlers}
        >
          <ThreadRowLink
            thread={thread}
            folder={folder}
            now={now}
            backLabel={backLabel}
            mailboxColor={mailbox === null ? undefined : mailboxColorClass[mailbox.color]}
            selecting={selecting}
            selected={selected}
            onToggleSelect={() => {
              onToggleSelect(thread.id);
            }}
          />
        </div>
      </EmailContextMenu>
    </ListRow>
  );
}
