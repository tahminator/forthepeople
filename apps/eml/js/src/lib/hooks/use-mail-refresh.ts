import { useMailboxScope } from "@/lib/hooks/use-mailbox-scope";
import { useSync } from "@/lib/queries/sync";

export function useMailRefresh(): (() => Promise<unknown>) | undefined {
  const scope = useMailboxScope();
  const sync = useSync();

  if (scope.mailboxes.length === 0) {
    return undefined;
  }

  return () => sync.mutateAsync({ mailboxId: scope.mailboxId }).catch(() => null);
}
