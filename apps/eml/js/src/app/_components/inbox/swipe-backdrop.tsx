import { ArchiveIcon, EllipsisIcon, InboxIcon, Trash2Icon } from "lucide-react";
import type { ReactNode } from "react";

import { cn } from "@forthepeople/ui/lib/utils";

import type { SwipeDirection } from "@/lib/hooks/use-swipe-row";

export const swipeButtonWidth = 74;

interface SwipeBackdropProps {
  right: "archive" | "restore" | null;
  canTrash: boolean;
  trashLabel: string;
  onRun: (direction: SwipeDirection) => void;
  onMenu: () => void;
}

const track =
  "absolute inset-y-0 flex overflow-hidden transition-[width] duration-220 ease-[cubic-bezier(0.2,0.8,0.2,1)] group-data-[dragging=true]/row:transition-none";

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

export function SwipeBackdrop({ right, canTrash, trashLabel, onRun, onMenu }: SwipeBackdropProps) {
  const restore = right === "restore";
  const archiveLabel = restore ? "Move to Inbox" : "Archive";

  return (
    <div className="absolute inset-0">
      {right === null ? null : (
        <div className={cn(track, "left-0 w-(--swipe-right,0px)")}>
          <SwipeButton
            label={archiveLabel}
            className={cn("w-full justify-end", restore ? "bg-primary" : "bg-success")}
            onClick={() => {
              onRun("right");
            }}
          >
            <Face
              icon={restore ? <InboxIcon /> : <ArchiveIcon />}
              label={restore ? "Inbox" : "Archive"}
            />
          </SwipeButton>
        </div>
      )}
      <div className={cn(track, "right-0 w-(--swipe-left,0px)")}>
        <SwipeButton
          label="More actions"
          className="grow basis-0 justify-center bg-chart-2 transition-[flex-grow] duration-200 group-data-[full=true]/row:grow-0"
          onClick={onMenu}
        >
          <Face icon={<EllipsisIcon />} label="More" />
        </SwipeButton>
        {canTrash ? (
          <SwipeButton
            label={trashLabel}
            className="grow basis-0 justify-start bg-destructive"
            onClick={() => {
              onRun("left");
            }}
          >
            <Face
              icon={<Trash2Icon />}
              label={trashLabel === "Move to Trash" ? "Trash" : "Delete"}
            />
          </SwipeButton>
        ) : null}
      </div>
    </div>
  );
}
