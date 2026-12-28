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
} from "@forthepeople/ui/components/ui/alert-dialog";
import { Button } from "@forthepeople/ui/components/ui/button";
import { errorMessage } from "@forthepeople/ui/lib/errors";

import { useRevokeGrant } from "@/lib/queries/oauth";
import type { OAuthGrant } from "@/lib/types/api";

export function RevokeGrantButton({ grant, app }: { grant: OAuthGrant; app: string }) {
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
          <AlertDialogTitle>
            Disconnect {grant.clientName} from {app}?
          </AlertDialogTitle>
          <AlertDialogDescription>
            It can’t renew its access, and what it already has stops working within 10 minutes. To
            use it again you’ll need to approve it again.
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
