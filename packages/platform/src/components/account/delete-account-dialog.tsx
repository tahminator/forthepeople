import { Trash2Icon } from "lucide-react";

import { DeleteAccountForm } from "@forthepeople/platform/components/account/delete-account-form";
import { useAppConfig } from "@forthepeople/platform/lib/app-config";
import { Button } from "@forthepeople/ui/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@forthepeople/ui/components/ui/dialog";

export function DeleteAccountDialog({ subtle = false }: { subtle?: boolean }) {
  const { name, account } = useAppConfig();
  const erased = [
    ...account.erasedOnDelete,
    "Your sign-in, so an admin must add you again to come back",
  ];

  return (
    <Dialog>
      <DialogTrigger asChild>
        <Button variant={subtle ? "ghost" : "destructive"} className="w-full text-destructive">
          <Trash2Icon />
          Delete account
        </Button>
      </DialogTrigger>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>Delete your account?</DialogTitle>
          <DialogDescription>
            This permanently erases everything {name} stores about you. It can’t be undone, and
            there is no backup to restore from.
          </DialogDescription>
        </DialogHeader>
        <ul className="flex list-disc flex-col gap-1 pl-5 type-subheadline text-muted-foreground">
          {erased.map((item) => (
            <li key={item}>{item}</li>
          ))}
        </ul>
        <DeleteAccountForm />
      </DialogContent>
    </Dialog>
  );
}
