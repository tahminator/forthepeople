import { Trash2Icon } from "lucide-react";
import { toast } from "sonner";

import { ConfirmActionButton } from "@forthepeople/ui/components/confirm-action-button";
import { errorMessage } from "@forthepeople/ui/lib/errors";

import { useDeleteMember } from "@/lib/queries/members";
import type { Member } from "@/lib/types/api";

export function DeleteMemberButton({ member }: { member: Member }) {
  const remove = useDeleteMember();

  return (
    <ConfirmActionButton
      label={`Remove ${member.email}`}
      icon={<Trash2Icon />}
      size="icon"
      pending={remove.isPending}
      title={`Remove ${member.email}?`}
      description="They lose access to every app, and every app deletes everything it keeps about them. This can’t be undone."
      confirmLabel="Remove"
      onConfirm={() => {
        remove.mutate(
          { params: { path: { userId: member.id } } },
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
