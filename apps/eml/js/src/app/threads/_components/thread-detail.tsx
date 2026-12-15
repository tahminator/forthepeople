import { MessageCard } from "@/app/threads/_components/message-card";
import { ThreadToolbar } from "@/app/threads/_components/thread-toolbar";
import { useThreadActions } from "@/app/threads/_hooks/use-thread-actions";
import { DetailPanel } from "@/components/detail-panel";
import { useOnceWhen } from "@/lib/hooks/use-once-when";
import { useMailboxes } from "@/lib/queries/mailboxes";
import type { Thread } from "@/lib/types/api";

export function ThreadDetail({ thread, backLabel }: { thread: Thread; backLabel: string }) {
  const mailboxes = useMailboxes();
  const actions = useThreadActions(thread);
  const unread = thread.messages.some((message) => !message.isRead);
  const mine = new Set(mailboxes.data?.items.map((mailbox) => mailbox.email.toLowerCase()));

  useOnceWhen(unread, actions.markRead);

  return (
    <DetailPanel
      backLabel={backLabel}
      backTo="/"
      trailing={
        <ThreadToolbar
          starred={thread.isStarred}
          onStar={actions.toggleStar}
          onArchive={actions.archive}
          onTrash={actions.trash}
          onMarkUnread={actions.markUnread}
        />
      }
    >
      <h1 className="px-1 type-title1 font-bold break-words">
        {thread.subject === "" ? "(no subject)" : thread.subject}
      </h1>
      {thread.messages.map((message, index) => (
        <MessageCard
          key={message.id}
          message={message}
          latest={index === thread.messages.length - 1}
          mine={mine}
        />
      ))}
    </DetailPanel>
  );
}
