import { Trash2Icon } from "lucide-react";
import { toast } from "sonner";

import { ConfirmActionButton } from "@forthepeople/ui/components/confirm-action-button";
import { errorMessage } from "@forthepeople/ui/lib/errors";

import { useClearAccountImport } from "@/lib/queries/accounts";

export function ClearImportButton({ accountId }: { accountId: string }) {
  const clear = useClearAccountImport();

  return (
    <ConfirmActionButton
      label="Remove imported transactions"
      icon={<Trash2Icon />}
      size="icon"
      pending={clear.isPending}
      title="Remove imported transactions?"
      description="This deletes every transaction you imported into this account. Transactions from the bank sync stay."
      confirmLabel="Remove"
      onConfirm={() => {
        clear.mutate(
          { params: { path: { accountId } } },
          {
            onSuccess: (result) => {
              toast.success(`Removed ${result.deleted.toLocaleString()} imported transactions.`);
            },
            onError: (error) => {
              toast.error(errorMessage(error));
            },
          },
        );
      }}
    />
  );
}
