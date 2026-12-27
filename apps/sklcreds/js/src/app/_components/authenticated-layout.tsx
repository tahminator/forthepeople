import { AuthGate } from "@forthepeople/platform/components/auth-gate";
import { DetailListSkeleton, PageSkeleton } from "@forthepeople/ui/components/skeletons";

import { AppShell } from "@/app/_components/app-shell";

export function AuthenticatedLayout() {
  return (
    <AuthGate
      fallback={
        <PageSkeleton label="Loading sklcreds" body={<DetailListSkeleton sections={[5, 1]} />} />
      }
    >
      <AppShell />
    </AuthGate>
  );
}
