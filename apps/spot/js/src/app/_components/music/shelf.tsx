import type { ReactNode } from "react";
import { Link, useLocation } from "react-router";

import { Skeleton } from "@forthepeople/ui/components/ui/skeleton";
import { useShell } from "@forthepeople/ui/lib/hooks/use-shell";
import { cn } from "@forthepeople/ui/lib/utils";

import { Artwork } from "@/app/_components/music/artwork";

const placeholders = ["one", "two", "three", "four", "five"];

interface ShelfProps {
  header: string;
  action?: ReactNode;
  children: ReactNode;
}

export function Shelf({ header, action, children }: ShelfProps) {
  return (
    <section className="flex flex-col gap-2.5">
      <div className="flex items-baseline justify-between gap-3 px-1">
        <h2 className="type-title3 font-semibold">{header}</h2>
        {action}
      </div>
      <ul className="-mx-4 flex snap-x scroll-px-4 [scrollbar-width:none] gap-3.5 overflow-x-auto overscroll-x-contain px-4 pb-1">
        {children}
      </ul>
    </section>
  );
}

export const shelfItemClass =
  "flex w-full flex-col gap-2 rounded-2xl outline-none focus-visible:ring-4 focus-visible:ring-ring/35 active:opacity-70";

interface ShelfItemContentProps {
  title: string;
  subtitle?: string | undefined;
  artwork: string | null;
  kind: "album" | "artist" | "liked" | "playlist" | "track";
}

export function ShelfItemContent({ title, subtitle, artwork, kind }: ShelfItemContentProps) {
  return (
    <>
      <Artwork
        src={artwork}
        kind={kind}
        className={cn("size-34", kind !== "artist" && "rounded-2xl")}
      />
      <span className="min-w-0 px-0.5">
        <span className="block truncate type-subheadline font-medium">{title}</span>
        {subtitle === undefined ? null : (
          <span className="block truncate type-footnote text-muted-foreground">{subtitle}</span>
        )}
      </span>
    </>
  );
}

interface ShelfItemProps extends ShelfItemContentProps {
  to: string;
}

export function ShelfItem({ to, title, subtitle, artwork, kind }: ShelfItemProps) {
  const { titleFor } = useShell();
  const location = useLocation();

  return (
    <li className="w-34 shrink-0 snap-start">
      <Link
        to={to}
        state={{ backLabel: titleFor(location.pathname), title }}
        preventScrollReset
        className={cn(shelfItemClass, kind === "artist" && "text-center")}
      >
        <ShelfItemContent title={title} subtitle={subtitle} artwork={artwork} kind={kind} />
      </Link>
    </li>
  );
}

export function ShelfSkeleton({ header, round = false }: { header: string; round?: boolean }) {
  return (
    <Shelf header={header}>
      {placeholders.map((key) => (
        <li key={key} className="flex w-34 shrink-0 flex-col gap-2">
          <Skeleton className={cn("size-34", round ? "rounded-full" : "rounded-2xl")} />
          <span className={cn("px-0.5", round && "text-center")}>
            <span className="block type-subheadline">
              <Skeleton className="inline-block h-3.5 w-24 align-middle" />
            </span>
            {round ? null : (
              <span className="block type-footnote">
                <Skeleton className="inline-block h-3 w-16 align-middle" />
              </span>
            )}
          </span>
        </li>
      ))}
    </Shelf>
  );
}
