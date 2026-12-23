import { useRef } from "react";
import type { ReactNode } from "react";

import { formatHour } from "@/lib/calendar-format";
import { usePinchZoom } from "@/lib/hooks/use-pinch-zoom";

function HourGutter({ hours }: { hours: readonly Date[] }) {
  return (
    <div className="relative w-14 shrink-0 select-none">
      {hours.map((hour, index) =>
        index === 0 ? null : (
          <span
            key={hour.getTime()}
            className="absolute right-2 -translate-y-1/2 type-caption1 whitespace-nowrap text-muted-foreground tabular-nums"
            style={{ top: `calc(var(--hour-height) * ${index})` }}
          >
            {formatHour(hour)}
          </span>
        ),
      )}
    </div>
  );
}

export function ZoomableHours({
  hours,
  children,
}: {
  hours: readonly Date[];
  children: ReactNode;
}) {
  const ref = useRef<HTMLDivElement>(null);

  usePinchZoom(ref);

  return (
    <div ref={ref} className="flex">
      <HourGutter hours={hours} />
      {children}
    </div>
  );
}
