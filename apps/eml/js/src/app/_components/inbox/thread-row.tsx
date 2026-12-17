import { ListRow } from "@forthepeople/ui/components/list-section";
import { cn } from "@forthepeople/ui/lib/utils";

import { SwipeBackdrop, swipeButtonWidth } from "@/app/_components/inbox/swipe-backdrop";
import type { SwipeBackdropProps } from "@/app/_components/inbox/swipe-backdrop";
import { ThreadRowLink } from "@/app/_components/inbox/thread-row-link";
import { EmailContextMenu } from "@/components/email-context-menu";
import { isBin, trashLabel } from "@/lib/delete-forever";
import type { EmailContextTarget } from "@/lib/hooks/use-email-context-actions";
import { useSwipeRow } from "@/lib/hooks/use-swipe-row";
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
  onRestore: ((thread: ThreadSummary) => void) | undefined;
  onTrash: ((thread: ThreadSummary) => void) | undefined;
  onToggleRead: ((thread: ThreadSummary) => void) | undefined;
  onPasteSearch: (query: string) => void;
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

function openRowMenu(row: HTMLElement | null) {
  if (row === null) {
    return;
  }

  const box = row.getBoundingClientRect();

  row.dispatchEvent(
    new MouseEvent("contextmenu", {
      bubbles: true,
      cancelable: true,
      clientX: box.right - 48,
      clientY: box.top + box.height / 2,
    }),
  );
}

function bindThread(action: ((thread: ThreadSummary) => void) | undefined, thread: ThreadSummary) {
  return action === undefined
    ? undefined
    : () => {
        action(thread);
      };
}

function moveAction(archive: unknown, restore: unknown) {
  if (archive !== undefined) {
    return "archive";
  }

  return restore === undefined ? null : "restore";
}

function trailingButtons(move: unknown, trash: unknown): number {
  return 1 + (move === undefined ? 0 : 1) + (trash === undefined ? 0 : 1);
}

function useRowSwipe({
  thread,
  folder,
  selecting,
  onArchive,
  onRestore,
  onTrash,
  onToggleRead,
}: Pick<
  ThreadRowProps,
  "thread" | "folder" | "selecting" | "onArchive" | "onRestore" | "onTrash" | "onToggleRead"
>) {
  const move = bindThread(onArchive ?? onRestore, thread);
  const trash = bindThread(onTrash, thread);
  const toggleRead = selecting ? undefined : bindThread(onToggleRead, thread);
  const trashRemoves = !isBin(folder);
  const { rowRef, frameRef, handlers, closeRow, closeThen, dismiss } = useSwipeRow({
    right:
      toggleRead === undefined
        ? null
        : { reveal: swipeButtonWidth, full: toggleRead, removes: false },
    left: selecting
      ? null
      : {
          reveal: swipeButtonWidth * trailingButtons(move, trash),
          full: move ?? trash,
          removes: move !== undefined || trashRemoves,
        },
  });
  const backdrop: SwipeBackdropProps = {
    unread: thread.unreadCount > 0,
    move: moveAction(onArchive, onRestore),
    canTrash: trash !== undefined,
    trashLabel: trashLabel(folder),
    onToggleRead:
      toggleRead === undefined
        ? undefined
        : () => {
            closeThen(toggleRead);
          },
    onMove: () => {
      if (move !== undefined) {
        dismiss("left", move);
      }
    },
    onTrash: () => {
      if (trash !== undefined) {
        if (trashRemoves) {
          dismiss("left", trash);
        } else {
          closeThen(trash);
        }
      }
    },
    onMenu: () => {
      closeRow();
      openRowMenu(rowRef.current);
    },
  };

  return { rowRef, frameRef, handlers, backdrop };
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
  onRestore,
  onTrash,
  onToggleRead,
  onPasteSearch,
}: ThreadRowProps) {
  const { rowRef, frameRef, handlers, backdrop } = useRowSwipe({
    thread,
    folder,
    selecting,
    onArchive,
    onRestore,
    onTrash,
    onToggleRead,
  });

  return (
    <ListRow
      ref={frameRef}
      className="group/row touch-pan-y overflow-hidden p-0 not-first:before:right-4 not-first:before:left-4 not-first:before:z-10 not-first:before:scale-y-100 not-first:before:bg-foreground/10"
    >
      <SwipeBackdrop {...backdrop} />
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
