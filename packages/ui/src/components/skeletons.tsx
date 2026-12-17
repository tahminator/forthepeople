import type { ReactNode } from "react";

import { ListRow } from "@forthepeople/ui/components/list-section";
import { Card, CardContent, CardHeader } from "@forthepeople/ui/components/ui/card";
import { Skeleton } from "@forthepeople/ui/components/ui/skeleton";
import { cn } from "@forthepeople/ui/lib/utils";

const titleWidths = ["w-36", "w-28", "w-40", "w-32", "w-24", "w-44", "w-30", "w-38"];

const subtitleWidths = ["w-20", "w-28", "w-16", "w-24", "w-20", "w-32", "w-18", "w-26"];

const labelWidths = ["w-20", "w-24", "w-16", "w-28", "w-20", "w-24", "w-18", "w-22"];

const valueWidths = ["w-28", "w-20", "w-32", "w-24", "w-16", "w-28", "w-20", "w-24"];

const composeFieldWidths = ["w-44", "w-56", "w-40", "w-48"];

const defaultSections = [3];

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

function SectionSkeleton({ header, children }: { header: boolean; children: ReactNode }) {
  return (
    <div className="flex flex-col gap-1.5">
      {header ? <Skeleton className="mx-4 h-3 w-24" /> : null}
      <ul className="overflow-hidden rounded-[26px] bg-card">{children}</ul>
    </div>
  );
}

type Leading = "avatar" | "badge" | "none";

function LeadingSkeleton({ leading }: { leading: Leading }) {
  if (leading === "none") {
    return null;
  }

  return (
    <Skeleton className={cn("shrink-0 rounded-full", leading === "badge" ? "size-10" : "size-8")} />
  );
}

interface ListRowSkeletonProps {
  index: number;
  leading: Leading;
  trailing: boolean;
  subtitle: boolean;
}

function ListRowSkeleton({ index, leading, trailing, subtitle }: ListRowSkeletonProps) {
  return (
    <ListRow className={leading === "none" ? "not-first:before:left-4" : undefined}>
      <LeadingSkeleton leading={leading} />
      <div className="flex min-w-0 flex-1 flex-col gap-1.5">
        <Skeleton className={cn("h-4", titleWidths[index % titleWidths.length])} />
        {subtitle ? (
          <Skeleton className={cn("h-3", subtitleWidths[index % subtitleWidths.length])} />
        ) : null}
      </div>
      {trailing ? <Skeleton className="h-4 w-16 shrink-0" /> : null}
    </ListRow>
  );
}

interface ListSkeletonProps {
  rows?: number;
  header?: boolean;
  leading?: Leading;
  trailing?: boolean;
  subtitle?: boolean;
}

export function ListSkeleton({
  rows = 4,
  header = false,
  leading = "avatar",
  trailing = true,
  subtitle = true,
}: ListSkeletonProps) {
  return (
    <SectionSkeleton header={header}>
      {titleWidths.slice(0, rows).map((width, index) => (
        <ListRowSkeleton
          key={width}
          index={index}
          leading={leading}
          trailing={trailing}
          subtitle={subtitle}
        />
      ))}
    </SectionSkeleton>
  );
}

export function DetailListSkeleton({ sections = defaultSections }: { sections?: number[] }) {
  return (
    <LoadingRegion label="Loading details">
      {sections.map((rows, section) => (
        <SectionSkeleton key={titleWidths[section]} header>
          {labelWidths.slice(0, rows).map((width, index) => (
            <ListRow key={width} className="justify-between not-first:before:left-4">
              <Skeleton className={cn("h-4", width)} />
              <Skeleton
                className={cn("h-4", valueWidths[(index + section) % valueWidths.length])}
              />
            </ListRow>
          ))}
        </SectionSkeleton>
      ))}
    </LoadingRegion>
  );
}

export function FormCardSkeleton({
  fields = 2,
  label = "Loading",
}: {
  fields?: number;
  label?: string;
}) {
  return (
    <LoadingRegion label={label}>
      <Card>
        <CardHeader className="flex items-start justify-between gap-3">
          <div className="flex flex-col gap-2">
            <Skeleton className="h-5 w-24" />
            <Skeleton className="h-4 w-56" />
          </div>
          <Skeleton className="h-5 w-16 rounded-full" />
        </CardHeader>
        <CardContent className="flex flex-col gap-6">
          <div className="flex flex-col gap-2">
            <Skeleton className="h-4 w-full" />
            <Skeleton className="h-4 w-11/12" />
            <Skeleton className="h-4 w-3/4" />
          </div>
          <div className="flex flex-col gap-4">
            {labelWidths.slice(0, fields).map((width) => (
              <div key={width} className="flex flex-col gap-2">
                <Skeleton className={cn("h-3.5", width)} />
                <Skeleton className="h-9 w-full" />
              </div>
            ))}
            <Skeleton className="h-9 w-full" />
          </div>
        </CardContent>
      </Card>
    </LoadingRegion>
  );
}

export function ComposeSkeleton({
  fields = 3,
  label = "Loading draft",
}: {
  fields?: number;
  label?: string;
}) {
  return (
    <LoadingRegion label={label}>
      <div className="flex flex-col gap-4">
        <div className="overflow-hidden rounded-[26px] bg-card">
          {composeFieldWidths.slice(0, fields).map((width) => (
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

export function PageSkeleton({ label, body }: { label: string; body: ReactNode }) {
  return (
    <LoadingRegion label={label}>
      <div className="mx-auto flex min-h-dvh w-full max-w-2xl flex-col gap-6 px-4 pt-[calc(env(safe-area-inset-top)+4rem)]">
        <Skeleton className="mx-1 h-9 w-32" />
        {body}
      </div>
    </LoadingRegion>
  );
}
