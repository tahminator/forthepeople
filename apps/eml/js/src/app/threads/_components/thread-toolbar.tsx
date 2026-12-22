import {
  ArchiveIcon,
  ChevronLeftIcon,
  ChevronRightIcon,
  ForwardIcon,
  InboxIcon,
  MailIcon,
  ReplyAllIcon,
  ReplyIcon,
  StarIcon,
  Trash2Icon,
} from "lucide-react";
import type { LucideIcon } from "lucide-react";
import { Link } from "react-router";

import { Button } from "@forthepeople/ui/components/ui/button";
import { cn } from "@forthepeople/ui/lib/utils";

import { replyPath } from "@/lib/mail-folders";
import type { ReplyMode } from "@/lib/mail-folders";

interface StarButtonProps {
  starred: boolean;
  onStar: () => void;
}

export function StarButton({ starred, onStar }: StarButtonProps) {
  return (
    <Button
      variant="ghost"
      size="icon-lg"
      className="rounded-full glass-sm text-foreground"
      aria-label={starred ? "Remove star" : "Star"}
      aria-pressed={starred}
      aria-keyshortcuts="S"
      onClick={onStar}
    >
      <StarIcon className={cn(starred ? "fill-warning text-warning" : null)} />
    </Button>
  );
}

interface QueueButtonsProps {
  onPrev: (() => void) | undefined;
  onNext: (() => void) | undefined;
}

export function QueueButtons({ onPrev, onNext }: QueueButtonsProps) {
  if (onPrev === undefined && onNext === undefined) {
    return null;
  }

  return (
    <div className="flex items-center gap-2 pointer-coarse:hidden">
      <Button
        variant="ghost"
        size="icon-lg"
        className="rounded-full glass-sm text-foreground"
        aria-label="Previous conversation"
        aria-keyshortcuts="ArrowLeft"
        disabled={onPrev === undefined}
        onClick={onPrev}
      >
        <ChevronLeftIcon />
      </Button>
      <Button
        variant="ghost"
        size="icon-lg"
        className="rounded-full glass-sm text-foreground"
        aria-label="Next conversation"
        aria-keyshortcuts="ArrowRight"
        disabled={onNext === undefined}
        onClick={onNext}
      >
        <ChevronRightIcon />
      </Button>
    </div>
  );
}

const replies: { mode: ReplyMode; label: string; key: string; Icon: LucideIcon }[] = [
  { mode: "reply", label: "Reply", key: "R", Icon: ReplyIcon },
  { mode: "reply_all", label: "Reply all", key: "A", Icon: ReplyAllIcon },
  { mode: "forward", label: "Forward", key: "F", Icon: ForwardIcon },
];

interface ThreadActionBarProps {
  messageId: string;
  onArchive: (() => void) | undefined;
  onRestore: (() => void) | undefined;
  onTrash: (() => void) | undefined;
  trashLabel: string;
  onMarkUnread: () => void;
}

const barButton = "rounded-full text-foreground";

export function ThreadActionBar({
  messageId,
  onArchive,
  onRestore,
  onTrash,
  trashLabel,
  onMarkUnread,
}: ThreadActionBarProps) {
  return (
    <div className="pointer-events-none fixed inset-x-0 bottom-0 z-30 flex justify-center px-4 pb-[max(calc(env(safe-area-inset-bottom)-0.5rem),1rem)]">
      <div
        role="toolbar"
        aria-label="Conversation actions"
        className="pointer-events-auto flex items-center gap-0.5 rounded-full glass p-1"
      >
        {onRestore === undefined ? null : (
          <Button
            variant="ghost"
            size="icon-lg"
            className={barButton}
            aria-label="Move to Inbox"
            onClick={onRestore}
          >
            <InboxIcon />
          </Button>
        )}
        {onArchive === undefined ? null : (
          <Button
            variant="ghost"
            size="icon-lg"
            className={barButton}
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
            className={barButton}
            aria-label={trashLabel}
            aria-keyshortcuts="#"
            onClick={onTrash}
          >
            <Trash2Icon />
          </Button>
        )}
        <Button
          variant="ghost"
          size="icon-lg"
          className={barButton}
          aria-label="Mark as unread"
          aria-keyshortcuts="U"
          onClick={onMarkUnread}
        >
          <MailIcon />
        </Button>
        <span aria-hidden="true" className="mx-1 h-5 w-px bg-foreground/15" />
        {replies.map(({ mode, label, key, Icon }) => (
          <Button
            key={mode}
            variant="ghost"
            size="icon-lg"
            className={cn(barButton, mode === "reply" && "text-primary")}
            asChild
          >
            <Link to={replyPath(mode, messageId)} aria-label={label} aria-keyshortcuts={key}>
              <Icon />
            </Link>
          </Button>
        ))}
      </div>
    </div>
  );
}
