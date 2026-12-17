import { Trash2Icon } from "lucide-react";
import { toast } from "sonner";

import { ConfirmActionButton } from "@forthepeople/ui/components/confirm-action-button";
import { errorMessage } from "@forthepeople/ui/lib/errors";

import { useRemoveConnection } from "@/lib/queries/connections";

interface RemoveConnectionButtonProps {
  connectionId: string;
  name: string;
}

export function RemoveConnectionButton({ connectionId, name }: RemoveConnectionButtonProps) {
  const remove = useRemoveConnection();

  return (
    <ConfirmActionButton
      label={`Remove ${name}`}
      icon={<Trash2Icon />}
      size="icon"
      className="ml-auto"
      pending={remove.isPending}
      title={`Remove ${name}?`}
      description="This disconnects the bank and deletes its accounts and transactions from fin."
      confirmLabel="Remove"
      onConfirm={() => {
        remove.mutate(
          { params: { path: { connectionId } } },
          {
            onError: (error) => {
              toast.error(errorMessage(error));
            },
          },
        );
      }}
    />
  );
}
