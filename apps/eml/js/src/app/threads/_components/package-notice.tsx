import { TriangleAlert } from "lucide-react";

import { Button } from "@forthepeople/ui/components/ui/button";
import { Spinner } from "@forthepeople/ui/components/ui/spinner";

import type { PackageStatus } from "@/lib/types/api";

type Tracking = PackageStatus["tracking"];

interface PackageNoticeProps {
  carrierName: string;
  tracking: Tracking | undefined;
  checking: boolean;
  failed: boolean;
  onRetry: () => void;
}

const reasons: Record<Exclude<Tracking, "live">, (carrierName: string) => string> = {
  unsupported: (name) => `eml can’t check ${name} yet. Ask the developer to add support for it.`,
  not_configured: (name) => `This server has no ${name} key yet. Ask the developer to add one.`,
  no_updates: (name) => `${name} has no updates for this number yet.`,
};

function reasonFor({ carrierName, tracking, failed }: PackageNoticeProps): string | null {
  if (tracking !== undefined) {
    return tracking === "live" ? null : reasons[tracking](carrierName);
  }

  return failed ? `Couldn’t reach ${carrierName}.` : null;
}

export function PackageNotice(props: PackageNoticeProps) {
  const reason = reasonFor(props);

  if (props.checking && props.tracking === undefined) {
    return (
      <p className="flex items-center gap-2 type-footnote text-muted-foreground">
        <Spinner />
        Checking with {props.carrierName}…
      </p>
    );
  }

  if (reason === null) {
    return null;
  }

  return (
    <output className="flex items-start gap-2.5 rounded-xl bg-warning/15 p-3">
      <TriangleAlert aria-hidden="true" className="mt-0.5 size-4 shrink-0 text-warning" />
      <div className="flex min-w-0 flex-1 flex-col type-footnote">
        <span className="font-semibold">Not live, this is what the email said</span>
        <span className="text-muted-foreground">{reason}</span>
      </div>
      {props.tracking === undefined ? (
        <Button size="sm" variant="secondary" onClick={props.onRetry}>
          Retry
        </Button>
      ) : null}
    </output>
  );
}
