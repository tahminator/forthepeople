import { Card } from "@forthepeople/ui/components/ui/card";
import { useNow } from "@forthepeople/ui/lib/hooks/use-now";

import { AttachmentRows } from "@/app/threads/_components/attachment-rows";
import { MessageBody } from "@/app/threads/_components/message-body";
import { CollapsedSummary, MessageHeader } from "@/app/threads/_components/message-header";
import { useMessageCard } from "@/app/threads/_hooks/use-message-card";
import { EmailContextMenu } from "@/components/email-context-menu";
import type { Thread, ThreadFolder, ThreadMessage } from "@/lib/types/api";

interface MessageCardProps {
  thread: Thread;
  message: ThreadMessage;
  latest: boolean;
  folder: ThreadFolder | null;
  onStar: () => void;
  onArchive: (() => void) | undefined;
  onTrash: (() => void) | undefined;
  onMarkUnread: () => void;
}

export function MessageCard({
  thread,
  message,
  latest,
  folder,
  onStar,
  onArchive,
  onTrash,
  onMarkUnread,
}: MessageCardProps) {
  const card = useMessageCard(!message.isRead || latest);
  const now = useNow();
  const contextTarget = {
    threadId: thread.id,
    messageId: message.id,
    subject: message.subject === "" ? thread.subject : message.subject,
    snippet: message.snippet,
    from: message.from,
    isStarred: thread.isStarred,
    isUnread: false,
    folder: folder ?? undefined,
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
            className="flex w-full flex-col px-(--card-spacing) text-left active:opacity-70"
          >
            <CollapsedSummary message={message} now={now} />
          </button>
        </Card>
      </EmailContextMenu>
    );
  }

  return (
    <EmailContextMenu target={contextTarget}>
      <Card>
        <div className="flex flex-col gap-4 px-(--card-spacing)">
          <MessageHeader
            message={message}
            now={now}
            details={card.details}
            onToggleDetails={card.toggleDetails}
          />
          <MessageBody message={message} mailboxId={thread.mailboxId} />
          <AttachmentRows messageId={message.id} attachments={message.attachments} />
        </div>
      </Card>
    </EmailContextMenu>
  );
}
