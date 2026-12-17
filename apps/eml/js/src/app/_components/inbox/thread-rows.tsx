import { PagedListSection } from "@forthepeople/ui/components/paged-list-section";
import { useNow } from "@forthepeople/ui/lib/hooks/use-now";

import { ThreadRow } from "@/app/_components/inbox/thread-row";
import { useThreadSwipeActions } from "@/app/_hooks/use-thread-swipe-actions";
import { ConfirmTrashDialog } from "@/components/confirm-trash-dialog";
import type { MailboxScope } from "@/lib/hooks/use-mailbox-scope";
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
  const byId = new Map(scope.mailboxes.map((mailbox) => [mailbox.id, mailbox]));

  return (
    <PagedListSection
      label={`${folderLabel(scope.folder)} conversations`}
      hasMore={paging.hasNext}
      loadingMore={paging.loading}
      onLoadMore={paging.fetchNext}
      autoLoad={!paging.failed}
    >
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
      <ConfirmTrashDialog {...actions.confirmTrash} />
    </PagedListSection>
  );
}
