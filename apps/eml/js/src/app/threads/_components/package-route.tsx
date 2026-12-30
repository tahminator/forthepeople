import { Check, PackageCheck, Store, TriangleAlert, Truck } from "lucide-react";

import { cn } from "@forthepeople/ui/lib/utils";

import type { PackageStage } from "@/lib/package-stage";

const stops = ["Label", "Shipped", "Nearby", "Delivered"];

const positions: Record<PackageStage, number> = {
  label: 0,
  transit: 50,
  problem: 50,
  out: 200 / 3,
  pickup: 200 / 3,
  delivered: 100,
};

function stopPosition(index: number): number {
  return (index * 100) / (stops.length - 1);
}

function VehicleIcon({ stage }: { stage: PackageStage }) {
  if (stage === "delivered") {
    return <PackageCheck className="size-5" />;
  }

  if (stage === "problem") {
    return <TriangleAlert className="size-5" />;
  }

  if (stage === "pickup") {
    return <Store className="size-5" />;
  }

  return <Truck className="size-5" />;
}

function Stop({ index, reached }: { index: number; reached: boolean }) {
  return (
    <span
      style={{ left: `${stopPosition(index)}%` }}
      className={cn(
        "absolute top-1/2 flex size-3 -translate-x-1/2 -translate-y-1/2 items-center justify-center rounded-full",
        reached ? "bg-current" : "bg-current opacity-35",
      )}
    >
      {reached ? <Check className="size-2 stroke-4 text-(--package-from)" /> : null}
    </span>
  );
}

export function PackageRoute({ stage }: { stage: PackageStage }) {
  const position = positions[stage];
  const moving = stage === "transit" || stage === "out";

  return (
    <div aria-hidden="true" className="flex flex-col gap-1 pt-1">
      <div className="relative mx-7 h-10">
        <span className="absolute inset-x-0 top-1/2 h-1 -translate-y-1/2 rounded-full bg-current opacity-25" />
        <span
          style={{ width: `${position}%` }}
          className="animate-package-fill absolute top-1/2 left-0 h-1 -translate-y-1/2 rounded-full bg-current motion-reduce:animate-none"
        />
        {stops.map((stop, index) => (
          <Stop key={stop} index={index} reached={position >= stopPosition(index)} />
        ))}
        <span
          style={{ left: `${position}%` }}
          className="animate-package-ride absolute top-1/2 -translate-x-1/2 -translate-y-1/2 motion-reduce:animate-none"
        >
          {moving ? (
            <span className="absolute inset-0 animate-ping rounded-full bg-white/40 [animation-duration:2.4s] motion-reduce:hidden" />
          ) : null}
          <span className="relative flex size-10 items-center justify-center rounded-full bg-white text-black shadow-lg">
            <VehicleIcon stage={stage} />
          </span>
        </span>
      </div>
      <div className="relative mx-7 h-4">
        {stops.map((stop, index) => (
          <span
            key={stop}
            style={{ left: `${stopPosition(index)}%` }}
            className={cn(
              "absolute -translate-x-1/2 type-caption2 whitespace-nowrap",
              position >= stopPosition(index) ? "font-semibold" : "opacity-70",
            )}
          >
            {stop}
          </span>
        ))}
      </div>
    </div>
  );
}
