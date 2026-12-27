import { PencilIcon } from "lucide-react";

import { FormDialog } from "@forthepeople/ui/components/form-dialog";
import { Button } from "@forthepeople/ui/components/ui/button";

import { MemberForm } from "@/app/admin/_components/member-form";
import { useUpdateMember } from "@/lib/queries/members";
import type { Me, Member } from "@/lib/types/api";

export function EditMemberDialog({ me, member }: { me: Me; member: Member }) {
  const update = useUpdateMember();

  return (
    <FormDialog
      trigger={
        <Button size="icon" variant="outline" aria-label={`Edit ${member.email}`}>
          <PencilIcon />
        </Button>
      }
      title="Edit access"
      description={member.name ?? member.email}
      onOpenChange={() => {
        update.reset();
      }}
    >
      {(close) => (
        <MemberForm
          me={me}
          member={member}
          pending={update.isPending}
          error={update.isError ? update.error : null}
          submitLabel="Save"
          onSubmit={(body) => {
            update.mutate({ params: { path: { userId: member.id } }, body }, { onSuccess: close });
          }}
        />
      )}
    </FormDialog>
  );
}
