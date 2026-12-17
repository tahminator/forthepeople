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
} from "@forthepeople/ui/components/ui/alert-dialog";
import { errorMessage } from "@forthepeople/ui/lib/errors";

import { closeDeleteForever } from "@/lib/delete-forever";
import type { DeleteForeverRequest } from "@/lib/delete-forever";
import { useDeleteForeverRequest } from "@/lib/hooks/use-delete-forever-request";
import { useDeleteThread } from "@/lib/queries/threads";

function title(count: number): string {
  return count === 1
    ? "Delete this conversation forever?"
    : `Delete ${count} conversations forever?`;
}

export function DeleteForeverDialog() {
  const request = useDeleteForeverRequest();
  const remove = useDeleteThread();

  const confirm = (confirmed: DeleteForeverRequest) => {
    const toastId = `delete-${confirmed.threadIds.join(",")}`;
    const outcome = { failed: false };

    for (const threadId of confirmed.threadIds) {
      remove.mutate(
        { params: { path: { threadId } } },
        {
          onError: (error) => {
            if (!outcome.failed) {
              outcome.failed = true;
              toast.error(errorMessage(error), { id: toastId });
            }
          },
        },
      );
    }

    toast(confirmed.threadIds.length === 1 ? "Deleted forever" : "Conversations deleted forever", {
      id: toastId,
    });
    confirmed.onDeleted?.();
  };

  return (
    <AlertDialog
      open={request !== null}
      onOpenChange={(open) => {
        if (!open) {
          closeDeleteForever();
        }
      }}
    >
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>{title(request?.threadIds.length ?? 1)}</AlertDialogTitle>
          <AlertDialogDescription>
            This removes it from your mail server. It can’t be undone.
          </AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel>Cancel</AlertDialogCancel>
          <AlertDialogAction
            variant="destructive"
            onClick={() => {
              if (request !== null) {
                confirm(request);
              }
            }}
          >
            Delete forever
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}
