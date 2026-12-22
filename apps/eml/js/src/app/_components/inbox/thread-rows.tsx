import { PagedListSection } from "@forthepeople/ui/components/paged-list-section";
import { useNow } from "@forthepeople/ui/lib/hooks/use-now";

import { SelectionBar } from "@/app/_components/inbox/selection-bar";
import { ThreadRow } from "@/app/_components/inbox/thread-row";
import { useThreadRows } from "@/app/_hooks/use-thread-rows";
import { trashLabel } from "@/lib/delete-forever";
import type { MailboxScope } from "@/lib/hooks/use-mailbox-scope";
import { folderLabel, scopeName } from "@/lib/mail-folders";
import { ThreadQueueContext } from "@/lib/thread-queue";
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
  const { actions, selection, bulk } = useThreadRows(scope, threads);
  const byId = new Map(scope.mailboxes.map((mailbox) => [mailbox.id, mailbox]));

  const queue = threads.map((thread) => thread.id);

  return (
    <ThreadQueueContext value={queue}>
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
            selecting={selection.selecting}
            selected={selection.isSelected(thread.id)}
            onToggleSelect={selection.toggle}
            onArchive={actions.archive}
            onRestore={actions.restore}
            onTrash={actions.trash}
            onToggleRead={actions.toggleRead}
            onPasteSearch={scope.setQuery}
          />
        ))}
      </PagedListSection>
      {selection.selecting ? (
        <SelectionBar
          selection={selection}
          onArchive={bulk.archive}
          onRestore={bulk.restore}
          onTrash={bulk.trash}
          trashLabel={trashLabel(scope.folder)}
          onToggleRead={bulk.toggleRead}
        />
      ) : null}
    </ThreadQueueContext>
  );
}
