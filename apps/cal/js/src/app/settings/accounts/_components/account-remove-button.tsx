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
import { errorMessage } from "@/lib/errors";
import { useRemoveAccount } from "@/lib/queries/accounts";
import type { Account } from "@/lib/types/api";

export function AccountRemoveButton({ account }: { account: Account }) {
  const navigate = useNavigate();
  const remove = useRemoveAccount();

  return (
    <AlertDialog>
      <AlertDialogTrigger asChild>
        <Button variant="ghost" className="self-start text-destructive">
          <Trash2Icon className="size-4" />
          Remove account from cal
        </Button>
      </AlertDialogTrigger>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>Remove {account.email}?</AlertDialogTitle>
          <AlertDialogDescription>
            Events stay in Google Calendar, and cal stops syncing this account.
          </AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel>Cancel</AlertDialogCancel>
          <AlertDialogAction
            variant="destructive"
            onClick={() => {
              remove.mutate(
                { params: { path: { accountId: account.id } } },
                {
                  onSuccess: () => {
                    void navigate("/settings", { replace: true });
                  },
                  onError: (error) => {
                    toast.error("Couldn’t remove account", { description: errorMessage(error) });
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
