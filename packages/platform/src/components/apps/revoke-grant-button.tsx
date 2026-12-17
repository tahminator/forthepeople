import { toast } from "sonner";

import { useRevokeGrant } from "@forthepeople/platform/lib/queries/oauth";
import type { OAuthGrant } from "@forthepeople/platform/lib/types/api";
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
} from "@forthepeople/ui/components/ui/alert-dialog";
import { Button } from "@forthepeople/ui/components/ui/button";
import { errorMessage } from "@forthepeople/ui/lib/errors";

export function RevokeGrantButton({ grant }: { grant: OAuthGrant }) {
  const revoke = useRevokeGrant();

  return (
    <AlertDialog>
      <AlertDialogTrigger asChild>
        <Button size="sm" variant="ghost" className="text-destructive" disabled={revoke.isPending}>
          Revoke
        </Button>
      </AlertDialogTrigger>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>Disconnect {grant.clientName}?</AlertDialogTitle>
          <AlertDialogDescription>
            It loses access immediately. To use it again you’ll need to approve it again.
          </AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel>Cancel</AlertDialogCancel>
          <AlertDialogAction
            variant="destructive"
            onClick={() => {
              revoke.mutate(
                { params: { path: { grantId: grant.id } } },
                {
                  onError: (error) => {
                    toast.error(errorMessage(error));
                  },
                },
              );
            }}
          >
            Revoke
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}
