import { CheckIcon, CopyIcon, MapIcon, MapPinIcon, NavigationIcon } from "lucide-react";

import { Button } from "@forthepeople/ui/components/ui/button";
import { useCopy } from "@forthepeople/ui/lib/hooks/use-copy";

import { EventDetailRow } from "@/components/event-card/event-detail-rows";
import { MapsButton } from "@/components/maps-button";
import { useMapsApp } from "@/lib/hooks/use-maps-app";
import { directionsHref, mapsAppLabels, placeHref } from "@/lib/maps";
import { placeParts } from "@/lib/travel-format";
import type { TravelMode } from "@/lib/types/api";

function CopyAddressButton({ location }: { location: string }) {
  const { copied, copy } = useCopy(location, "Couldn’t copy the address");

  return (
    <Button
      variant="ghost"
      size="icon"
      className="-my-1 text-muted-foreground"
      aria-label={copied ? "Address copied" : "Copy address"}
      onClick={() => {
        void copy();
      }}
    >
      {copied ? <CheckIcon /> : <CopyIcon />}
    </Button>
  );
}

export function PlaceRow({
  location,
  home,
  mode,
  withDirections,
}: {
  location: string;
  home: string;
  mode: TravelMode;
  withDirections: boolean;
}) {
  const app = useMapsApp();
  const { name, detail } = placeParts(location);

  return (
    <EventDetailRow icon={<MapPinIcon aria-hidden="true" />}>
      <div className="flex items-start gap-2">
        <div className="flex min-w-0 flex-1 flex-col select-text">
          <span className="type-body break-words">{name}</span>
          {detail === "" ? null : (
            <span className="type-footnote break-words text-muted-foreground">{detail}</span>
          )}
        </div>
        <CopyAddressButton location={location} />
      </div>
      <div className="mt-2.5 flex flex-wrap gap-2">
        {withDirections ? (
          <MapsButton
            className="rounded-full type-subheadline"
            href={(choice) => directionsHref(choice, { origin: home, destination: location, mode })}
          >
            <NavigationIcon aria-hidden="true" />
            Directions
          </MapsButton>
        ) : null}
        <MapsButton
          variant="secondary"
          className="rounded-full type-subheadline"
          href={(choice) => placeHref(choice, location)}
        >
          <MapIcon aria-hidden="true" />
          {app === null ? "Maps" : mapsAppLabels[app]}
        </MapsButton>
      </div>
    </EventDetailRow>
  );
}
