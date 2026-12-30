import { Package } from "lucide-react";
import type { CSSProperties } from "react";

import { formatAge } from "@forthepeople/ui/lib/format";

import { PackageRoute } from "@/app/threads/_components/package-route";
import { formatMessageTime } from "@/lib/list-time";
import { carriers } from "@/lib/package-carriers";
import type { CarrierId } from "@/lib/package-carriers";
import type { PackageStage } from "@/lib/package-stage";
import type { ShownStatus } from "@/lib/package-status";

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
  pickup: "Ready for pickup",
  delivered: "Delivered",
  problem: "Delivery problem",
};

interface PackageHeaderProps {
  carrier: CarrierId;
  status: ShownStatus;
  headingId: string;
  now: number;
}

export function PackageHeader({ carrier, status, headingId, now }: PackageHeaderProps) {
  return (
    <div
      style={liveries[carrier]}
      className="flex flex-col gap-3 bg-linear-to-br from-(--package-from) to-(--package-to) p-3.5"
    >
      <div className="flex items-center justify-between gap-2 type-footnote font-semibold">
        <span className="flex items-center gap-1.5">
          <Package aria-hidden="true" className="size-4" />
          {carriers[carrier].name}
        </span>
        <span className="font-normal opacity-80">
          {status.live
            ? `Updated ${formatAge(status.asOf, now)} ago`
            : `As of ${formatMessageTime(status.asOf, now)}`}
        </span>
      </div>
      <div className="flex flex-col">
        <h3 id={headingId} className="type-title2 font-bold">
          {headlines[status.stage]}
        </h3>
        {status.estimate === null ? null : (
          <span className="type-subheadline opacity-90">Estimated {status.estimate}</span>
        )}
      </div>
      <PackageRoute stage={status.stage} />
    </div>
  );
}
