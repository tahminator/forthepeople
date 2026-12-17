import { AuthGate } from "@forthepeople/platform/components/auth-gate";
import { PageSkeleton } from "@forthepeople/ui/components/skeletons";
import { Skeleton } from "@forthepeople/ui/components/ui/skeleton";

import { AppShell } from "@/app/_components/app-shell";
import { QuickCreateProvider } from "@/app/_components/quick-create-provider";
import { ScheduleSkeleton } from "@/components/skeletons";

export function AuthenticatedLayout() {
  return (
    <AuthGate
      fallback={
        <PageSkeleton
          label="Loading cal"
          body={
            <>
              <Skeleton className="h-11 w-full rounded-full" />
              <ScheduleSkeleton />
            </>
          }
        />
      }
    >
      <QuickCreateProvider>
        <AppShell />
      </QuickCreateProvider>
    </AuthGate>
  );
}
