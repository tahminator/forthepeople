import { CheckIcon } from "lucide-react";

import { cn } from "@forthepeople/ui/lib/utils";

import { DeviceIcon } from "@/app/_components/player/device-icon";
import { usePlayer } from "@/lib/hooks/use-player";
import type { Device } from "@/lib/player/api";
import { player } from "@/lib/player/player";

export function DeviceButton({ device, onDone }: { device: Device; onDone: () => void }) {
  const { device: active, localDeviceId } = usePlayer();
  const { id } = device;
  const local = id === localDeviceId;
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
          void player.transferTo({ ...device, id, local });
        }
      }}
    >
      <DeviceIcon device={device} local={local} className="size-5 shrink-0" />
      <span className="min-w-0 flex-1 truncate type-body">
        {local ? "This device" : device.name}
      </span>
      {current ? <CheckIcon className="size-5" aria-hidden="true" /> : null}
    </button>
  );
}
