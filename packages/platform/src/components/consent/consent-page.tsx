import { useSearchParams } from "react-router";
import { z } from "zod";

import {
  ConsentMessage,
  ConsentSkeleton,
} from "@forthepeople/platform/components/consent/consent-frame";
import { ConsentRequestLoader } from "@forthepeople/platform/components/consent/consent-request-loader";
import { SignInToContinue } from "@forthepeople/platform/components/consent/sign-in-to-continue";
import type { LoginError } from "@forthepeople/platform/components/consent/sign-in-to-continue";
import { useAppConfig } from "@forthepeople/platform/lib/app-config";
import { useMe } from "@forthepeople/platform/lib/queries/me";
import { ErrorState } from "@forthepeople/ui/components/error-state";
import { problemStatus } from "@forthepeople/ui/lib/errors";

const requestSchema = z.string().regex(/^[A-Za-z0-9_-]{43}$/u);

const loginErrorSchema = z.enum(["not_allowed", "failed"]);

function readSearch(searchParams: URLSearchParams): { request: string; error: LoginError | null } {
  const request = requestSchema.safeParse(searchParams.get("request"));
  const error = loginErrorSchema.safeParse(searchParams.get("error"));

  return {
    request: request.success ? request.data : "",
    error: error.success ? error.data : null,
  };
}

export function ConsentPage() {
  const { name } = useAppConfig();
  const [searchParams] = useSearchParams();
  const { request, error } = readSearch(searchParams);
  const me = useMe();

  if (request === "") {
    return (
      <ConsentMessage
        title="Nothing to approve"
        description={`This page opens when an app asks to connect to ${name}. Start from your app.`}
      />
    );
  }

  if (me.isPending) {
    return <ConsentSkeleton />;
  }

  if (me.isError) {
    if (problemStatus(me.error) === 401) {
      return <SignInToContinue request={request} error={error} />;
    }

    return <ErrorState title="Couldn’t load your account" error={me.error} onRetry={me.refetch} />;
  }

  return <ConsentRequestLoader request={request} termsAccepted={me.data.termsAccepted} />;
}
