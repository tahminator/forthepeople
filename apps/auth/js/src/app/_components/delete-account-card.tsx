import { Trash2Icon } from "lucide-react";

import { Button } from "@forthepeople/ui/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@forthepeople/ui/components/ui/card";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@forthepeople/ui/components/ui/dialog";

import { DeleteAccountForm } from "@/app/_components/delete-account-form";

export function DeleteAccountCard() {
  return (
    <Card>
      <CardHeader>
        <CardTitle className="text-destructive">Delete account</CardTitle>
        <CardDescription>
          Removes your access to every app, and every app erases what it keeps about you.
        </CardDescription>
      </CardHeader>
      <CardContent>
        <Dialog>
          <DialogTrigger asChild>
            <Button variant="destructive" className="w-full text-destructive">
              <Trash2Icon />
              Delete account
            </Button>
          </DialogTrigger>
          <DialogContent>
            <DialogHeader>
              <DialogTitle>Delete your account everywhere?</DialogTitle>
              <DialogDescription>
                You lose access to every app, and each app permanently erases everything it keeps
                about you. It can’t be undone, and an admin must add you again to come back.
              </DialogDescription>
            </DialogHeader>
            <DeleteAccountForm />
          </DialogContent>
        </Dialog>
      </CardContent>
    </Card>
  );
}
