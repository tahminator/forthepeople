import { toast } from "sonner";

import { Button } from "@forthepeople/ui/components/ui/button";
import { Spinner } from "@forthepeople/ui/components/ui/spinner";
import { errorMessage } from "@forthepeople/ui/lib/errors";

import { useApproveAuthorization, useDenyAuthorization } from "@/lib/queries/oauth";
import type { OAuthScope } from "@/lib/types/api";

function returnToApp(redirectTo: string) {
  globalThis.location.assign(redirectTo);
}

function showFailure(title: string) {
  return (error: unknown) => {
    toast.error(title, { description: errorMessage(error) });
  };
}

interface ConnectActionsProps {
  requestId: string;
  scopes: OAuthScope[];
}

export function ConnectActions({ requestId, scopes }: ConnectActionsProps) {
  const approve = useApproveAuthorization();
  const deny = useDenyAuthorization();
  const busy = approve.isPending || deny.isPending || approve.isSuccess || deny.isSuccess;
  const path = { requestId };

  return (
    <div className="grid grid-cols-2 gap-3">
      <Button
        size="lg"
        variant="outline"
        disabled={busy}
        onClick={() => {
          deny.mutate(
            { params: { path } },
            {
              onSuccess: (data) => {
                returnToApp(data.redirectTo);
              },
              onError: showFailure("Couldn’t deny"),
            },
          );
        }}
      >
        {deny.isPending ? <Spinner /> : null}
        Deny
      </Button>
      <Button
        size="lg"
        disabled={busy}
        onClick={() => {
          approve.mutate(
            { params: { path }, body: { scopes } },
            {
              onSuccess: (data) => {
                returnToApp(data.redirectTo);
              },
              onError: showFailure("Couldn’t approve"),
            },
          );
        }}
      >
        {approve.isPending ? <Spinner /> : null}
        Approve
      </Button>
    </div>
  );
}
