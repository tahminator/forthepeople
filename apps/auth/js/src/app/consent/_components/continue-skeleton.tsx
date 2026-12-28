import { LoadingRegion } from "@forthepeople/ui/components/skeletons";
import { Skeleton } from "@forthepeople/ui/components/ui/skeleton";

export function ContinueSkeleton() {
  return (
    <LoadingRegion
      label="Loading the sign-in"
      className="mx-auto flex min-h-dvh max-w-sm flex-col justify-center gap-10 px-6"
    >
      <div className="flex flex-col items-center gap-4">
        <Skeleton className="size-24 rounded-[22%]" />
        <Skeleton className="h-5 w-56" />
      </div>
      <Skeleton className="h-12 w-full rounded-full" />
    </LoadingRegion>
  );
}
