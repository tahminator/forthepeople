import { useState } from "react";
import { toast } from "sonner";

import { useAppConfig } from "@forthepeople/platform/lib/app-config";
import { useDeleteAccount } from "@forthepeople/platform/lib/queries/me";
import { FormError } from "@forthepeople/ui/components/form-error";
import { TextField } from "@forthepeople/ui/components/text-field";
import { Button } from "@forthepeople/ui/components/ui/button";
import { DialogClose, DialogFooter } from "@forthepeople/ui/components/ui/dialog";
import { Spinner } from "@forthepeople/ui/components/ui/spinner";

const phrase = "I want to delete my account";

function defaultAnnouncement() {
  toast.success("Your account was deleted");
}

export function DeleteAccountForm() {
  const { announceDeletion = defaultAnnouncement } = useAppConfig().account;
  const [typed, setTyped] = useState("");
  const remove = useDeleteAccount();
  const confirmed = typed.trim() === phrase;

  return (
    <form
      className="flex flex-col gap-4"
      onSubmit={(event) => {
        event.preventDefault();

        if (!confirmed || remove.isPending) {
          return;
        }

        remove.mutate(
          { body: { confirmation: typed.trim() } },
          {
            onSuccess: (deleted) => {
              announceDeletion(deleted);
            },
          },
        );
      }}
    >
      <TextField
        label={`Type “${phrase}” to confirm`}
        value={typed}
        onChange={(event) => {
          setTyped(event.target.value);
        }}
        placeholder={phrase}
        autoComplete="off"
        autoCorrect="off"
        autoCapitalize="off"
        spellCheck={false}
        disabled={remove.isPending}
      />
      {remove.isError ? (
        <FormError title="Couldn’t delete your account" error={remove.error} />
      ) : null}
      <DialogFooter>
        <DialogClose asChild>
          <Button type="button" variant="outline" disabled={remove.isPending}>
            Cancel
          </Button>
        </DialogClose>
        <Button type="submit" variant="destructive" disabled={!confirmed || remove.isPending}>
          {remove.isPending ? <Spinner /> : null}
          Delete my account forever
        </Button>
      </DialogFooter>
    </form>
  );
}
