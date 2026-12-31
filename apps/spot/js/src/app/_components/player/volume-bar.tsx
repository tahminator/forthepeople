import { Volume1Icon, Volume2Icon } from "lucide-react";
import { useState } from "react";

import { Slider } from "@forthepeople/ui/components/ui/slider";

import { usePlayer } from "@/lib/hooks/use-player";
import { player } from "@/lib/player/player";
import { thisDeviceHasVolume } from "@/lib/player/this-device";

function VolumeBar() {
  const { device, volume } = usePlayer();
  const [dragged, setDragged] = useState<number | null>(null);
  const shown = dragged ?? volume ?? 0;

  return (
    <div className="flex items-center gap-3 text-muted-foreground">
      <Volume1Icon className="size-5 shrink-0" aria-hidden="true" />
      <Slider
        min={0}
        max={1}
        step={0.01}
        value={[shown]}
        disabled={device?.supportsVolume !== true}
        thumbLabel="Volume"
        thumbValueText={`${String(Math.round(shown * 100))}%`}
        className="[&_[data-slot=slider-range]]:bg-muted-foreground [&_[data-slot=slider-thumb]]:size-4"
        onValueChange={([value = 0]) => {
          setDragged(value);
        }}
        onValueCommit={([value = 0]) => {
          setDragged(null);
          void player.setVolume(value);
        }}
      />
      <Volume2Icon className="size-5 shrink-0" aria-hidden="true" />
    </div>
  );
}

export function PlayerVolume() {
  return thisDeviceHasVolume ? <VolumeBar /> : null;
}

export function RemoteVolume() {
  const { device } = usePlayer();

  if (thisDeviceHasVolume || device === null || device.local) {
    return null;
  }

  return (
    <div className="px-3 py-1.5">
      <VolumeBar />
    </div>
  );
}
