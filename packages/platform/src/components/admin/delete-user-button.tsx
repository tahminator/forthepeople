import { Trash2Icon } from "lucide-react";
import { toast } from "sonner";

import { useAppConfig } from "@forthepeople/platform/lib/app-config";
import { useDeleteAllowedUser } from "@forthepeople/platform/lib/queries/admin-users";
import type { AllowedUser } from "@forthepeople/platform/lib/types/api";
import { ConfirmActionButton } from "@forthepeople/ui/components/confirm-action-button";
import { errorMessage } from "@forthepeople/ui/lib/errors";

export function DeleteUserButton({ user }: { user: AllowedUser }) {
  const { admin } = useAppConfig();
  const remove = useDeleteAllowedUser();

  return (
    <ConfirmActionButton
      label={`Remove ${user.email}`}
      icon={<Trash2Icon />}
      size="icon"
      pending={remove.isPending}
      title={`Remove ${user.email}?`}
      description={admin.deleteUserWarning}
      confirmLabel="Remove"
      onConfirm={() => {
        remove.mutate(
          { params: { path: { userId: user.id } } },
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
