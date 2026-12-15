import { ArchiveIcon, Trash2Icon } from "lucide-react";

import { ThreadRowLink } from "@/app/_components/inbox/thread-row-link";
import { ListRow } from "@/components/list-section";
import { useSwipeRow } from "@/lib/hooks/use-swipe-row";
import type { SwipeDirection } from "@/lib/hooks/use-swipe-row";
import { mailboxColorClass } from "@/lib/mailbox-colors";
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

export function ThreadRow({
  thread,
  folder,
  mailbox,
  now,
  backLabel,
  onArchive,
  onTrash,
}: ThreadRowProps) {
  const { rowRef, frameRef, run, handlers } = useSwipeRow({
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
      className="group/row touch-pan-y overflow-hidden p-0 not-first:before:left-8 not-first:before:z-10 not-first:before:scale-y-100 not-first:before:bg-foreground/10"
    >
      <SwipeBackdrop onRun={run} />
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
