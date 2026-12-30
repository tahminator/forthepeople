import {
  CheckIcon,
  LaptopIcon,
  MonitorSpeakerIcon,
  SmartphoneIcon,
  SpeakerIcon,
  TvIcon,
} from "lucide-react";

import { QueryContent } from "@forthepeople/ui/components/query-content";
import { Skeleton } from "@forthepeople/ui/components/ui/skeleton";
import { cn } from "@forthepeople/ui/lib/utils";

import { usePlayer } from "@/lib/hooks/use-player";
import type { Device } from "@/lib/player/api";
import { player } from "@/lib/player/player";
import { useDevices } from "@/lib/queries/player";

const icons: Partial<Record<string, typeof LaptopIcon>> = {
  computer: LaptopIcon,
  smartphone: SmartphoneIcon,
  speaker: SpeakerIcon,
  tablet: SmartphoneIcon,
  tv: TvIcon,
};

function DeviceButton({ device, onDone }: { device: Device; onDone: () => void }) {
  const { device: active, localDeviceId } = usePlayer();
  const { id } = device;
  const Icon = icons[device.type.toLowerCase()] ?? MonitorSpeakerIcon;
  const current = id !== null && id === active?.id;

  return (
    <button
      type="button"
      disabled={id === null || device.restricted}
      aria-pressed={current}
      className={cn(
        "flex min-h-12 items-center gap-3 rounded-xl px-3 text-left outline-none focus-visible:bg-accent active:bg-fill disabled:opacity-40",
        current && "text-primary",
      )}
      onClick={() => {
        onDone();

        if (id !== null && !current) {
          void player.transferTo(id);
        }
      }}
    >
      <Icon className="size-5 shrink-0" aria-hidden="true" />
      <span className="min-w-0 flex-1 truncate type-body">
        {id === localDeviceId ? "This device" : device.name}
      </span>
      {current ? <CheckIcon className="size-5" aria-hidden="true" /> : null}
    </button>
  );
}

export function DeviceList({ onDone }: { onDone: () => void }) {
  const devices = useDevices(true);
  const { localError } = usePlayer();

  return (
    <>
      <p className="px-3 pt-1.5 type-footnote text-muted-foreground">Play on</p>
      <QueryContent
        query={devices}
        skeleton={<Skeleton className="mx-3 my-2 h-6 w-40" />}
        errorTitle="Couldn’t load your devices"
      >
        {(found) =>
          found.length === 0 ? (
            <p className="px-3 py-2 type-subheadline">
              No devices yet. Open Spotify on another device to see it here.
            </p>
          ) : (
            found.map((device) => (
              <DeviceButton key={device.id ?? device.name} device={device} onDone={onDone} />
            ))
          )
        }
      </QueryContent>
      {localError === null ? null : (
        <p className="px-3 py-2 type-footnote text-destructive">{localError}</p>
      )}
    </>
  );
}
