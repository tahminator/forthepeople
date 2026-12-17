import { PenLineIcon } from "lucide-react";

import { EmptyState } from "@forthepeople/ui/components/empty-state";
import { PanelPage } from "@forthepeople/ui/components/page";
import { DetailListSkeleton } from "@forthepeople/ui/components/skeletons";

import { MailboxSignatureCard } from "@/app/settings/signatures/_components/mailbox-signature-card";
import { useSignatures } from "@/lib/hooks/use-signatures";
import { useMailboxes } from "@/lib/queries/mailboxes";

export function SignaturesPage() {
  const mailboxes = useMailboxes();
  const { getSignature, setSignature } = useSignatures();

  return (
    <PanelPage
      title="Signatures"
      backLabel="Settings"
      backTo="/settings"
      query={mailboxes}
      skeleton={<DetailListSkeleton />}
      errorTitle="Couldn’t load your mailboxes"
      isEmpty={(data) => data.items.length === 0}
      empty={
        <EmptyState
          icon={<PenLineIcon />}
          title="No mailboxes connected"
          description="Add a mailbox in Settings to set up an email signature."
        />
      }
    >
      {(data) => (
        <div className="flex flex-col gap-6">
          {data.items.map((mailbox) => {
            const saved = getSignature(mailbox.id);

            return (
              <MailboxSignatureCard
                key={`${mailbox.id}:${saved}`}
                mailbox={mailbox}
                saved={saved}
                onSave={(signature) => {
                  setSignature(mailbox.id, signature);
                }}
              />
            );
          })}
        </div>
      )}
    </PanelPage>
  );
}
