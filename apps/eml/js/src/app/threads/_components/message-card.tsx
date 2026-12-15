import { AttachmentRows } from "@/app/threads/_components/attachment-rows";
import { MessageBody } from "@/app/threads/_components/message-body";
import { ReplyActions } from "@/app/threads/_components/reply-actions";
import { useMessageCard } from "@/app/threads/_hooks/use-message-card";
import { EmailContextMenu } from "@/components/email-context-menu";
import { Card } from "@/components/ui/card";
import { formatDateTime } from "@/lib/format";
import { addressLabel, formatAddresses, recipientSummary } from "@/lib/recipients";
import type { Thread, ThreadMessage } from "@/lib/types/api";
import { cn } from "@/lib/utils";

interface MessageCardProps {
  thread: Thread;
  message: ThreadMessage;
  latest: boolean;
  mine: Set<string>;
  onStar: () => void;
  onArchive: () => void;
  onTrash: () => void;
  onMarkUnread: () => void;
}

function Recipients({
  message,
  mine,
  open,
  onToggle,
}: {
  message: ThreadMessage;
  mine: Set<string>;
  open: boolean;
  onToggle: () => void;
}) {
  return (
    <button
      type="button"
      aria-expanded={open}
      onClick={onToggle}
      className="mt-0.5 block w-full text-left type-footnote text-muted-foreground"
    >
      {open ? (
        <span className="flex flex-col gap-0.5 break-words">
          <span>From: {formatAddresses([message.from])}</span>
          <span>To: {formatAddresses(message.to)}</span>
          {message.cc.length > 0 ? <span>Cc: {formatAddresses(message.cc)}</span> : null}
        </span>
      ) : (
        <span className="truncate">{recipientSummary(message.to, message.cc, mine)}</span>
      )}
    </button>
  );
}

export function MessageCard({
  thread,
  message,
  latest,
  mine,
  onStar,
  onArchive,
  onTrash,
  onMarkUnread,
}: MessageCardProps) {
  const card = useMessageCard(!message.isRead || latest);
  const contextTarget = {
    threadId: thread.id,
    messageId: message.id,
    subject: message.subject === "" ? thread.subject : message.subject,
    snippet: message.snippet,
    from: message.from,
    isStarred: thread.isStarred,
    isUnread: false,
    showReplyAll: true,
    onToggleStar: onStar,
    onToggleRead: onMarkUnread,
    onArchive,
    onTrash,
  };

  if (!card.expanded) {
    return (
      <EmailContextMenu target={contextTarget}>
        <Card size="sm">
          <button
            type="button"
            onClick={card.expand}
            className="flex w-full flex-col gap-0.5 px-(--card-spacing) text-left active:opacity-70"
          >
            <span className="flex items-baseline justify-between gap-3">
              <span className="truncate type-headline">{addressLabel(message.from)}</span>
              <span className="shrink-0 type-footnote text-muted-foreground">
                {formatDateTime(message.receivedAt)}
              </span>
            </span>
            <span className="truncate type-subheadline text-muted-foreground">
              {message.snippet}
            </span>
          </button>
        </Card>
      </EmailContextMenu>
    );
  }

  return (
    <EmailContextMenu target={contextTarget}>
      <Card>
        <div className="flex flex-col gap-4 px-(--card-spacing)">
          <div className="flex flex-col">
            <div className="flex items-baseline justify-between gap-3">
              <span className={cn("min-w-0 truncate type-headline")}>
                {addressLabel(message.from)}
              </span>
              <span className="shrink-0 type-footnote text-muted-foreground">
                {formatDateTime(message.receivedAt)}
              </span>
            </div>
            <Recipients
              message={message}
              mine={mine}
              open={card.showRecipients}
              onToggle={card.toggleRecipients}
            />
          </div>
          <MessageBody message={message} />
          <AttachmentRows messageId={message.id} attachments={message.attachments} />
          <ReplyActions messageId={message.id} />
        </div>
      </Card>
    </EmailContextMenu>
  );
}
