import type { DetectedPackage } from "@/lib/package-detection";
import type { PackageStage } from "@/lib/package-stage";
import type { PackageStatus } from "@/lib/types/api";

export interface ShownStatus {
  stage: PackageStage;
  estimate: string | null;
  asOf: string;
  live: boolean;
}

function estimatedDay(day: string): string {
  const formatter = new Intl.DateTimeFormat(undefined, {
    weekday: "short",
    month: "short",
    day: "numeric",
  });

  return formatter.format(new Date(`${day}T00:00:00`));
}

export function shownStatus(
  shipment: DetectedPackage,
  receivedAt: string,
  status: PackageStatus | undefined,
): ShownStatus {
  if (status === undefined || status.stage === null || status.checkedAt === null) {
    return { stage: shipment.stage, estimate: shipment.estimate, asOf: receivedAt, live: false };
  }

  return {
    stage: status.stage,
    estimate:
      status.stage === "delivered" || status.estimatedOn === null
        ? null
        : estimatedDay(status.estimatedOn),
    asOf: status.checkedAt,
    live: true,
  };
}
