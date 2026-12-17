import { useHorizontalSwipe } from "@forthepeople/ui/lib/hooks/use-horizontal-swipe";

import { MailboxSwitcher } from "@/app/_components/inbox/mailbox-switcher";
import type { MailboxScope } from "@/lib/hooks/use-mailbox-scope";
import { folderLabel } from "@/lib/mail-folders";
import { useUnreadCounts } from "@/lib/queries/threads";

function unreadFor(scope: MailboxScope, total: number, byMailbox: Map<string, number>): number {
  return scope.mailbox === null ? total : (byMailbox.get(scope.mailbox.id) ?? 0);
}

export function InboxHeader({ scope, subtitle }: { scope: MailboxScope; subtitle?: string }) {
  const counts = useUnreadCounts();
  const swipe = useHorizontalSwipe(
    () => {
      scope.cycleMailbox(1);
    },
    () => {
      scope.cycleMailbox(-1);
    },
  );
  const byMailbox = new Map(
    counts.data?.mailboxes.map((entry) => [entry.mailboxId, entry.threads]),
  );
  const unread = unreadFor(scope, counts.data?.total ?? 0, byMailbox);
  const parts = [folderLabel(scope.folder)];

  if (scope.folder === "inbox" && unread > 0) {
    parts.push(`${unread} unread`);
  }

  return (
    <header {...swipe} className="order-first flex touch-pan-y items-end justify-between px-1">
      <MailboxSwitcher
        scope={scope}
        counts={counts.data}
        subtitle={subtitle ?? parts.join(" · ")}
      />
    </header>
  );
}
