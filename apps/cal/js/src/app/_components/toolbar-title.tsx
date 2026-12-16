import { ChevronDownIcon, ChevronLeftIcon, ChevronRightIcon, MenuIcon } from "lucide-react";

import { pointerFine } from "@/app/_components/toolbar-actions";
import { Button } from "@/components/ui/button";
import { toolbarTitle } from "@/lib/calendar-format";
import { cn } from "@/lib/utils";

interface ToolbarTitleProps {
  date: Date;
  today: Date;
  expanded: boolean;
  onToggle: () => void;
  onMenu: () => void;
  onStep?: ((direction: number) => void) | undefined;
}

export function ToolbarTitle({
  date,
  today,
  expanded,
  onToggle,
  onMenu,
  onStep,
}: ToolbarTitleProps) {
  const title = toolbarTitle(date, today);

  return (
    <>
      <Button
        variant="ghost"
        size="icon-lg"
        className="shrink-0 rounded-full glass-sm text-foreground"
        aria-label="Menu"
        onClick={onMenu}
      >
        <MenuIcon />
      </Button>
      <button
        type="button"
        aria-expanded={expanded}
        aria-label={`${title}, choose date`}
        onClick={onToggle}
        className="flex min-w-0 items-center gap-1 rounded-full px-2 py-1 outline-none focus-visible:ring-4 focus-visible:ring-ring/35"
      >
        <span className="truncate type-title2 font-semibold">{title}</span>
        <ChevronDownIcon
          aria-hidden="true"
          className={cn(
            "size-5 shrink-0 text-muted-foreground transition-transform duration-200",
            expanded && "rotate-180",
          )}
        />
      </button>
      <div className="flex-1" />
      {onStep === undefined ? null : (
        <div className={cn("hidden shrink-0 items-center", pointerFine)}>
          <Button
            variant="ghost"
            size="icon"
            aria-label="Previous period"
            onClick={() => {
              onStep(-1);
            }}
          >
            <ChevronLeftIcon />
          </Button>
          <Button
            variant="ghost"
            size="icon"
            aria-label="Next period"
            onClick={() => {
              onStep(1);
            }}
          >
            <ChevronRightIcon />
          </Button>
        </div>
      )}
    </>
  );
}
