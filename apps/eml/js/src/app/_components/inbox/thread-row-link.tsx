import { CheckIcon, PaperclipIcon, StarIcon } from "lucide-react";
import { Link } from "react-router";

import { formatAge } from "@forthepeople/ui/lib/format";
import { useOnDwell } from "@forthepeople/ui/lib/hooks/use-on-dwell";
import { cn } from "@forthepeople/ui/lib/utils";

import { SenderAvatar } from "@/components/sender-avatar";
import { useThreadLink } from "@/lib/hooks/use-thread-link";
import { usePrefetchThread } from "@/lib/queries/threads";
import { addressLabel, sentRecipients } from "@/lib/recipients";
import type { Address, ThreadFolder, ThreadSummary } from "@/lib/types/api";

interface ThreadRowLinkProps {
  thread: ThreadSummary;
  folder: ThreadFolder;
  now: number;
  backLabel: string;
  mailboxColor: string | undefined;
  selecting: boolean;
  selected: boolean;
  onToggleSelect: () => void;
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

function SelectableAvatar({
  thread,
  folder,
  mailboxColor,
  selected,
  onToggleSelect,
}: Pick<ThreadRowLinkProps, "thread" | "folder" | "mailboxColor" | "selected" | "onToggleSelect">) {
  return (
    <button
      type="button"
      aria-label={selected ? "Deselect conversation" : "Select conversation"}
      aria-pressed={selected}
      onClick={onToggleSelect}
      className="shrink-0 self-start pt-2.5 pr-3 pb-1.5 pl-4 outline-none active:opacity-70"
    >
      {selected ? (
        <span className="flex size-10 animate-in items-center justify-center rounded-full bg-primary text-primary-foreground duration-150 zoom-in-75">
          <CheckIcon className="size-5" strokeWidth={3} />
        </span>
      ) : (
        <SenderAvatar address={rowAddress(thread, folder)} badgeClassName={mailboxColor} />
      )}
    </button>
  );
}

function RowText({ thread, folder, now }: Pick<ThreadRowLinkProps, "thread" | "folder" | "now">) {
  const unread = thread.unreadCount > 0;

  return (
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
  );
}

const rowTextClass =
  "flex min-w-0 flex-1 items-start py-1.5 pr-4 text-left outline-none focus-visible:bg-fill active:bg-fill";

export function ThreadRowLink({
  thread,
  folder,
  now,
  backLabel,
  mailboxColor,
  selecting,
  selected,
  onToggleSelect,
}: ThreadRowLinkProps) {
  const link = useThreadLink(thread.id, backLabel, folder);

  const prefetch = usePrefetchThread();
  const ref = useOnDwell<HTMLAnchorElement>(() => {
    prefetch(thread);
  });

  return (
    <div className="flex w-full items-stretch">
      <SelectableAvatar
        thread={thread}
        folder={folder}
        mailboxColor={mailboxColor}
        selected={selected}
        onToggleSelect={onToggleSelect}
      />
      {selecting ? (
        <button
          type="button"
          aria-pressed={selected}
          data-thread-id={thread.id}
          onClick={onToggleSelect}
          className={rowTextClass}
        >
          <RowText thread={thread} folder={folder} now={now} />
        </button>
      ) : (
        <Link
          ref={ref}
          data-thread-id={thread.id}
          onPointerDown={() => {
            prefetch(thread);
          }}
          to={link.to}
          state={link.state}
          preventScrollReset
          className={rowTextClass}
        >
          <RowText thread={thread} folder={folder} now={now} />
        </Link>
      )}
    </div>
  );
}
