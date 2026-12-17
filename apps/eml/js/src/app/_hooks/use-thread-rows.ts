import { useBulkActions } from "@/app/_hooks/use-bulk-actions";
import { useInboxShortcuts } from "@/app/_hooks/use-inbox-shortcuts";
import { useThreadSelection } from "@/app/_hooks/use-thread-selection";
import { useThreadSwipeActions } from "@/app/_hooks/use-thread-swipe-actions";
import type { MailboxScope } from "@/lib/hooks/use-mailbox-scope";
import type { ThreadSummary } from "@/lib/types/api";

export function useThreadRows(scope: MailboxScope, threads: readonly ThreadSummary[]) {
  const actions = useThreadSwipeActions(scope.folder);
  const selection = useThreadSelection(threads);
  const bulk = useBulkActions(scope.folder, selection);

  useInboxShortcuts({
    threads,
    mailboxId: scope.mailboxId,
    selection,
    onArchive: actions.archive,
    onTrash: actions.trash,
    bulk,
  });

  return { actions, selection, bulk };
}
