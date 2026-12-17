import { PenLineIcon } from "lucide-react";

import { EmptyState } from "@forthepeople/ui/components/empty-state";
import { PanelPage } from "@forthepeople/ui/components/page";
import { DetailListSkeleton } from "@forthepeople/ui/components/skeletons";

import { MailboxSignatureCard } from "@/app/settings/signatures/_components/mailbox-signature-card";
import { greetingFooter } from "@/lib/greetings";
import { useComposeTexts } from "@/lib/hooks/use-compose-texts";
import { useMailboxes } from "@/lib/queries/mailboxes";

export function SignaturesPage() {
  const mailboxes = useMailboxes();
  const { getSignature, setSignature, getGreeting, setGreeting } = useComposeTexts();

  return (
    <PanelPage
      title="Greetings & Signatures"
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
          description="Add a mailbox in Settings to set up a greeting or signature."
        />
      }
    >
      {(data) => (
        <div className="flex flex-col gap-6">
          <p className="px-4 type-footnote text-muted-foreground">{greetingFooter}</p>
          {data.items.map((mailbox) => {
            const saved = {
              greeting: getGreeting(mailbox.id),
              signature: getSignature(mailbox.id),
            };

            return (
              <MailboxSignatureCard
                key={`${mailbox.id}:${saved.greeting}:${saved.signature}`}
                mailbox={mailbox}
                saved={saved}
                onSave={(next) => {
                  setGreeting(mailbox.id, next.greeting);
                  setSignature(mailbox.id, next.signature);
                }}
              />
            );
          })}
        </div>
      )}
    </PanelPage>
  );
}
