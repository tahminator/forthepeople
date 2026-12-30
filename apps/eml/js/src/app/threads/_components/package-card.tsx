import { useId } from "react";

import { useNow } from "@forthepeople/ui/lib/hooks/use-now";

import { PackageEvents } from "@/app/threads/_components/package-events";
import { PackageHeader } from "@/app/threads/_components/package-header";
import { PackageNotice } from "@/app/threads/_components/package-notice";
import { PackageNumber } from "@/app/threads/_components/package-number";
import { carriers } from "@/lib/package-carriers";
import type { DetectedPackage } from "@/lib/package-detection";
import { shownStatus } from "@/lib/package-status";
import { usePackageStatus } from "@/lib/queries/packages";

interface PackageCardProps {
  shipment: DetectedPackage;
  receivedAt: string;
}

export function PackageCard({ shipment, receivedAt }: PackageCardProps) {
  const headingId = useId();
  const now = useNow();
  const query = usePackageStatus(shipment.carrier, shipment.number);
  const carrier = carriers[shipment.carrier];

  return (
    <section
      aria-labelledby={headingId}
      className="overflow-hidden rounded-2xl bg-card ring-1 ring-border"
    >
      <PackageHeader
        carrier={shipment.carrier}
        status={shownStatus(shipment, receivedAt, query.data)}
        headingId={headingId}
        now={now}
      />
      <div className="flex flex-col gap-3 p-3.5">
        <PackageNotice
          carrierName={carrier.name}
          tracking={query.data?.tracking}
          checking={query.isFetching}
          failed={query.isError}
          onRetry={() => {
            void query.refetch();
          }}
        />
        <PackageEvents events={query.data?.events ?? []} now={now} />
        <PackageNumber carrier={carrier} number={shipment.number} />
      </div>
    </section>
  );
}
