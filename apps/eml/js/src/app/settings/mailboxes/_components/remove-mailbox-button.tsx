import { Trash2Icon } from "lucide-react";
import { useNavigate } from "react-router";

import { ConfirmActionButton } from "@forthepeople/ui/components/confirm-action-button";

import { useRemoveMailbox } from "@/lib/queries/mailboxes";
import type { Mailbox } from "@/lib/types/api";

export function RemoveMailboxButton({ mailbox }: { mailbox: Mailbox }) {
  const remove = useRemoveMailbox();
  const navigate = useNavigate();

  return (
    <ConfirmActionButton
      label="Remove mailbox"
      icon={<Trash2Icon />}
      size="lg"
      className="w-full"
      pending={remove.isPending}
      title={`Remove ${mailbox.email}?`}
      description="eml forgets this mailbox and its settings. Your mail stays on the server."
      confirmLabel="Remove"
      onConfirm={() => {
        remove.mutate({ params: { path: { mailboxId: mailbox.id } } });
        void navigate("/settings", { replace: true });
      }}
    />
  );
}
