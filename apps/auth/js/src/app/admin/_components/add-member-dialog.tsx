import { PlusIcon } from "lucide-react";

import { FormDialog } from "@forthepeople/ui/components/form-dialog";
import { Button } from "@forthepeople/ui/components/ui/button";

import { MemberForm } from "@/app/admin/_components/member-form";
import { useCreateMember } from "@/lib/queries/members";
import type { Me } from "@/lib/types/api";

export function AddMemberDialog({ me, size = "icon" }: { me: Me; size?: "icon" | "default" }) {
  const create = useCreateMember();

  return (
    <FormDialog
      trigger={
        <Button size={size} aria-label="Add someone">
          <PlusIcon />
          {size === "default" && "Add someone"}
        </Button>
      }
      title="Add someone"
      description="They sign in with this Google account to the apps you choose."
      onOpenChange={() => {
        create.reset();
      }}
    >
      {(close) => (
        <MemberForm
          me={me}
          member={null}
          pending={create.isPending}
          error={create.isError ? create.error : null}
          submitLabel="Add"
          onSubmit={(body) => {
            create.mutate({ body }, { onSuccess: close });
          }}
        />
      )}
    </FormDialog>
  );
}
