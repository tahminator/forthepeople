import { toast } from "sonner";

import { FormDialog } from "@forthepeople/ui/components/form-dialog";
import { FormError } from "@forthepeople/ui/components/form-error";
import { TextField } from "@forthepeople/ui/components/text-field";
import { Button } from "@forthepeople/ui/components/ui/button";
import { DialogClose, DialogFooter } from "@forthepeople/ui/components/ui/dialog";
import { Spinner } from "@forthepeople/ui/components/ui/spinner";
import { formSecret } from "@forthepeople/ui/lib/form-data";

import { useUpdateMailboxPassword } from "@/lib/queries/mailboxes";
import type { Mailbox } from "@/lib/types/api";

export function ReconnectImapDialog({ mailbox }: { mailbox: Mailbox }) {
  const update = useUpdateMailboxPassword();

  return (
    <FormDialog
      trigger={
        <Button size="sm" variant="secondary">
          Reconnect
        </Button>
      }
      title="Reconnect mailbox"
      description={`Enter the current password for ${mailbox.email}.`}
      onOpenChange={() => {
        update.reset();
      }}
    >
      {(close) => (
        <form
          className="flex flex-col gap-4"
          onSubmit={(event) => {
            event.preventDefault();

            const password = formSecret(new FormData(event.currentTarget), "password");

            update.mutate(
              { params: { path: { mailboxId: mailbox.id } }, body: { password } },
              {
                onSuccess: () => {
                  close();
                  toast.success("Mailbox reconnected");
                },
              },
            );
          }}
        >
          <TextField
            label="Password"
            name="password"
            type="password"
            autoComplete="current-password"
            required
            hint="Use an app password if your provider offers one."
          />
          {update.isError ? <FormError title="Couldn’t reconnect" error={update.error} /> : null}
          <DialogFooter>
            <DialogClose asChild>
              <Button type="button" variant="outline">
                Cancel
              </Button>
            </DialogClose>
            <Button type="submit" disabled={update.isPending}>
              {update.isPending ? <Spinner /> : null}
              Reconnect
            </Button>
          </DialogFooter>
        </form>
      )}
    </FormDialog>
  );
}
