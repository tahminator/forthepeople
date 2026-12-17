import { ListSkeleton, LoadingRegion } from "@forthepeople/ui/components/skeletons";
import { Card, CardContent } from "@forthepeople/ui/components/ui/card";
import { Skeleton } from "@forthepeople/ui/components/ui/skeleton";

const titleWidths = ["w-36", "w-28", "w-40", "w-32", "w-24", "w-44", "w-30", "w-38"];

export function TransactionListSkeleton({ days = 2 }: { days?: number }) {
  return (
    <LoadingRegion label="Loading transactions">
      <div className="flex flex-col gap-6">
        {[4, 3, 3, 2].slice(0, days).map((rows, day) => (
          <ListSkeleton key={titleWidths[day]} header rows={rows} leading="badge" />
        ))}
      </div>
    </LoadingRegion>
  );
}

export function RangePickerSkeleton({ options = 6 }: { options?: number }) {
  return (
    <div className="flex gap-1">
      {titleWidths.slice(0, options).map((width) => (
        <Skeleton key={width} className="h-8 flex-1 rounded-full" />
      ))}
    </div>
  );
}

interface SummaryCardSkeletonProps {
  chart?: "area" | "none";
  stats?: boolean;
  change?: boolean;
  rangePicker?: boolean;
}

export function SummaryCardSkeleton({
  chart = "none",
  stats = false,
  change = false,
  rangePicker = false,
}: SummaryCardSkeletonProps) {
  return (
    <Card>
      <CardContent className="flex flex-col gap-4">
        <div className="flex flex-col gap-2">
          <Skeleton className="h-4 w-32" />
          <Skeleton className="h-9 w-48" />
          {change ? <Skeleton className="h-4 w-40" /> : null}
        </div>
        {stats ? (
          <div className="grid grid-cols-2 gap-3">
            <Skeleton className="h-14 rounded-2xl" />
            <Skeleton className="h-14 rounded-2xl" />
          </div>
        ) : null}
        {chart === "area" ? <Skeleton className="h-52 w-full rounded-2xl" /> : null}
        {rangePicker ? <RangePickerSkeleton /> : null}
      </CardContent>
    </Card>
  );
}
