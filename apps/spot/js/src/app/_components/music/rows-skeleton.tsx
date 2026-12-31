import { ListRow, ListRowLabel, ListSection } from "@forthepeople/ui/components/list-section";
import { Skeleton } from "@forthepeople/ui/components/ui/skeleton";
import { cn } from "@forthepeople/ui/lib/utils";

const titleWidths = ["w-36", "w-28", "w-40", "w-32", "w-24", "w-44", "w-30", "w-38"];

const leadingClasses = {
  number: "h-4 w-6",
  track: "size-11 rounded-[10px]",
  media: "size-12 rounded-[10px]",
};

const dividerClasses = {
  number: "not-first:before:left-13",
  track: "not-first:before:left-18",
  media: "not-first:before:left-19",
};

interface RowsSkeletonProps {
  rows?: number;
  header?: string | undefined;
  leading?: keyof typeof leadingClasses;
}

export function RowsSkeleton({ rows = 8, header, leading = "track" }: RowsSkeletonProps) {
  return (
    <ListSection header={header}>
      {titleWidths.slice(0, rows).map((width) => (
        <ListRow key={width} className={dividerClasses[leading]}>
          <Skeleton className={cn("shrink-0", leadingClasses[leading])} />
          <ListRowLabel
            title={<Skeleton className={cn("inline-block h-4 align-middle", width)} />}
            subtitle={<Skeleton className="inline-block h-3 w-24 align-middle" />}
          />
        </ListRow>
      ))}
    </ListSection>
  );
}
