import { cn } from "@forthepeople/ui/lib/utils";

interface CalendarDotProps {
  color?: string | undefined;
  className?: string;
}

export function CalendarDot({ color, className }: CalendarDotProps) {
  return (
    <span
      aria-hidden="true"
      className={cn("inline-block size-2.5 shrink-0 rounded-full", className)}
      style={{
        backgroundColor: color === undefined || color === "" ? "var(--event-fallback)" : color,
      }}
    />
  );
}
