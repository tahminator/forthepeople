import { ThreadRow } from "@/app/_components/inbox/thread-row";
import { useThreadSwipeActions } from "@/app/_hooks/use-thread-swipe-actions";
import { ConfirmTrashDialog } from "@/components/confirm-trash-dialog";
import { ListRow, ListSection } from "@/components/list-section";
import { LoadMoreButton } from "@/components/load-more-button";
import type { MailboxScope } from "@/lib/hooks/use-mailbox-scope";
import { useNow } from "@/lib/hooks/use-now";
import { useOnVisible } from "@/lib/hooks/use-on-visible";
import { folderLabel, scopeName } from "@/lib/mail-folders";
import type { ThreadSummary } from "@/lib/types/api";

interface Paging {
  hasNext: boolean;
  loading: boolean;
  failed: boolean;
  fetchNext: () => Promise<unknown>;
}

interface ThreadRowsProps {
  scope: MailboxScope;
  threads: ThreadSummary[];
  paging: Paging;
}

export function ThreadRows({ scope, threads, paging }: ThreadRowsProps) {
  const now = useNow();
  const actions = useThreadSwipeActions(scope.folder);
  const sentinel = useOnVisible<HTMLLIElement>(
    () => {
      void paging.fetchNext();
    },
    paging.hasNext && !paging.loading && !paging.failed,
  );
  const byId = new Map(scope.mailboxes.map((mailbox) => [mailbox.id, mailbox]));

  return (
    <ListSection label={`${folderLabel(scope.folder)} conversations`}>
      {threads.map((thread) => (
        <ThreadRow
          key={thread.id}
          thread={thread}
          folder={scope.folder}
          mailbox={scope.mailbox === null ? (byId.get(thread.mailboxId) ?? null) : null}
          now={now}
          backLabel={scopeName(scope.mailbox)}
          onArchive={actions.archive}
          onTrash={actions.trash}
          onPasteSearch={scope.setQuery}
        />
      ))}
      {paging.hasNext ? (
        <ListRow ref={sentinel} className="p-0">
          <LoadMoreButton loading={paging.loading} onLoadMore={paging.fetchNext} />
        </ListRow>
      ) : null}
      <ConfirmTrashDialog {...actions.confirmTrash} />
    </ListSection>
  );
}
