import { Trash2Icon } from "lucide-react";
import { useNavigate } from "react-router";
import { toast } from "sonner";

import { ConfirmActionButton } from "@forthepeople/ui/components/confirm-action-button";
import { errorMessage } from "@forthepeople/ui/lib/errors";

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
        remove.mutate(
          { params: { path: { accountId: account.id } } },
          {
            onSuccess: () => {
              void navigate("/settings", { replace: true });
            },
            onError: (error) => {
              toast.error("Couldn’t remove account", { description: errorMessage(error) });
            },
          },
        );
      }}
    />
  );
}
