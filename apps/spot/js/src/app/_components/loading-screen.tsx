import { useLocation } from "react-router";

import { ShellToolbar } from "@forthepeople/ui/components/shell-toolbar";
import {
  DetailListSkeleton,
  LoadingRegion,
  PageSkeleton,
} from "@forthepeople/ui/components/skeletons";

import { HomeSkeleton } from "@/app/_components/home/home-skeleton";
import { TabBar } from "@/app/_components/tab-bar";

const label = "Loading spot";

export function LoadingScreen() {
  const { pathname } = useLocation();

  if (pathname !== "/") {
    return <PageSkeleton label={label} body={<DetailListSkeleton sections={[5, 3]} />} />;
  }

  return (
    <LoadingRegion label={label}>
      <div inert className="flex min-h-dvh flex-col">
        <ShellToolbar />
        <main className="relative mx-auto flex w-full max-w-2xl flex-1 flex-col gap-6 px-4 pt-1 pb-[calc(env(safe-area-inset-bottom)+6.5rem)]">
          <HomeSkeleton />
        </main>
        <TabBar />
      </div>
    </LoadingRegion>
  );
}
