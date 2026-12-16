import { RefreshCwIcon } from "lucide-react";

interface PullIndicatorProps {
  progress: number;
  refreshing: boolean;
}

export function PullIndicator({ progress, refreshing }: PullIndicatorProps) {
  return (
    <div
      aria-hidden="true"
      className="pointer-events-none absolute inset-x-0 bottom-full flex h-12 items-center justify-center"
      style={{ opacity: refreshing ? 1 : progress }}
    >
      <span className="flex size-8 items-center justify-center rounded-full glass-sm text-muted-foreground">
        <RefreshCwIcon
          className={refreshing ? "size-4 animate-spin" : "size-4"}
          style={refreshing ? undefined : { transform: `rotate(${Math.round(progress * 270)}deg)` }}
        />
      </span>
    </div>
  );
}
