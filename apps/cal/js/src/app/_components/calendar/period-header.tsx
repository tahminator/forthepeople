import { ChevronDownIcon, ChevronLeftIcon, ChevronRightIcon } from "lucide-react";

import { Button } from "@/components/ui/button";
import { accountColorClass } from "@/lib/account-colors";
import type { AccountColor } from "@/lib/types/calendar";
import { cn } from "@/lib/utils";

interface PeriodHeaderProps {
  title: string;
  scopeLabel: string;
  scopeColor?: AccountColor | undefined;
  onScopeClick?: (() => void) | undefined;
  onPrev?: (() => void) | undefined;
  onNext?: (() => void) | undefined;
}

export function PeriodHeader({
  title,
  scopeLabel,
  scopeColor,
  onScopeClick,
  onPrev,
  onNext,
}: PeriodHeaderProps) {
  return (
    <header className="order-first flex items-end justify-between gap-2 px-1">
      <button
        type="button"
        onClick={onScopeClick}
        className="group flex min-w-0 flex-col items-start text-left outline-none focus-visible:ring-4 focus-visible:ring-ring/35"
      >
        <span className="flex max-w-full items-center gap-1.5">
          <h1 className="truncate type-large-title font-bold">{title}</h1>
          <ChevronDownIcon
            aria-hidden="true"
            className="size-5 shrink-0 text-muted-foreground transition-transform group-active:translate-y-0.5"
          />
        </span>
        <span className="flex items-center gap-1.5 type-subheadline text-muted-foreground">
          {scopeColor === undefined ? null : (
            <span
              aria-hidden="true"
              className={cn("size-2 shrink-0 rounded-full", accountColorClass[scopeColor])}
            />
          )}
          <span className="truncate">{scopeLabel}</span>
        </span>
      </button>

      {onPrev === undefined && onNext === undefined ? null : (
        <div className="hidden shrink-0 items-center gap-1 pb-1 [@media(hover:hover)_and_(pointer:fine)]:flex">
          <Button
            variant="ghost"
            size="icon"
            aria-label="Previous period"
            disabled={onPrev === undefined}
            onClick={onPrev}
          >
            <ChevronLeftIcon />
          </Button>
          <Button
            variant="ghost"
            size="icon"
            aria-label="Next period"
            disabled={onNext === undefined}
            onClick={onNext}
          >
            <ChevronRightIcon />
          </Button>
        </div>
      )}
    </header>
  );
}
