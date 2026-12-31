import { cn } from "@forthepeople/ui/lib/utils";

export function SheetGrabber({ className }: { className?: string }) {
  return (
    <span
      aria-hidden="true"
      className={cn(
        "pointer-events-none absolute top-2 left-1/2 h-1.25 w-9 -translate-x-1/2 rounded-full bg-muted-foreground/40",
        className,
      )}
    />
  );
}
