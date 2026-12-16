import { useParams, useSearchParams } from "react-router";

import { MailboxConnection } from "@/app/settings/mailboxes/_components/mailbox-connection";
import { MailboxHeader } from "@/app/settings/mailboxes/_components/mailbox-header";
import { MailboxSettingsForm } from "@/app/settings/mailboxes/_components/mailbox-settings-form";
import {
  MailboxAddedAlert,
  MailboxNotFound,
} from "@/app/settings/mailboxes/_components/mailbox-states";
import { RemoveMailboxButton } from "@/app/settings/mailboxes/_components/remove-mailbox-button";
import { DetailPanel } from "@/components/detail-panel";
import { ErrorState } from "@/components/error-state";
import { DetailListSkeleton } from "@/components/skeletons";
import { useMailbox } from "@/lib/queries/mailboxes";

function MailboxDetails({ mailboxId }: { mailboxId: string }) {
  const [searchParams] = useSearchParams();
  const mailbox = useMailbox(mailboxId);

  if (mailbox.isPending) {
    return <DetailListSkeleton />;
  }

  if (mailbox.isError) {
    return (
      <ErrorState
        title="Couldn’t load this mailbox"
        error={mailbox.error}
        onRetry={mailbox.refetch}
      />
    );
  }

  if (mailbox.data === null) {
    return <MailboxNotFound />;
  }

  return (
    <>
      <MailboxHeader mailbox={mailbox.data} />
      {searchParams.get("added") === "1" ? <MailboxAddedAlert /> : null}
      <MailboxConnection mailbox={mailbox.data} />
      <MailboxSettingsForm key={mailbox.data.id} mailbox={mailbox.data} />
      <RemoveMailboxButton mailbox={mailbox.data} />
    </>
  );
}

export function MailboxPage() {
  const { mailboxId = "" } = useParams();

  return (
    <DetailPanel backLabel="Settings" backTo="/settings">
      <MailboxDetails mailboxId={mailboxId} />
    </DetailPanel>
  );
}
