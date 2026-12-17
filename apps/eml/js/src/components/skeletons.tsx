import { ListRow } from "@forthepeople/ui/components/list-section";
import { LoadingRegion } from "@forthepeople/ui/components/skeletons";
import { Card, CardContent } from "@forthepeople/ui/components/ui/card";
import { Skeleton } from "@forthepeople/ui/components/ui/skeleton";
import { cn } from "@forthepeople/ui/lib/utils";

const senderWidths = ["w-32", "w-28", "w-36", "w-24", "w-30"];

const subjectWidths = ["w-52", "w-44", "w-60", "w-48", "w-40"];

const snippetWidths = ["w-3/4", "w-2/3", "w-4/5", "w-3/5", "w-3/4"];

function MessageRowSkeleton({ index, avatar }: { index: number; avatar: boolean }) {
  return (
    <ListRow
      className={cn(
        "items-start gap-2 px-4 py-1.5",
        avatar ? "not-first:before:right-4 not-first:before:left-4" : "not-first:before:left-8",
      )}
    >
      {avatar ? null : (
        <span className="flex h-5 w-2.5 shrink-0 items-center justify-center" aria-hidden="true">
          {index === 0 ? <Skeleton className="size-2.5 rounded-full" /> : null}
        </span>
      )}
      {avatar ? <Skeleton className="mt-1 mr-1 size-10 shrink-0 rounded-full" /> : null}
      <span className="flex min-w-0 flex-1 flex-col">
        <span className="flex h-5 items-center justify-between gap-2">
          <Skeleton className={cn("h-3.5", senderWidths[index % senderWidths.length])} />
          <span className="flex shrink-0 items-center gap-1.5">
            {avatar && index === 0 ? <Skeleton className="size-2 rounded-full" /> : null}
            <Skeleton className="h-3 w-10" />
          </span>
        </span>
        <span className="flex h-4 items-center">
          <Skeleton className={cn("h-3", subjectWidths[index % subjectWidths.length])} />
        </span>
        <span className="flex h-4 items-center">
          <Skeleton className="h-3 w-full" />
        </span>
        <span className="flex h-4 items-center">
          <Skeleton className={cn("h-3", snippetWidths[index % snippetWidths.length])} />
        </span>
      </span>
    </ListRow>
  );
}

export function MessageListSkeleton({
  rows = 5,
  avatars = true,
}: {
  rows?: number;
  avatars?: boolean;
}) {
  return (
    <LoadingRegion label="Loading messages">
      <ul className="overflow-hidden rounded-[26px] bg-card">
        {senderWidths.slice(0, rows).map((width, index) => (
          <MessageRowSkeleton key={width} index={index} avatar={avatars} />
        ))}
      </ul>
    </LoadingRegion>
  );
}

export function ThreadDetailSkeleton() {
  return (
    <LoadingRegion label="Loading thread">
      <div className="flex flex-col gap-4">
        <Skeleton className="mx-1 h-7 w-3/4" />
        {[0, 1].map((card) => (
          <Card key={card}>
            <CardContent className="flex flex-col gap-4">
              <div className="flex items-start justify-between gap-3">
                <div className="flex min-w-0 flex-col gap-1.5">
                  <Skeleton className="h-4 w-32" />
                  <Skeleton className="h-3 w-44" />
                </div>
                <div className="flex shrink-0 items-center gap-2 pt-0.5">
                  <Skeleton className="h-3 w-12" />
                  <Skeleton className="size-2.5 rounded-full" />
                </div>
              </div>
              <div className="flex flex-col gap-2">
                <Skeleton className="h-4 w-full" />
                <Skeleton className="h-4 w-11/12" />
                <Skeleton className="h-4 w-4/5" />
                {card === 0 ? <Skeleton className="h-4 w-2/3" /> : null}
              </div>
            </CardContent>
          </Card>
        ))}
      </div>
    </LoadingRegion>
  );
}
