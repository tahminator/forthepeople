import { PaperclipIcon, StarIcon } from "lucide-react";
import { Link } from "react-router";

import { formatAge } from "@forthepeople/ui/lib/format";
import { useOnDwell } from "@forthepeople/ui/lib/hooks/use-on-dwell";
import { cn } from "@forthepeople/ui/lib/utils";

import { SenderAvatar } from "@/components/sender-avatar";
import { threadPath } from "@/lib/mail-folders";
import { usePrefetchThread } from "@/lib/queries/threads";
import { addressLabel, sentRecipients } from "@/lib/recipients";
import type { Address, ThreadFolder, ThreadSummary } from "@/lib/types/api";

interface ThreadRowLinkProps {
  thread: ThreadSummary;
  folder: ThreadFolder;
  now: number;
  backLabel: string;
}

function rowSender(thread: ThreadSummary, folder: ThreadFolder): string {
  return folder === "sent" ? sentRecipients(thread.to) : addressLabel(thread.from);
}

function rowAddress(thread: ThreadSummary, folder: ThreadFolder): Address | undefined {
  return folder === "sent" ? thread.to[0] : thread.from;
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

export function ThreadRowLink({ thread, folder, now, backLabel }: ThreadRowLinkProps) {
  const unread = thread.unreadCount > 0;
  const prefetch = usePrefetchThread();
  const ref = useOnDwell<HTMLAnchorElement>(() => {
    prefetch(thread);
  });

  return (
    <Link
      ref={ref}
      onPointerDown={() => {
        prefetch(thread);
      }}
      to={threadPath(thread.id)}
      state={{ backLabel }}
      preventScrollReset
      className="flex w-full items-start gap-2 px-4 py-1.5 outline-none focus-visible:bg-fill active:bg-fill"
    >
      <SenderAvatar address={rowAddress(thread, folder)} className="mt-1 mr-1" />
      <span className="flex min-w-0 flex-1 flex-col">
        <span className="flex items-baseline gap-2">
          <span
            className={cn(
              "min-w-0 truncate type-callout leading-[calc(20*var(--type-unit))]",
              unread ? "font-semibold" : "font-medium",
            )}
          >
            {unread ? <span className="sr-only">Unread, </span> : null}
            {rowSender(thread, folder)}
          </span>
          {thread.messageCount > 1 ? (
            <span className="type-footnote text-muted-foreground tabular-nums">
              {thread.messageCount}
              <span className="sr-only"> messages</span>
            </span>
          ) : null}
          <span className="ml-auto flex shrink-0 items-center gap-1.5 self-center type-footnote text-muted-foreground tabular-nums">
            {unread ? <span aria-hidden="true" className="size-2 rounded-full bg-primary" /> : null}
            {formatAge(thread.receivedAt, now)}
          </span>
        </span>
        <span className="flex items-center gap-2">
          <span
            className={cn(
              "min-w-0 flex-1 truncate type-footnote leading-[calc(16*var(--type-unit))]",
              unread ? "font-semibold" : "text-foreground/85",
            )}
          >
            {thread.subject === "" ? "(no subject)" : thread.subject}
          </span>
          <RowMeta thread={thread} />
        </span>
        <span className="line-clamp-2 h-[2lh] type-footnote leading-[calc(16*var(--type-unit))] text-muted-foreground">
          {thread.snippet}
        </span>
      </span>
    </Link>
  );
}
