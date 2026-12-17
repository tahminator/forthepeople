import { useParams, useSearchParams } from "react-router";

import { PanelPage } from "@forthepeople/ui/components/page";
import { DetailListSkeleton } from "@forthepeople/ui/components/skeletons";

import { MailboxConnection } from "@/app/settings/mailboxes/_components/mailbox-connection";
import { MailboxHeader } from "@/app/settings/mailboxes/_components/mailbox-header";
import { MailboxSettingsForm } from "@/app/settings/mailboxes/_components/mailbox-settings-form";
import {
  MailboxAddedAlert,
  MailboxNotFound,
} from "@/app/settings/mailboxes/_components/mailbox-states";
import { RemoveMailboxButton } from "@/app/settings/mailboxes/_components/remove-mailbox-button";
import { useMailbox } from "@/lib/queries/mailboxes";

export function MailboxPage() {
  const { mailboxId = "" } = useParams();
  const [searchParams] = useSearchParams();
  const mailbox = useMailbox(mailboxId);

  return (
    <PanelPage
      backLabel="Settings"
      backTo="/settings"
      query={mailbox}
      skeleton={<DetailListSkeleton />}
      errorTitle="Couldn’t load this mailbox"
      isEmpty={(data) => data === null}
      empty={<MailboxNotFound />}
    >
      {(data) =>
        data === null ? null : (
          <>
            <MailboxHeader mailbox={data} />
            {searchParams.get("added") === "1" ? <MailboxAddedAlert /> : null}
            <MailboxConnection mailbox={data} />
            <MailboxSettingsForm key={data.id} mailbox={data} />
            <RemoveMailboxButton mailbox={data} />
          </>
        )
      }
    </PanelPage>
  );
}
