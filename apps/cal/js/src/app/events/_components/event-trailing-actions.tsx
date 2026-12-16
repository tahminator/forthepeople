import { PencilIcon, Trash2Icon } from "lucide-react";

import { Button } from "@/components/ui/button";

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
    <div className="flex items-center gap-1 rounded-full glass-sm">
      <Button
        variant="ghost"
        size="icon-lg"
        aria-label="Edit event"
        disabled={disabled}
        onClick={onEdit}
      >
        <PencilIcon />
      </Button>
      <Button
        variant="ghost"
        size="icon-lg"
        aria-label="Delete event"
        className="text-destructive"
        onClick={onDelete}
      >
        <Trash2Icon />
      </Button>
    </div>
  );
}
