import { QueryContent } from "@forthepeople/ui/components/query-content";
import { Skeleton } from "@forthepeople/ui/components/ui/skeleton";
import { cn } from "@forthepeople/ui/lib/utils";

import { DeviceButton } from "@/app/_components/player/device-button";
import { RemoteVolume } from "@/app/_components/player/volume-bar";
import { usePlayer } from "@/lib/hooks/use-player";
import type { Device } from "@/lib/player/api";
import { useDevices } from "@/lib/queries/player";

function thisDeviceFirst(devices: Device[], localDeviceId: string | null): Device[] {
  return devices.toSorted(
    (left, right) => Number(right.id === localDeviceId) - Number(left.id === localDeviceId),
  );
}

function DevicesSkeleton() {
  return ["w-28", "w-40"].map((width) => (
    <div key={width} className="flex min-h-12 items-center px-3">
      <Skeleton className={cn("h-5", width)} />
    </div>
  ));
}

export function DeviceList({ onDone }: { onDone: () => void }) {
  const devices = useDevices(true);
  const { localError, localDeviceId } = usePlayer();

  return (
    <>
      <p className="px-3 pt-1.5 type-footnote text-muted-foreground">Play on</p>
      <QueryContent
        query={devices}
        skeleton={<DevicesSkeleton />}
        errorTitle="Couldn’t load your devices"
      >
        {(found) =>
          found.length === 0 ? (
            <p className="px-3 py-2 type-subheadline">
              No devices yet. Open Spotify on another device to see it here.
            </p>
          ) : (
            thisDeviceFirst(found, localDeviceId).map((device) => (
              <DeviceButton key={device.id ?? device.name} device={device} onDone={onDone} />
            ))
          )
        }
      </QueryContent>
      <RemoteVolume />
      {localError === null ? null : (
        <p className="px-3 py-2 type-footnote text-destructive">{localError}</p>
      )}
    </>
  );
}
