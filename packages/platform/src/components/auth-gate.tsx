import type { ReactNode } from "react";
import { Navigate } from "react-router";

import { TermsAcceptance } from "@forthepeople/platform/components/terms/terms-acceptance";
import { useMe } from "@forthepeople/platform/lib/queries/me";
import { ErrorState } from "@forthepeople/ui/components/error-state";
import { problemStatus } from "@forthepeople/ui/lib/errors";

interface AuthGateProps {
  fallback: ReactNode;
  children: ReactNode;
}

export function AuthGate({ fallback, children }: AuthGateProps) {
  const me = useMe();

  if (me.isPending) {
    return fallback;
  }

  if (me.isError) {
    if (problemStatus(me.error) === 401) {
      return <Navigate to="/login" replace />;
    }

    return <ErrorState title="Couldn’t load your account" error={me.error} onRetry={me.refetch} />;
  }

  if (!me.data.termsAccepted) {
    return <TermsAcceptance />;
  }

  return children;
}
