import { PlusIcon } from "lucide-react";

import { AllowedUserForm } from "@forthepeople/platform/components/admin/allowed-user-form";
import { useAppConfig } from "@forthepeople/platform/lib/app-config";
import { useCreateAllowedUser } from "@forthepeople/platform/lib/queries/admin-users";
import { FormDialog } from "@forthepeople/ui/components/form-dialog";
import { Button } from "@forthepeople/ui/components/ui/button";

export function AddUserDialog({ size = "icon" }: { size?: "icon" | "default" }) {
  const { admin } = useAppConfig();
  const create = useCreateAllowedUser();

  return (
    <FormDialog
      trigger={
        <Button size={size} aria-label="Add user">
          <PlusIcon />
          {size === "default" && "Add user"}
        </Button>
      }
      title="Add user"
      description={admin.addUserHint}
      onOpenChange={() => {
        create.reset();
      }}
    >
      {(close) => (
        <AllowedUserForm
          defaults={{ email: "", isAdmin: false }}
          emailLocked={false}
          adminLocked={false}
          pending={create.isPending}
          error={create.isError ? create.error : null}
          submitLabel="Add user"
          onSubmit={(body) => {
            create.mutate({ body }, { onSuccess: close });
          }}
        />
      )}
    </FormDialog>
  );
}
