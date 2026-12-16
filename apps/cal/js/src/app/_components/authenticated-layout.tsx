import { Navigate } from "react-router";

import { AppShell } from "@/app/_components/app-shell";
import { QuickCreateProvider } from "@/app/_components/quick-create-provider";
import { TermsAcceptance } from "@/app/_components/terms-acceptance";
import { ErrorState } from "@/components/error-state";
import { PageSkeleton } from "@/components/skeletons";
import { problemStatus } from "@/lib/errors";
import { useMe } from "@/lib/queries/me";

export function AuthenticatedLayout() {
  const me = useMe();

  if (me.isPending) {
    return <PageSkeleton />;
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

  return (
    <QuickCreateProvider>
      <AppShell />
    </QuickCreateProvider>
  );
}
