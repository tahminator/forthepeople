import { toast } from "sonner";

import {
  useApproveAuthorization,
  useDenyAuthorization,
} from "@forthepeople/platform/lib/queries/oauth";
import type { OAuthScope } from "@forthepeople/platform/lib/types/api";
import { Button } from "@forthepeople/ui/components/ui/button";
import { Spinner } from "@forthepeople/ui/components/ui/spinner";
import { errorMessage } from "@forthepeople/ui/lib/errors";

function returnToApp(redirectTo: string) {
  globalThis.location.assign(redirectTo);
}

function showFailure(title: string) {
  return (error: unknown) => {
    toast.error(title, { description: errorMessage(error) });
  };
}

interface ConsentActionsProps {
  request: string;
  scopes: OAuthScope[];
}

export function ConsentActions({ request, scopes }: ConsentActionsProps) {
  const approve = useApproveAuthorization();
  const deny = useDenyAuthorization();
  const busy = approve.isPending || deny.isPending || approve.isSuccess || deny.isSuccess;
  const path = { requestId: request };

  const onApprove = () => {
    approve.mutate(
      { params: { path }, body: { scopes } },
      {
        onSuccess: (data) => {
          returnToApp(data.redirectTo);
        },
        onError: showFailure("Couldn’t approve"),
      },
    );
  };

  const onDeny = () => {
    deny.mutate(
      { params: { path } },
      {
        onSuccess: (data) => {
          returnToApp(data.redirectTo);
        },
        onError: showFailure("Couldn’t deny"),
      },
    );
  };

  return (
    <div className="grid grid-cols-2 gap-3">
      <Button size="lg" variant="outline" disabled={busy} onClick={onDeny}>
        {deny.isPending ? <Spinner /> : null}
        Deny
      </Button>
      <Button size="lg" disabled={busy} onClick={onApprove}>
        {approve.isPending ? <Spinner /> : null}
        Approve
      </Button>
    </div>
  );
}
