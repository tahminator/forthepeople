import { useState } from "react";

import { MessageCard } from "@/app/threads/_components/message-card";
import { ThreadToolbar } from "@/app/threads/_components/thread-toolbar";
import { useThreadActions } from "@/app/threads/_hooks/use-thread-actions";
import { ConfirmTrashDialog } from "@/components/confirm-trash-dialog";
import { useOnceWhen } from "@/lib/hooks/use-once-when";
import { useMailboxes } from "@/lib/queries/mailboxes";
import type { Thread } from "@/lib/types/api";

export function ThreadDetailToolbar({ thread }: { thread: Thread }) {
  const actions = useThreadActions(thread);
  const unread = thread.messages.some((message) => !message.isRead);

  useOnceWhen(unread, actions.markRead);

  return (
    <ThreadToolbar
      starred={thread.isStarred}
      onStar={actions.toggleStar}
      onArchive={actions.archive}
      onTrash={actions.trash}
      onMarkUnread={actions.markUnread}
    />
  );
}

export function ThreadDetail({ thread }: { thread: Thread }) {
  const mailboxes = useMailboxes();
  const actions = useThreadActions(thread);
  const [confirmingTrash, setConfirmingTrash] = useState(false);
  const mine = new Set(mailboxes.data?.items.map((mailbox) => mailbox.email.toLowerCase()));

  return (
    <>
      <h1 className="px-1 type-title1 font-bold break-words">
        {thread.subject === "" ? "(no subject)" : thread.subject}
      </h1>
      {thread.messages.map((message, index) => (
        <MessageCard
          key={message.id}
          thread={thread}
          message={message}
          latest={index === thread.messages.length - 1}
          mine={mine}
          onStar={actions.toggleStar}
          onArchive={actions.archive}
          onTrash={() => {
            setConfirmingTrash(true);
          }}
          onMarkUnread={actions.markUnread}
        />
      ))}
      <ConfirmTrashDialog
        open={confirmingTrash}
        onCancel={() => {
          setConfirmingTrash(false);
        }}
        onConfirm={actions.trash}
      />
    </>
  );
}
