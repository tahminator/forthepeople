import { Check, Copy, ExternalLink, Package } from "lucide-react";
import type { CSSProperties } from "react";
import { useId } from "react";

import { Button } from "@forthepeople/ui/components/ui/button";
import { useCopy } from "@forthepeople/ui/lib/hooks/use-copy";
import { useNow } from "@forthepeople/ui/lib/hooks/use-now";

import { PackageRoute } from "@/app/threads/_components/package-route";
import { formatMessageTime } from "@/lib/list-time";
import { carriers } from "@/lib/package-carriers";
import type { CarrierId } from "@/lib/package-carriers";
import type { DetectedPackage } from "@/lib/package-detection";
import type { PackageStage } from "@/lib/package-stage";

interface Livery extends CSSProperties {
  "--package-from": string;
  "--package-to": string;
}

const liveries: Record<CarrierId, Livery> = {
  ups: { "--package-from": "#6b4423", "--package-to": "#351c15", color: "#ffffff" },
  usps: { "--package-from": "#2f6fb3", "--package-to": "#123a6b", color: "#ffffff" },
  fedex: { "--package-from": "#6d2fb0", "--package-to": "#3d1070", color: "#ffffff" },
  dhl: { "--package-from": "#ffd21f", "--package-to": "#f5b800", color: "#3a0a0c" },
  amazon: { "--package-from": "#37475a", "--package-to": "#131a22", color: "#ffffff" },
  ontrac: { "--package-from": "#1f7a8c", "--package-to": "#0f4452", color: "#ffffff" },
  post: { "--package-from": "#5f55d8", "--package-to": "#332a94", color: "#ffffff" },
};

const headlines: Record<PackageStage, string> = {
  label: "Label created",
  transit: "On its way",
  out: "Out for delivery",
  delivered: "Delivered",
  problem: "Delivery problem",
};

function NumberRow({ number }: { number: string }) {
  const clipboard = useCopy(number, "Couldn’t copy. Select the tracking number instead.");

  return (
    <div className="flex items-center gap-2">
      <div className="flex min-w-0 flex-1 flex-col">
        <span className="type-caption1 text-muted-foreground">Tracking number</span>
        <span className="font-mono type-footnote break-all select-all">{number}</span>
      </div>
      <Button
        size="icon"
        variant="secondary"
        aria-label="Copy tracking number"
        onClick={() => {
          void clipboard.copy();
        }}
      >
        {clipboard.copied ? <Check aria-hidden="true" /> : <Copy aria-hidden="true" />}
      </Button>
    </div>
  );
}

interface PackageCardProps {
  shipment: DetectedPackage;
  receivedAt: string;
}

export function PackageCard({ shipment, receivedAt }: PackageCardProps) {
  const headingId = useId();
  const now = useNow();
  const carrier = carriers[shipment.carrier];

  return (
    <section
      aria-labelledby={headingId}
      className="overflow-hidden rounded-2xl bg-card ring-1 ring-border"
    >
      <div
        style={liveries[shipment.carrier]}
        className="flex flex-col gap-3 bg-linear-to-br from-(--package-from) to-(--package-to) p-3.5"
      >
        <div className="flex items-center justify-between gap-2 type-footnote font-semibold">
          <span className="flex items-center gap-1.5">
            <Package aria-hidden="true" className="size-4" />
            {carrier.name}
          </span>
          <span className="font-normal opacity-80">As of {formatMessageTime(receivedAt, now)}</span>
        </div>
        <div className="flex flex-col">
          <h3 id={headingId} className="type-title2 font-bold">
            {headlines[shipment.stage]}
          </h3>
          {shipment.estimate === null ? null : (
            <span className="type-subheadline opacity-90">Estimated {shipment.estimate}</span>
          )}
        </div>
        <PackageRoute stage={shipment.stage} />
      </div>
      <div className="flex flex-col gap-3 p-3.5">
        <NumberRow number={shipment.number} />
        <Button asChild variant="secondary" className="w-full">
          <a href={carrier.trackingUrl(shipment.number)} target="_blank" rel="noopener noreferrer">
            Track on {carrier.siteName}
            <ExternalLink aria-hidden="true" />
          </a>
        </Button>
      </div>
    </section>
  );
}
