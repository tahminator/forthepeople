import { Trash2Icon } from "lucide-react";
import { useNavigate } from "react-router";

import { ConfirmActionButton } from "@forthepeople/ui/components/confirm-action-button";

import { useRemoveAccount } from "@/lib/queries/accounts";
import type { Account } from "@/lib/types/api";

export function AccountRemoveButton({ account }: { account: Account }) {
  const navigate = useNavigate();
  const remove = useRemoveAccount();

  return (
    <ConfirmActionButton
      label="Remove account from cal"
      icon={<Trash2Icon />}
      size="lg"
      className="w-full"
      pending={remove.isPending}
      title={`Remove ${account.email}?`}
      description="Events stay in Google Calendar, and cal stops syncing this account."
      confirmLabel="Remove"
      onConfirm={() => {
        remove.mutate({ params: { path: { accountId: account.id } } });
        void navigate("/settings", { replace: true });
      }}
    />
  );
}
