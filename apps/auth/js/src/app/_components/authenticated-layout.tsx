import { Navigate, Outlet } from "react-router";

import { ErrorState } from "@forthepeople/ui/components/error-state";
import { DetailListSkeleton, PageSkeleton } from "@forthepeople/ui/components/skeletons";
import { problemStatus } from "@forthepeople/ui/lib/errors";

import { Screen } from "@/components/screen";
import { useMe } from "@/lib/queries/me";

export function AuthenticatedLayout() {
  const me = useMe();

  if (me.isPending) {
    return (
      <PageSkeleton
        label="Loading your account"
        body={<DetailListSkeleton sections={[1, 3, 1]} />}
      />
    );
  }

  if (me.isError) {
    if (problemStatus(me.error) === 401) {
      return <Navigate to="/login" replace />;
    }

    return (
      <Screen title="Account">
        <ErrorState title="Couldn’t load your account" error={me.error} onRetry={me.refetch} />
      </Screen>
    );
  }

  return <Outlet />;
}
