import { useState } from "react";

import { Button } from "@forthepeople/ui/components/ui/button";
import { Popover, PopoverContent, PopoverTrigger } from "@forthepeople/ui/components/ui/popover";
import { cn } from "@forthepeople/ui/lib/utils";

import { DeviceIcon } from "@/app/_components/player/device-icon";
import { DeviceList } from "@/app/_components/player/device-list";
import { usePlayer } from "@/lib/hooks/use-player";
import { useDevices } from "@/lib/queries/player";

export function DevicePicker() {
  const { device } = usePlayer();
  const [open, setOpen] = useState(false);

  useDevices(true);

  const remote = device !== null && !device.local;

  return (
    <Popover open={open} onOpenChange={setOpen}>
      <PopoverTrigger asChild>
        <Button
          variant="ghost"
          className={cn(
            "h-11 max-w-full gap-2 rounded-full px-4",
            remote ? "text-primary" : "text-muted-foreground",
          )}
          aria-label={remote ? `Playing on ${device.name}. Change device` : "Change device"}
        >
          <DeviceIcon device={device} local={!remote} className="size-5.5" />
          <span className="truncate">{remote ? device.name : "This device"}</span>
        </Button>
      </PopoverTrigger>
      <PopoverContent side="top" className="w-72 gap-0 p-1.5">
        <DeviceList
          onDone={() => {
            setOpen(false);
          }}
        />
      </PopoverContent>
    </Popover>
  );
}
