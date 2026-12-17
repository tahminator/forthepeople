import { EllipsisIcon, PencilIcon, Trash2Icon } from "lucide-react";

import { Button } from "@forthepeople/ui/components/ui/button";
import { Popover, PopoverContent, PopoverTrigger } from "@forthepeople/ui/components/ui/popover";

export function EventTrailingActions({
  disabled,
  onEdit,
  onDelete,
}: {
  disabled: boolean;
  onEdit: () => void;
  onDelete: () => void;
}) {
  return (
    <div className="flex items-center rounded-full glass-sm">
      <Button
        variant="ghost"
        size="icon-lg"
        className="text-foreground"
        aria-label="Edit event"
        disabled={disabled}
        onClick={onEdit}
      >
        <PencilIcon />
      </Button>
      <Popover>
        <PopoverTrigger asChild>
          <Button variant="ghost" size="icon-lg" className="text-foreground" aria-label="More">
            <EllipsisIcon />
          </Button>
        </PopoverTrigger>
        <PopoverContent align="end" className="w-52 p-1.5">
          <Button
            variant="ghost"
            className="h-11 justify-start rounded-2xl text-destructive"
            onClick={onDelete}
          >
            <Trash2Icon />
            Delete
          </Button>
        </PopoverContent>
      </Popover>
    </div>
  );
}
