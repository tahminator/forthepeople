import { useSearchParams } from "react-router";

import { ErrorState } from "@forthepeople/ui/components/error-state";
import { problemStatus } from "@forthepeople/ui/lib/errors";

import { ConnectMessage, ConnectSkeleton } from "@/app/connect/_components/connect-frame";
import { ConnectRequest } from "@/app/connect/_components/connect-request";
import { SignInToConnect } from "@/app/connect/_components/sign-in-to-connect";
import { loginErrorMessage } from "@/lib/login-error";
import { useMe } from "@/lib/queries/me";
import { requestLength } from "@/lib/queries/requests";

export function ConnectPage() {
  const [searchParams] = useSearchParams();
  const requestId = searchParams.get("request") ?? "";
  const error = loginErrorMessage(searchParams.get("error"));
  const me = useMe();

  if (requestId.length !== requestLength) {
    return (
      <ConnectMessage
        title="Nothing to approve"
        description="This page opens when an AI app asks to connect to one of your apps. Start from that app."
      />
    );
  }

  if (me.isPending) {
    return <ConnectSkeleton />;
  }

  if (me.isError || error !== undefined) {
    if (me.isError && problemStatus(me.error) !== 401) {
      return (
        <ErrorState title="Couldn’t load your account" error={me.error} onRetry={me.refetch} />
      );
    }

    return <SignInToConnect requestId={requestId} error={error} />;
  }

  return <ConnectRequest requestId={requestId} me={me.data} />;
}
