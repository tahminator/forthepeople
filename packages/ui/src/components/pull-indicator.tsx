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
      className="pointer-events-none fixed inset-x-0 top-[calc(env(safe-area-inset-top)+3.375rem)] -z-1 flex justify-center"
      style={{
        opacity: visible,
        transform: `translateY(${distance / 2 - 16}px) scale(${0.6 + 0.4 * visible})`,
        transition: settling
          ? "transform 280ms cubic-bezier(0.2, 0.8, 0.2, 1), opacity 200ms"
          : undefined,
      }}
    >
      <span className="flex size-8 items-center justify-center rounded-full bg-card text-muted-foreground shadow-sm">
        <RefreshCwIcon
          className={refreshing ? "size-4 animate-spin" : "size-4"}
          style={refreshing ? undefined : { transform: `rotate(${Math.round(progress * 270)}deg)` }}
        />
      </span>
    </div>
  );
}
