import { CircleHelpIcon } from "lucide-react";

import { Button } from "@forthepeople/ui/components/ui/button";
import { Popover, PopoverContent, PopoverTrigger } from "@forthepeople/ui/components/ui/popover";

export function TaskTimeHelp() {
  return (
    <Popover>
      <PopoverTrigger asChild>
        <Button
          variant="ghost"
          size="icon-sm"
          aria-label="About task times"
          className="text-muted-foreground"
        >
          <CircleHelpIcon />
        </Button>
      </PopoverTrigger>
      <PopoverContent align="end" collisionPadding={16} className="w-64">
        Google Tasks only keeps a task’s date. The time is saved in cal, so you won’t see it in
        Google’s apps.
      </PopoverContent>
    </Popover>
  );
}
