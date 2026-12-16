import { PenLineIcon } from "lucide-react";

import { MailboxSignatureCard } from "@/app/settings/signatures/_components/mailbox-signature-card";
import { DetailPanel } from "@/components/detail-panel";
import { EmptyState } from "@/components/empty-state";
import { ErrorState } from "@/components/error-state";
import { DetailListSkeleton } from "@/components/skeletons";
import { useSignatures } from "@/lib/hooks/use-signatures";
import { useMailboxes } from "@/lib/queries/mailboxes";

function SignaturesContent() {
  const mailboxes = useMailboxes();
  const { getSignature, setSignature } = useSignatures();

  if (mailboxes.isPending) {
    return <DetailListSkeleton />;
  }

  if (mailboxes.isError) {
    return (
      <ErrorState
        title="Couldn’t load your mailboxes"
        error={mailboxes.error}
        onRetry={mailboxes.refetch}
      />
    );
  }

  if (mailboxes.data.items.length === 0) {
    return (
      <EmptyState
        icon={<PenLineIcon />}
        title="No mailboxes connected"
        description="Add a mailbox in Settings to set up an email signature."
      />
    );
  }

  return (
    <div className="flex flex-col gap-6">
      {mailboxes.data.items.map((mailbox) => {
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
  );
}

export function SignaturesPage() {
  return (
    <DetailPanel title="Signatures" backLabel="Settings" backTo="/settings">
      <SignaturesContent />
    </DetailPanel>
  );
}
