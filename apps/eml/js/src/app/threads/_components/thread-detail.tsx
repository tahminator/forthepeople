import { useOnceWhen } from "@forthepeople/ui/lib/hooks/use-once-when";

import { MessageCard } from "@/app/threads/_components/message-card";
import { StarButton, ThreadActionBar } from "@/app/threads/_components/thread-toolbar";
import { useThreadActions } from "@/app/threads/_hooks/use-thread-actions";
import { useThreadShortcuts } from "@/app/threads/_hooks/use-thread-shortcuts";
import { trashLabel } from "@/lib/delete-forever";
import type { Thread } from "@/lib/types/api";

export function ThreadDetailToolbar({ thread }: { thread: Thread }) {
  const actions = useThreadActions(thread);
  const unread = thread.messages.some((message) => !message.isRead);

  useOnceWhen(unread, actions.markRead);

  return <StarButton starred={thread.isStarred} onStar={actions.toggleStar} />;
}

export function ThreadDetail({ thread }: { thread: Thread }) {
  const actions = useThreadActions(thread);
  const latest = thread.messages.at(-1);

  useThreadShortcuts({
    messageId: latest?.id,
    onArchive: actions.archive,
    onTrash: actions.trash,
    onStar: actions.toggleStar,
    onMarkUnread: actions.markUnread,
    onBack: actions.leave,
  });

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
          folder={actions.folder}
          onStar={actions.toggleStar}
          onArchive={actions.archive}
          onTrash={actions.trash}
          onMarkUnread={actions.markUnread}
        />
      ))}
      <div aria-hidden="true" className="h-16 shrink-0" />
      {latest === undefined ? null : (
        <ThreadActionBar
          messageId={latest.id}
          onArchive={actions.archive}
          onRestore={actions.restore}
          onTrash={actions.trash}
          trashLabel={trashLabel(actions.folder)}
          onMarkUnread={actions.markUnread}
        />
      )}
    </>
  );
}
