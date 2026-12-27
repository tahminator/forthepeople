import { Trash2Icon } from "lucide-react";
import { toast } from "sonner";

import { ConfirmActionButton } from "@forthepeople/ui/components/confirm-action-button";
import { errorMessage } from "@forthepeople/ui/lib/errors";

import { useDeleteCredentials } from "@/lib/queries/credentials";

export function DeleteCredentialsButton() {
  const remove = useDeleteCredentials();

  return (
    <ConfirmActionButton
      label="Delete"
      icon={<Trash2Icon />}
      className="flex-1"
      pending={remove.isPending}
      title="Delete your school login?"
      description="Your email, password and authenticator key are removed, and connected assistants stop getting them."
      confirmLabel="Delete"
      onConfirm={() => {
        remove.mutate(
          {},
          {
            onSuccess: () => {
              toast.success("School login deleted");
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
