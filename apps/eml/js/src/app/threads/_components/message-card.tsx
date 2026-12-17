import { Card } from "@forthepeople/ui/components/ui/card";
import { formatDateTime } from "@forthepeople/ui/lib/format";

import { AttachmentRows } from "@/app/threads/_components/attachment-rows";
import { MessageBody } from "@/app/threads/_components/message-body";
import { ReplyActions } from "@/app/threads/_components/reply-actions";
import { useMessageCard } from "@/app/threads/_hooks/use-message-card";
import { EmailContextMenu } from "@/components/email-context-menu";
import { addressLabel, formatAddresses } from "@/lib/recipients";
import type { Thread, ThreadMessage } from "@/lib/types/api";

interface MessageCardProps {
  thread: Thread;
  message: ThreadMessage;
  latest: boolean;
  onStar: () => void;
  onArchive: () => void;
  onTrash: () => void;
  onMarkUnread: () => void;
}

function MessageHeader({ message }: { message: ThreadMessage }) {
  const recipients = message.to.length > 0 ? formatAddresses(message.to) : "Undisclosed recipients";

  return (
    <div className="grid grid-cols-1 gap-y-0.5 sm:grid-cols-[minmax(0,1fr)_auto] sm:items-baseline sm:gap-x-3">
      <div className="flex min-w-0 items-baseline gap-1.5">
        {message.from.name === "" ? (
          <span className="min-w-0 truncate type-headline">{message.from.email}</span>
        ) : (
          <>
            <span className="max-w-[60%] shrink-0 truncate type-headline">{message.from.name}</span>
            <span className="min-w-0 truncate type-footnote text-muted-foreground">
              {message.from.email}
            </span>
          </>
        )}
      </div>
      <div className="min-w-0 type-footnote break-words text-muted-foreground sm:col-span-2">
        {recipients}
      </div>
      {message.cc.length > 0 ? (
        <div className="min-w-0 type-footnote break-words text-muted-foreground sm:col-span-2">
          Cc: {formatAddresses(message.cc)}
        </div>
      ) : null}
      <span className="shrink-0 type-footnote text-muted-foreground sm:col-start-2 sm:row-start-1">
        {formatDateTime(message.receivedAt)}
      </span>
    </div>
  );
}

export function MessageCard({
  thread,
  message,
  latest,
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
          <MessageHeader message={message} />
          <MessageBody message={message} mailboxId={thread.mailboxId} />
          <AttachmentRows messageId={message.id} attachments={message.attachments} />
          <ReplyActions messageId={message.id} />
        </div>
      </Card>
    </EmailContextMenu>
  );
}
