import { useNavigate, useSearchParams } from "react-router";

import { DetailPanel } from "@forthepeople/ui/components/detail-panel";

import { AddMailboxError } from "@/app/settings/mailboxes/_components/add-mailbox-error";
import { EmailStep } from "@/app/settings/mailboxes/_components/email-step";
import { GoogleStep } from "@/app/settings/mailboxes/_components/google-step";
import { ImapStep } from "@/app/settings/mailboxes/_components/imap-step";
import { mailboxPath } from "@/lib/mailbox-links";
import { useDiscoverMailbox } from "@/lib/queries/mailboxes";

function AddMailboxSteps() {
  const [searchParams] = useSearchParams();
  const discover = useDiscoverMailbox();
  const navigate = useNavigate();
  const reason = searchParams.get("error");

  if (discover.isSuccess) {
    const { email } = discover.variables.body;

    return discover.data.provider === "google" ? (
      <GoogleStep
        email={email}
        providerName={discover.data.providerName}
        onReset={discover.reset}
      />
    ) : (
      <ImapStep
        email={email}
        discovery={discover.data}
        onReset={discover.reset}
        onAdded={(mailbox) => {
          void navigate(`${mailboxPath(mailbox.id)}?added=1`, { replace: true });
        }}
      />
    );
  }

  return (
    <>
      {reason === null || !discover.isIdle ? null : <AddMailboxError reason={reason} />}
      <EmailStep
        pending={discover.isPending}
        error={discover.isError ? discover.error : null}
        onSubmit={(email) => {
          discover.mutate({ body: { email } });
        }}
      />
    </>
  );
}

export function AddMailboxPage() {
  return (
    <DetailPanel title="Add mailbox" backLabel="Settings" backTo="/settings">
      <AddMailboxSteps />
    </DetailPanel>
  );
}
