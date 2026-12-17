import { RefreshCwIcon } from "lucide-react";

interface PullIndicatorProps {
  distance: number;
  progress: number;
  refreshing: boolean;
  settling: boolean;
}

export function PullIndicator({ distance, progress, refreshing, settling }: PullIndicatorProps) {
  const visible = refreshing ? 1 : progress;

  return (
    <div
      aria-hidden="true"
      className="pointer-events-none fixed inset-x-0 top-[calc(env(safe-area-inset-top)+3.375rem)] z-2147483647 flex justify-center"
      style={{
        transform: `translateY(${distance / 2 - 16}px) scale(${visible})`,
        transition: settling ? "transform 280ms cubic-bezier(0.2, 0.8, 0.2, 1)" : undefined,
      }}
    >
      <span className="flex size-8 items-center justify-center rounded-full bg-card text-muted-foreground shadow-md ring-[0.5px] ring-border">
        <RefreshCwIcon
          className={refreshing ? "size-4 animate-spin" : "size-4"}
          style={refreshing ? undefined : { transform: `rotate(${Math.round(progress * 270)}deg)` }}
        />
      </span>
    </div>
  );
}
