import { ArchiveIcon, MailIcon, StarIcon, Trash2Icon } from "lucide-react";
import { useState } from "react";

import { Button } from "@forthepeople/ui/components/ui/button";
import { cn } from "@forthepeople/ui/lib/utils";

import { ConfirmTrashDialog } from "@/components/confirm-trash-dialog";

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
  const [confirming, setConfirming] = useState(false);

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
        onClick={() => {
          setConfirming(true);
        }}
      >
        <Trash2Icon />
      </Button>
      <ConfirmTrashDialog
        open={confirming}
        onCancel={() => {
          setConfirming(false);
        }}
        onConfirm={onTrash}
      />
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
