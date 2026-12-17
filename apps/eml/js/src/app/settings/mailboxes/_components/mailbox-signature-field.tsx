import { ListRow, ListSection } from "@forthepeople/ui/components/list-section";

import { useMailboxSignature } from "@/lib/hooks/use-signatures";

export function MailboxSignatureField({ mailboxId }: { mailboxId: string }) {
  const signature = useMailboxSignature(mailboxId);

  return (
    <ListSection
      header="Signature"
      footer="Added to new messages and replies from this mailbox on this device."
    >
      <ListRow>
        <textarea
          key={`${mailboxId}:${signature}`}
          name="signature"
          rows={3}
          defaultValue={signature}
          placeholder="Optional email signature"
          aria-label="Signature"
          className="min-h-20 w-full resize-y bg-transparent py-1 type-body outline-none placeholder:text-muted-foreground"
        />
      </ListRow>
    </ListSection>
  );
}
