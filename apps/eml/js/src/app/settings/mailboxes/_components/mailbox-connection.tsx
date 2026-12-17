import { ListRow, ListRowLabel, ListSection } from "@forthepeople/ui/components/list-section";
import { Button } from "@forthepeople/ui/components/ui/button";

import { ReconnectImapDialog } from "@/app/settings/mailboxes/_components/reconnect-imap-dialog";
import { googleReconnectHref } from "@/lib/mailbox-links";
import type { Mailbox } from "@/lib/types/api";

function ReconnectButton({ mailbox }: { mailbox: Mailbox }) {
  if (mailbox.kind === "imap") {
    return <ReconnectImapDialog mailbox={mailbox} />;
  }

  return (
    <Button asChild size="sm" variant="secondary">
      <a href={googleReconnectHref(mailbox.id)}>Reconnect</a>
    </Button>
  );
}

function connectionLabel(mailbox: Mailbox) {
  if (mailbox.status === "needs_reauth") {
    return {
      title: "Sign-in needed",
      subtitle: "eml can’t reach this mailbox until you reconnect.",
    };
  }

  if (mailbox.status === "error") {
    return {
      title: "Connection problem",
      subtitle: mailbox.lastError ?? "eml couldn’t reach this mailbox.",
    };
  }

  return {
    title: "Connected",
    subtitle:
      mailbox.kind === "imap"
        ? "Reconnect after you change your password."
        : "Reconnect to sign in to Google again.",
  };
}

export function MailboxConnection({ mailbox }: { mailbox: Mailbox }) {
  const { title, subtitle } = connectionLabel(mailbox);

  return (
    <ListSection header="Connection">
      <ListRow>
        <ListRowLabel
          title={
            mailbox.status === "active" ? title : <span className="text-destructive">{title}</span>
          }
          subtitle={<span className="whitespace-normal">{subtitle}</span>}
        />
        <ReconnectButton mailbox={mailbox} />
      </ListRow>
    </ListSection>
  );
}
