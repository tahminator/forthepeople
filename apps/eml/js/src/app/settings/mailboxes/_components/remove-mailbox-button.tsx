import { Trash2Icon } from "lucide-react";
import { useNavigate } from "react-router";
import { toast } from "sonner";

import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
  AlertDialogTrigger,
} from "@/components/ui/alert-dialog";
import { Button } from "@/components/ui/button";
import { Spinner } from "@/components/ui/spinner";
import { errorMessage } from "@/lib/errors";
import { useRemoveMailbox } from "@/lib/queries/mailboxes";
import type { Mailbox } from "@/lib/types/api";

export function RemoveMailboxButton({ mailbox }: { mailbox: Mailbox }) {
  const remove = useRemoveMailbox();
  const navigate = useNavigate();

  return (
    <AlertDialog>
      <AlertDialogTrigger asChild>
        <Button variant="destructive" size="lg" className="w-full" disabled={remove.isPending}>
          {remove.isPending ? <Spinner /> : <Trash2Icon />}
          Remove mailbox
        </Button>
      </AlertDialogTrigger>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>Remove {mailbox.email}?</AlertDialogTitle>
          <AlertDialogDescription>
            eml forgets this mailbox and its settings. Your mail stays on the server.
          </AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel>Cancel</AlertDialogCancel>
          <AlertDialogAction
            variant="destructive"
            onClick={() => {
              remove.mutate(
                { params: { path: { mailboxId: mailbox.id } } },
                {
                  onSuccess: () => {
                    toast.success("Mailbox removed");
                    void navigate("/settings", { replace: true });
                  },
                  onError: (error) => {
                    toast.error(errorMessage(error));
                  },
                },
              );
            }}
          >
            Remove
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}
