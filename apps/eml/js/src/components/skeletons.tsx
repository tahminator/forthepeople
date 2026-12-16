import type { ReactNode } from "react";

import { ListRow } from "@/components/list-section";
import { Card, CardContent } from "@/components/ui/card";
import { Skeleton } from "@/components/ui/skeleton";
import { cn } from "@/lib/utils";

const senderWidths = ["w-32", "w-28", "w-36", "w-24", "w-30"];

const subjectWidths = ["w-52", "w-44", "w-60", "w-48", "w-40"];

const snippetWidths = ["w-3/4", "w-2/3", "w-4/5", "w-3/5", "w-3/4"];

const fieldWidths = ["w-44", "w-56", "w-40", "w-48"];

const detailRows = ["w-16", "w-24", "w-20"];

const detailValues = ["w-24", "w-32", "w-14"];

const colorSwatches = [0, 1, 2, 3, 4, 5];

export function LoadingRegion({
  label = "Loading",
  className,
  children,
}: {
  label?: string;
  className?: string;
  children: ReactNode;
}) {
  return (
    <output aria-busy="true" aria-label={label} className={cn("contents", className)}>
      {children}
    </output>
  );
}

function MessageRowSkeleton({ index }: { index: number }) {
  return (
    <ListRow className="items-start gap-2.5 px-4 py-2 not-first:before:left-8">
      <span className="flex w-2 shrink-0 justify-center pt-1.5" aria-hidden="true">
        {index === 0 ? <Skeleton className="size-2 rounded-full" /> : null}
      </span>
      <span className="flex min-w-0 flex-1 flex-col gap-1.5">
        <span className="flex items-center justify-between gap-2">
          <Skeleton className={cn("h-4", senderWidths[index % senderWidths.length])} />
          <Skeleton className="h-3 w-10 shrink-0" />
        </span>
        <Skeleton className={cn("h-3.5", subjectWidths[index % subjectWidths.length])} />
        <Skeleton className="h-3.5 w-full" />
        <Skeleton className={cn("h-3.5", snippetWidths[index % snippetWidths.length])} />
      </span>
    </ListRow>
  );
}

export function MessageListSkeleton({ rows = 5 }: { groups?: number; rows?: number }) {
  return (
    <LoadingRegion label="Loading messages">
      <ul className="overflow-hidden rounded-[26px] bg-card">
        {senderWidths.slice(0, rows).map((width, index) => (
          <MessageRowSkeleton key={width} index={index} />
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

export function DetailListSkeleton() {
  return (
    <LoadingRegion label="Loading details">
      <div className="flex flex-col gap-6">
        <div className="flex items-center gap-3 px-1">
          <Skeleton className="size-3 shrink-0 rounded-full" />
          <div className="flex flex-col gap-1.5">
            <Skeleton className="h-6 w-48" />
            <Skeleton className="h-3.5 w-28" />
          </div>
        </div>
        <ul className="overflow-hidden rounded-[26px] bg-card">
          {detailRows.map((width, index) => (
            <ListRow key={width} className="justify-between not-first:before:left-4">
              <Skeleton className={cn("h-4", width)} />
              <Skeleton className={cn("h-4", detailValues[index % detailValues.length])} />
            </ListRow>
          ))}
        </ul>
        <Card>
          <CardContent className="flex flex-col gap-4">
            <div className="flex flex-col gap-2">
              <Skeleton className="h-3.5 w-24" />
              <Skeleton className="h-9 w-full rounded-xl" />
            </div>
            <div className="flex flex-col gap-2">
              <Skeleton className="h-3.5 w-16" />
              <div className="flex gap-2.5">
                {colorSwatches.map((swatch) => (
                  <Skeleton key={swatch} className="size-8 rounded-full" />
                ))}
              </div>
            </div>
            <Skeleton className="h-11 w-full rounded-full" />
          </CardContent>
        </Card>
        <Skeleton className="h-11 w-full rounded-full" />
      </div>
    </LoadingRegion>
  );
}

export function FormCardSkeleton({ fields = 3 }: { fields?: number }) {
  return (
    <LoadingRegion label="Loading draft">
      <div className="flex flex-col gap-4">
        <div className="overflow-hidden rounded-[26px] bg-card">
          {fieldWidths.slice(0, fields).map((width) => (
            <div
              key={width}
              className="relative flex min-h-12 items-center gap-3 px-4 py-2 not-first:before:absolute not-first:before:top-0 not-first:before:right-4 not-first:before:left-4 not-first:before:h-px not-first:before:bg-border"
            >
              <Skeleton className="h-3.5 w-12 shrink-0" />
              <Skeleton className={cn("h-4", width)} />
            </div>
          ))}
        </div>
        <div className="flex min-h-72 flex-col gap-2.5 rounded-[26px] bg-card px-4 py-4">
          <Skeleton className="h-4 w-3/4" />
          <Skeleton className="h-4 w-full" />
          <Skeleton className="h-4 w-2/3" />
        </div>
      </div>
    </LoadingRegion>
  );
}

export function PageSkeleton() {
  return (
    <LoadingRegion label="Loading eml">
      <div className="mx-auto flex min-h-dvh w-full max-w-2xl flex-col gap-4 px-4 pt-[calc(env(safe-area-inset-top)+4rem)]">
        <Skeleton className="mx-1 h-9 w-28" />
        <Skeleton className="h-11 w-full rounded-full" />
        <MessageListSkeleton />
      </div>
    </LoadingRegion>
  );
}
