import { MailboxDot } from "@/components/mailbox-dot";
import { mailboxKindLabel } from "@/lib/mailbox-links";
import type { Mailbox } from "@/lib/types/api";

export function MailboxHeader({ mailbox }: { mailbox: Mailbox }) {
  return (
    <header className="order-first flex flex-col gap-1 px-1">
      <div className="flex items-center gap-2.5">
        <MailboxDot color={mailbox.color} className="size-3.5" />
        <h1 className="min-w-0 type-title2 font-bold break-all">{mailbox.email}</h1>
      </div>
      <p className="type-subheadline text-muted-foreground">{mailboxKindLabel(mailbox)}</p>
    </header>
  );
}
