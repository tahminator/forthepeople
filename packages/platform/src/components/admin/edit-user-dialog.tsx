import { PencilIcon } from "lucide-react";

import { AllowedUserForm } from "@forthepeople/platform/components/admin/allowed-user-form";
import { useAppConfig } from "@forthepeople/platform/lib/app-config";
import { useUpdateAllowedUser } from "@forthepeople/platform/lib/queries/admin-users";
import type { AllowedUser } from "@forthepeople/platform/lib/types/api";
import { FormDialog } from "@forthepeople/ui/components/form-dialog";
import { Button } from "@forthepeople/ui/components/ui/button";

interface EditUserDialogProps {
  user: AllowedUser;
  isSelf: boolean;
}

export function EditUserDialog({ user, isSelf }: EditUserDialogProps) {
  const { admin } = useAppConfig();
  const update = useUpdateAllowedUser();

  return (
    <FormDialog
      trigger={
        <Button size="icon" variant="outline" aria-label={`Edit ${user.email}`}>
          <PencilIcon />
        </Button>
      }
      title="Edit user"
      description={user.name ?? user.email}
      onOpenChange={() => {
        update.reset();
      }}
    >
      {(close) => (
        <AllowedUserForm
          defaults={{
            email: user.email,
            isAdmin: user.isAdmin,
          }}
          emailLocked={user.signedIn}
          adminLocked={isSelf}
          pending={update.isPending}
          error={update.isError ? update.error : null}
          submitLabel="Save"
          onSubmit={(base, form) => {
            update.mutate(
              {
                params: { path: { userId: user.id } },
                body: { ...base, ...admin.editFields?.read(form) },
              },
              { onSuccess: close },
            );
          }}
        >
          {admin.editFields?.render(user)}
        </AllowedUserForm>
      )}
    </FormDialog>
  );
}
