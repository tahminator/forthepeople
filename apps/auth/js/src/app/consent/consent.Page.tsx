import { useSearchParams } from "react-router";

import { problemStatus } from "@forthepeople/ui/lib/errors";

import { ContinueAs } from "@/app/consent/_components/continue-as";
import { ContinueSkeleton } from "@/app/consent/_components/continue-skeleton";
import { ExpiredRequest } from "@/app/consent/_components/expired-request";
import { SignInToContinue } from "@/app/consent/_components/sign-in-to-continue";
import { loginErrorMessage } from "@/lib/login-error";
import { useMe } from "@/lib/queries/me";
import { requestLength, useSignInRequest } from "@/lib/queries/requests";

export function ContinuePage() {
  const [searchParams] = useSearchParams();
  const requestId = searchParams.get("request") ?? "";
  const error = loginErrorMessage(searchParams.get("error"));
  const request = useSignInRequest(requestId);
  const me = useMe();

  if (requestId.length !== requestLength || request.isError) {
    return <ExpiredRequest />;
  }

  if (request.isPending || me.isPending) {
    return <ContinueSkeleton />;
  }

  const signedIn = !me.isError;

  if (error !== undefined || !signedIn) {
    if (me.isError && problemStatus(me.error) !== 401) {
      return <ExpiredRequest />;
    }

    return <SignInToContinue requestId={requestId} app={request.data} error={error} />;
  }

  return <ContinueAs requestId={requestId} app={request.data.app} email={me.data.email} />;
}
