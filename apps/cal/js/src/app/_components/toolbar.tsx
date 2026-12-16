import { ToolbarActions } from "@/app/_components/toolbar-actions";
import { periodTitle } from "@/lib/calendar-format";
import type { CalendarView } from "@/lib/calendar-views";
import { viewDays } from "@/lib/calendar-views";
import { useFocusedDate } from "@/lib/hooks/use-focused-date";
import { useIsScrolled } from "@/lib/hooks/use-is-scrolled";
import { cn } from "@/lib/utils";

interface ToolbarProps {
  view: CalendarView | null;
  wide: boolean;
  onRefresh?: (() => void) | undefined;
  refreshing?: boolean;
}

export function Toolbar({ view, wide, onRefresh, refreshing = false }: ToolbarProps) {
  const scrolled = useIsScrolled();
  const { date, today } = useFocusedDate();
  const title = view === null ? "" : periodTitle(view, viewDays(view, date), today);

  return (
    <header
      className={cn(
        "sticky top-0 z-20 border-b border-transparent pt-[env(safe-area-inset-top)] transition-[background-color,border-color] duration-250",
        scrolled && !wide && "toolbar-uniform",
        wide && "bg-background",
      )}
    >
      <div
        className={cn(
          "mx-auto flex h-13.5 items-center justify-between gap-3 px-4",
          wide ? "max-w-5xl" : "max-w-2xl",
        )}
      >
        <span
          aria-hidden={!scrolled}
          className={cn(
            "min-w-0 truncate pl-1 type-headline font-semibold transition-[opacity,transform] duration-200 motion-reduce:transition-none",
            scrolled && title !== "" ? "translate-y-0 opacity-100" : "translate-y-1 opacity-0",
          )}
        >
          {title}
        </span>
        <ToolbarActions refreshing={refreshing} onRefresh={onRefresh} />
      </div>
    </header>
  );
}
