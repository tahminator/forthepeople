import { ReconnectBanner } from "@forthepeople/ui/components/reconnect-banner";

import { mailboxPath, mailboxTitle } from "@/lib/mailbox-links";
import type { Mailbox } from "@/lib/types/api";

export function ReauthBanner({ mailboxes }: { mailboxes: Mailbox[] }) {
  return (
    <ReconnectBanner
      backLabel="Inbox"
      items={mailboxes
        .filter((mailbox) => mailbox.status === "needs_reauth")
        .map((mailbox) => ({
          key: mailbox.id,
          title: `Reconnect ${mailboxTitle(mailbox)}`,
          description: "Sign in again to keep getting mail.",
          to: mailboxPath(mailbox.id),
        }))}
    />
  );
}
