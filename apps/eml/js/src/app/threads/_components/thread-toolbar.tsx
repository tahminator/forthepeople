import { ArchiveIcon, MailIcon, StarIcon, Trash2Icon } from "lucide-react";

import { Button } from "@/components/ui/button";
import { cn } from "@/lib/utils";

interface ThreadToolbarProps {
  starred: boolean;
  onStar: () => void;
  onArchive: () => void;
  onTrash: () => void;
  onMarkUnread: () => void;
}

export function ThreadToolbar({
  starred,
  onStar,
  onArchive,
  onTrash,
  onMarkUnread,
}: ThreadToolbarProps) {
  return (
    <div className="flex items-center rounded-full glass-sm">
      <Button
        variant="ghost"
        size="icon-lg"
        className="text-foreground"
        aria-label={starred ? "Remove star" : "Star"}
        aria-pressed={starred}
        onClick={onStar}
      >
        <StarIcon className={cn(starred ? "fill-warning text-warning" : null)} />
      </Button>
      <Button
        variant="ghost"
        size="icon-lg"
        className="text-foreground"
        aria-label="Archive"
        onClick={onArchive}
      >
        <ArchiveIcon />
      </Button>
      <Button
        variant="ghost"
        size="icon-lg"
        className="text-foreground"
        aria-label="Move to Trash"
        onClick={onTrash}
      >
        <Trash2Icon />
      </Button>
      <Button
        variant="ghost"
        size="icon-lg"
        className="text-foreground"
        aria-label="Mark as unread"
        onClick={onMarkUnread}
      >
        <MailIcon />
      </Button>
    </div>
  );
}
