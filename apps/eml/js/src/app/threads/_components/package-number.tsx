import { Check, Copy, ExternalLink } from "lucide-react";

import { Button } from "@forthepeople/ui/components/ui/button";
import { useCopy } from "@forthepeople/ui/lib/hooks/use-copy";

import type { Carrier } from "@/lib/package-carriers";

export function PackageNumber({ carrier, number }: { carrier: Carrier; number: string }) {
  const clipboard = useCopy(number, "Couldn’t copy. Select the tracking number instead.");

  return (
    <>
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
      <Button asChild variant="secondary" className="w-full">
        <a href={carrier.trackingUrl(number)} target="_blank" rel="noopener noreferrer">
          Track on {carrier.siteName}
          <ExternalLink aria-hidden="true" />
        </a>
      </Button>
    </>
  );
}
