import type { ReactNode } from "react";

import { ListRow } from "@/components/list-section";
import { Card, CardContent } from "@/components/ui/card";
import { Skeleton } from "@/components/ui/skeleton";
import { cn } from "@/lib/utils";

const titleWidths = ["w-44", "w-36", "w-52", "w-40", "w-48"];
const subtitleWidths = ["w-28", "w-32", "w-24", "w-36", "w-20"];
const fieldWidths = ["w-44", "w-56", "w-40", "w-48"];
const detailRows = ["w-16", "w-24", "w-20"];
const detailValues = ["w-24", "w-32", "w-14"];
const colorSwatches = [0, 1, 2, 3, 4];
const scheduleGroups = [0, 1];
const gridHours = [0, 1, 2, 3, 4, 5, 6, 7];
const monthCells = Array.from({ length: 35 }, (_item, index) => index);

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

function ScheduleRowSkeleton({ index }: { index: number }) {
  return (
    <ListRow className="items-center gap-3 px-4 py-3 not-first:before:left-4">
      <div className="flex w-16 shrink-0 flex-col gap-1">
        <Skeleton className="h-3.5 w-12" />
        <Skeleton className="h-3 w-10" />
      </div>
      <Skeleton className="h-8 w-1 shrink-0 rounded-full" />
      <div className="flex min-w-0 flex-1 flex-col gap-1.5">
        <Skeleton className={cn("h-4", titleWidths[index % titleWidths.length])} />
        <Skeleton className={cn("h-3.5", subtitleWidths[index % subtitleWidths.length])} />
      </div>
    </ListRow>
  );
}

export function ScheduleSkeleton({ rows = 3 }: { rows?: number }) {
  return (
    <LoadingRegion label="Loading schedule">
      <div className="flex flex-col gap-5">
        {scheduleGroups.map((group) => (
          <div key={group} className="flex flex-col gap-1.5">
            <Skeleton className="mx-4 h-3.5 w-24" />
            <ul className="overflow-hidden rounded-[26px] bg-card">
              {titleWidths.slice(0, rows).map((width, index) => (
                <ScheduleRowSkeleton key={`${group}-${width}`} index={index} />
              ))}
            </ul>
          </div>
        ))}
      </div>
    </LoadingRegion>
  );
}

export function TimeGridSkeleton({ columns = 1 }: { columns?: number }) {
  return (
    <LoadingRegion label="Loading calendar">
      <div className="overflow-hidden rounded-[26px] bg-card p-3">
        <div className="flex flex-col gap-3">
          {gridHours.map((hour) => (
            <div key={hour} className="flex items-center gap-3">
              <Skeleton className="h-3 w-10 shrink-0" />
              <div
                className="grid flex-1 gap-2"
                style={{ gridTemplateColumns: `repeat(${columns}, minmax(0, 1fr))` }}
              >
                {Array.from({ length: columns }, (_col, col) => (
                  <Skeleton key={col} className="h-10 w-full rounded-xl" />
                ))}
              </div>
            </div>
          ))}
        </div>
      </div>
    </LoadingRegion>
  );
}

export function MonthSkeleton() {
  return (
    <LoadingRegion label="Loading month">
      <div className="flex flex-col gap-5">
        <div className="grid grid-cols-7 gap-2 rounded-[26px] bg-card p-4">
          {monthCells.map((cell) => (
            <div key={cell} className="flex flex-col items-center gap-1 py-1">
              <Skeleton className="size-6 rounded-full" />
              <Skeleton className="h-2 w-8 rounded-full" />
            </div>
          ))}
        </div>
        <ScheduleSkeleton rows={2} />
      </div>
    </LoadingRegion>
  );
}

export function SummaryCardSkeleton() {
  return (
    <LoadingRegion label="Loading event">
      <Card className="overflow-hidden">
        <Skeleton className="h-1 w-full rounded-none" />
        <CardContent className="flex flex-col gap-4 p-4">
          <div className="flex gap-3">
            <Skeleton className="h-16 w-14 shrink-0 rounded-xl" />
            <div className="flex flex-1 flex-col gap-2">
              <Skeleton className="h-5 w-20 rounded-full" />
              <Skeleton className="h-5 w-3/4" />
              <Skeleton className="h-4 w-2/3" />
            </div>
          </div>
          <Skeleton className="h-10 w-44 rounded-full" />
          <div className="flex flex-col gap-2">
            <Skeleton className="h-4 w-full" />
            <Skeleton className="h-4 w-5/6" />
          </div>
        </CardContent>
      </Card>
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
    <LoadingRegion label="Loading cal">
      <div className="mx-auto flex min-h-dvh w-full max-w-2xl flex-col gap-4 px-4 pt-[calc(env(safe-area-inset-top)+4rem)]">
        <Skeleton className="mx-1 h-9 w-28" />
        <Skeleton className="h-11 w-full rounded-full" />
        <ScheduleSkeleton />
      </div>
    </LoadingRegion>
  );
}
