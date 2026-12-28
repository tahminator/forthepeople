import { CheckIcon, CopyIcon, MapIcon, MapPinIcon, NavigationIcon } from "lucide-react";

import { Button } from "@forthepeople/ui/components/ui/button";
import { useCopy } from "@forthepeople/ui/lib/hooks/use-copy";

import { EventDetailRow } from "@/components/event-card/event-detail-rows";
import { MapsSplitButton } from "@/components/maps-split-button";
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
      <div className="mt-2.5 flex flex-wrap gap-x-1.5 gap-y-2">
        {withDirections ? (
          <MapsSplitButton
            label="Directions"
            menuLabel="Choose an app for directions"
            href={(choice) => directionsHref(choice, { origin: home, destination: location, mode })}
          >
            <NavigationIcon aria-hidden="true" />
            Directions
          </MapsSplitButton>
        ) : null}
        <MapsSplitButton
          variant="secondary"
          label={app === null ? "Open in Maps" : `Open in ${mapsAppLabels[app]}`}
          menuLabel="Choose an app to open the place"
          href={(choice) => placeHref(choice, location)}
        >
          <MapIcon aria-hidden="true" />
          Maps
        </MapsSplitButton>
      </div>
    </EventDetailRow>
  );
}
