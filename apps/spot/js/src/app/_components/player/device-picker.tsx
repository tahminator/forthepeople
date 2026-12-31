import { MonitorSpeakerIcon } from "lucide-react";
import { useState } from "react";

import { Button } from "@forthepeople/ui/components/ui/button";
import { Popover, PopoverContent, PopoverTrigger } from "@forthepeople/ui/components/ui/popover";
import { cn } from "@forthepeople/ui/lib/utils";

import { DeviceList } from "@/app/_components/player/device-list";
import { usePlayer } from "@/lib/hooks/use-player";

export function DevicePicker() {
  const { device } = usePlayer();
  const [open, setOpen] = useState(false);
  const remote = device !== null && !device.local;

  return (
    <Popover open={open} onOpenChange={setOpen}>
      <PopoverTrigger asChild>
        <Button
          variant="ghost"
          className={cn(
            "h-11 min-w-11 gap-2 rounded-full px-3",
            remote ? "text-primary" : "text-muted-foreground",
          )}
          aria-label={remote ? `Playing on ${device.name}. Change device` : "Change device"}
        >
          <MonitorSpeakerIcon className="size-5.5" />
          {remote ? <span className="max-w-40 truncate">{device.name}</span> : null}
        </Button>
      </PopoverTrigger>
      <PopoverContent align="start" side="top" className="w-72 gap-0 p-1.5">
        <DeviceList
          onDone={() => {
            setOpen(false);
          }}
        />
      </PopoverContent>
    </Popover>
  );
}
