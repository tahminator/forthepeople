import { ArchiveIcon, PaperclipIcon, StarIcon, Trash2Icon } from "lucide-react";
import { Link } from "react-router";

import { ListRow } from "@/components/list-section";
import { formatAge } from "@/lib/format";
import { useSwipeRow } from "@/lib/hooks/use-swipe-row";
import { threadPath } from "@/lib/mail-folders";
import { mailboxColorClass } from "@/lib/mailbox-colors";
import { addressLabel, sentRecipients } from "@/lib/recipients";
import type { Mailbox, ThreadFolder, ThreadSummary } from "@/lib/types/api";
import { cn } from "@/lib/utils";

interface ThreadRowProps {
  thread: ThreadSummary;
  folder: ThreadFolder;
  mailbox: Mailbox | null;
  now: number;
  backLabel: string;
  onArchive: ((thread: ThreadSummary) => void) | undefined;
  onTrash: ((thread: ThreadSummary) => void) | undefined;
}

function rowSender(thread: ThreadSummary, folder: ThreadFolder): string {
  return folder === "sent" ? sentRecipients(thread.to) : addressLabel(thread.from);
}

function SwipeBackdrop() {
  return (
    <div
      aria-hidden="true"
      className="absolute inset-0 flex items-center justify-between px-6 text-white group-data-[swipe=left]/row:bg-destructive group-data-[swipe=right]/row:bg-success"
    >
      <ArchiveIcon className="size-5" />
      <Trash2Icon className="size-5" />
    </div>
  );
}

function RowMeta({ thread }: { thread: ThreadSummary }) {
  return (
    <span className="flex shrink-0 items-center gap-1.5 text-muted-foreground">
      {thread.hasAttachments ? (
        <PaperclipIcon className="size-3.5" aria-label="Has attachments" />
      ) : null}
      {thread.isStarred ? (
        <StarIcon className="size-3.5 fill-warning text-warning" aria-label="Starred" />
      ) : null}
    </span>
  );
}

function ThreadRowLink({
  thread,
  folder,
  now,
  backLabel,
}: Pick<ThreadRowProps, "thread" | "folder" | "now" | "backLabel">) {
  const unread = thread.unreadCount > 0;

  return (
    <Link
      to={threadPath(thread.id)}
      state={{ backLabel }}
      preventScrollReset
      className="flex min-h-13 w-full items-start gap-2 px-4 py-2.5 outline-none focus-visible:bg-fill active:bg-fill"
    >
      <span className="flex h-5.5 w-2.5 shrink-0 items-center justify-center">
        {unread ? <span aria-hidden="true" className="size-2.5 rounded-full bg-primary" /> : null}
      </span>
      <span className="flex min-w-0 flex-1 flex-col">
        <span className="flex items-baseline gap-2">
          <span className={cn("min-w-0 truncate type-body", unread ? "font-semibold" : null)}>
            {unread ? <span className="sr-only">Unread, </span> : null}
            {rowSender(thread, folder)}
          </span>
          {thread.messageCount > 1 ? (
            <span className="type-subheadline text-muted-foreground">
              {thread.messageCount}
              <span className="sr-only"> messages</span>
            </span>
          ) : null}
          <span className="ml-auto shrink-0 type-subheadline text-muted-foreground">
            {formatAge(thread.receivedAt, now)}
          </span>
        </span>
        <span className="flex items-center gap-2">
          <span
            className={cn(
              "min-w-0 flex-1 truncate type-subheadline",
              unread ? "font-medium" : null,
            )}
          >
            {thread.subject === "" ? "(no subject)" : thread.subject}
          </span>
          <RowMeta thread={thread} />
        </span>
        <span className="line-clamp-2 type-subheadline text-muted-foreground">
          {thread.snippet}
        </span>
      </span>
    </Link>
  );
}

export function ThreadRow({
  thread,
  folder,
  mailbox,
  now,
  backLabel,
  onArchive,
  onTrash,
}: ThreadRowProps) {
  const { rowRef, frameRef, handlers } = useSwipeRow({
    onRight:
      onArchive === undefined
        ? undefined
        : () => {
            onArchive(thread);
          },
    onLeft:
      onTrash === undefined
        ? undefined
        : () => {
            onTrash(thread);
          },
  });

  return (
    <ListRow
      ref={frameRef}
      className="group/row touch-pan-y overflow-hidden p-0 not-first:before:left-8"
    >
      <SwipeBackdrop />
      <div ref={rowRef} className="relative w-full bg-card" {...handlers}>
        {mailbox === null ? null : (
          <span
            aria-hidden="true"
            className={cn(
              "absolute inset-y-2 left-0 w-1 rounded-r-full",
              mailboxColorClass[mailbox.color],
            )}
          />
        )}
        <ThreadRowLink thread={thread} folder={folder} now={now} backLabel={backLabel} />
      </div>
    </ListRow>
  );
}
