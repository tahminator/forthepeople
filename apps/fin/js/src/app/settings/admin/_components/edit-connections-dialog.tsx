import { PencilIcon } from "lucide-react";

import { FormDialog } from "@forthepeople/ui/components/form-dialog";
import { FormError } from "@forthepeople/ui/components/form-error";
import { Button } from "@forthepeople/ui/components/ui/button";
import { DialogClose, DialogFooter } from "@forthepeople/ui/components/ui/dialog";
import { Spinner } from "@forthepeople/ui/components/ui/spinner";
import { formText } from "@forthepeople/ui/lib/form-data";

import { ConnectionsLinkedField } from "@/components/connections-linked-field";
import { useUpdateConnectionsLinked } from "@/lib/queries/users";
import type { AllowedUser } from "@/lib/types/api";

export function EditConnectionsDialog({ user }: { user: AllowedUser }) {
  const update = useUpdateConnectionsLinked();

  return (
    <FormDialog
      trigger={
        <Button size="icon" variant="outline" aria-label={`Edit ${user.email}`}>
          <PencilIcon />
        </Button>
      }
      title="Edit connections"
      description={user.name ?? user.email}
      onOpenChange={() => {
        update.reset();
      }}
    >
      {(close) => (
        <form
          className="flex flex-col gap-4"
          onSubmit={(event) => {
            event.preventDefault();

            const form = new FormData(event.currentTarget);

            update.mutate(
              {
                params: { path: { userId: user.id } },
                body: { connectionsLinked: Number(formText(form, "connectionsLinked")) },
              },
              { onSuccess: close },
            );
          }}
        >
          <ConnectionsLinkedField defaultValue={user.connectionsLinked} />
          {update.isError ? <FormError title="Couldn’t save" error={update.error} /> : null}
          <DialogFooter>
            <DialogClose asChild>
              <Button type="button" variant="outline">
                Cancel
              </Button>
            </DialogClose>
            <Button type="submit" disabled={update.isPending}>
              {update.isPending ? <Spinner /> : null}
              Save
            </Button>
          </DialogFooter>
        </form>
      )}
    </FormDialog>
  );
}
