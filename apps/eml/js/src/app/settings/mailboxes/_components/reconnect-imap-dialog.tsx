import { useState } from "react";
import { toast } from "sonner";

import { FormError } from "@/components/form-error";
import { TextField } from "@/components/text-field";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogClose,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog";
import { Spinner } from "@/components/ui/spinner";
import { formSecret } from "@/lib/form-data";
import { useUpdateMailboxPassword } from "@/lib/queries/mailboxes";
import type { Mailbox } from "@/lib/types/api";

export function ReconnectImapDialog({ mailbox }: { mailbox: Mailbox }) {
  const [open, setOpen] = useState(false);
  const update = useUpdateMailboxPassword();

  return (
    <Dialog
      open={open}
      onOpenChange={(next) => {
        setOpen(next);
        update.reset();
      }}
    >
      <DialogTrigger asChild>
        <Button size="sm" variant="secondary">
          Reconnect
        </Button>
      </DialogTrigger>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>Reconnect mailbox</DialogTitle>
          <DialogDescription>Enter the current password for {mailbox.email}.</DialogDescription>
        </DialogHeader>
        <form
          className="flex flex-col gap-4"
          onSubmit={(event) => {
            event.preventDefault();

            const password = formSecret(new FormData(event.currentTarget), "password");

            update.mutate(
              { params: { path: { mailboxId: mailbox.id } }, body: { password } },
              {
                onSuccess: () => {
                  setOpen(false);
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
      </DialogContent>
    </Dialog>
  );
}
