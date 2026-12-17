import { AuthGate } from "@forthepeople/platform/components/auth-gate";
import { PageSkeleton } from "@forthepeople/ui/components/skeletons";
import { Skeleton } from "@forthepeople/ui/components/ui/skeleton";

import { AppShell } from "@/app/_components/app-shell";
import { DeleteForeverDialog } from "@/components/delete-forever-dialog";
import { MessageListSkeleton } from "@/components/skeletons";

export function AuthenticatedLayout() {
  return (
    <AuthGate
      fallback={
        <PageSkeleton
          label="Loading eml"
          body={
            <>
              <Skeleton className="h-11 w-full rounded-full" />
              <MessageListSkeleton />
            </>
          }
        />
      }
    >
      <AppShell />
      <DeleteForeverDialog />
    </AuthGate>
  );
}
