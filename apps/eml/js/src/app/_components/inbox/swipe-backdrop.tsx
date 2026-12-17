import {
  ArchiveIcon,
  EllipsisIcon,
  InboxIcon,
  MailIcon,
  MailOpenIcon,
  Trash2Icon,
} from "lucide-react";
import type { ReactNode } from "react";

import { cn } from "@forthepeople/ui/lib/utils";

export const swipeButtonWidth = 74;

export interface SwipeBackdropProps {
  unread: boolean;
  move: "archive" | "restore" | null;
  canTrash: boolean;
  trashLabel: string;
  onToggleRead: (() => void) | undefined;
  onMove: () => void;
  onTrash: () => void;
  onMenu: () => void;
}

const track =
  "absolute inset-y-0 flex overflow-hidden transition-[width] duration-(--swipe-duration,220ms) ease-[cubic-bezier(0.2,0.8,0.2,1)] group-data-[dragging=true]/row:transition-none";

const inner =
  "grow basis-0 justify-center transition-[flex-grow] duration-200 group-data-[full=true]/row:grow-0";

function Face({ icon, label }: { icon: ReactNode; label: string }) {
  return (
    <span className="flex w-18.5 shrink-0 flex-col items-center justify-center gap-1 [&_svg]:size-5.5">
      {icon}
      <span className="type-caption1 font-medium">{label}</span>
    </span>
  );
}

function SwipeButton({
  label,
  className,
  onClick,
  children,
}: {
  label: string;
  className: string;
  onClick: () => void;
  children: ReactNode;
}) {
  return (
    <button
      type="button"
      tabIndex={-1}
      aria-label={label}
      className={cn("flex h-full min-w-0 overflow-hidden text-white", className)}
      onClick={onClick}
    >
      {children}
    </button>
  );
}

function TrashButton({
  label,
  outermost,
  onClick,
}: {
  label: string;
  outermost: boolean;
  onClick: () => void;
}) {
  return (
    <SwipeButton
      label={label}
      className={cn("bg-destructive", outermost ? "grow basis-0 justify-start" : inner)}
      onClick={onClick}
    >
      <Face icon={<Trash2Icon />} label={label === "Move to Trash" ? "Trash" : "Delete"} />
    </SwipeButton>
  );
}

export function SwipeBackdrop({
  unread,
  move,
  canTrash,
  trashLabel,
  onToggleRead,
  onMove,
  onTrash,
  onMenu,
}: SwipeBackdropProps) {
  const restore = move === "restore";

  return (
    <div className="absolute inset-0">
      {onToggleRead === undefined ? null : (
        <div className={cn(track, "left-0 w-(--swipe-right,0px)")}>
          <SwipeButton
            label={unread ? "Mark as read" : "Mark as unread"}
            className="w-full justify-end bg-primary"
            onClick={onToggleRead}
          >
            <Face
              icon={unread ? <MailOpenIcon /> : <MailIcon />}
              label={unread ? "Read" : "Unread"}
            />
          </SwipeButton>
        </div>
      )}
      <div className={cn(track, "right-0 w-(--swipe-left,0px)")}>
        <SwipeButton label="More actions" className={cn(inner, "bg-chart-2")} onClick={onMenu}>
          <Face icon={<EllipsisIcon />} label="More" />
        </SwipeButton>
        {canTrash ? (
          <TrashButton label={trashLabel} outermost={move === null} onClick={onTrash} />
        ) : null}
        {move === null ? null : (
          <SwipeButton
            label={restore ? "Move to Inbox" : "Archive"}
            className={cn("grow basis-0 justify-start", restore ? "bg-primary" : "bg-success")}
            onClick={onMove}
          >
            <Face
              icon={restore ? <InboxIcon /> : <ArchiveIcon />}
              label={restore ? "Inbox" : "Archive"}
            />
          </SwipeButton>
        )}
      </div>
    </div>
  );
}
