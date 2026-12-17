import { cn } from "@forthepeople/ui/lib/utils";

const spokes = 8;

interface ActivityIndicatorProps {
  progress?: number;
  spinning?: boolean;
  className?: string;
}

export function ActivityIndicator({
  progress = 1,
  spinning = true,
  className,
}: ActivityIndicatorProps) {
  const shown = spinning ? spokes : Math.round(Math.min(1, Math.max(0, progress)) * spokes);

  return (
    <svg
      aria-hidden="true"
      viewBox="0 0 24 24"
      className={cn("size-4 shrink-0", spinning && "animate-activity-indicator", className)}
    >
      {Array.from({ length: spokes }, (_spoke, index) => (
        <line
          key={index}
          x1="12"
          y1="2.75"
          x2="12"
          y2="7.25"
          stroke="currentColor"
          strokeWidth="2.25"
          strokeLinecap="round"
          transform={`rotate(${(index * 360) / spokes} 12 12)`}
          opacity={spinning ? 1 - (((spokes - index) % spokes) * 0.7) / (spokes - 1) : 0.75}
          visibility={index < shown ? undefined : "hidden"}
        />
      ))}
    </svg>
  );
}
