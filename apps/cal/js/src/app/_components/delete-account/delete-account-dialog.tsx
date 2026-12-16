import { Trash2Icon } from "lucide-react";

import { DeleteAccountForm } from "@/app/_components/delete-account/delete-account-form";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog";

const erased = [
  "Every mailbox you added, signed out of cal",
  "Everything cal keeps about your mail, including drafts saved in cal",
  "Notification devices",
  "Your sign-in, so an admin must add you again to come back",
];

export function DeleteAccountDialog({ subtle = false }: { subtle?: boolean }) {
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
            This permanently erases everything cal stores about you. It can’t be undone, and there
            is no backup to restore from.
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
