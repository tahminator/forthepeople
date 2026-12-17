import { ArchiveIcon, EllipsisIcon, InboxIcon, Trash2Icon } from "lucide-react";

import { cn } from "@forthepeople/ui/lib/utils";

import type { SwipeDirection } from "@/lib/hooks/use-swipe-row";

export const swipeButtonWidth = 88;

interface SwipeBackdropProps {
  right: "archive" | "restore" | null;
  canTrash: boolean;
  trashLabel: string;
  onRun: (direction: SwipeDirection) => void;
  onMenu: () => void;
}

const buttonClass = "invisible flex w-22 shrink-0 items-center justify-center";

export function SwipeBackdrop({ right, canTrash, trashLabel, onRun, onMenu }: SwipeBackdropProps) {
  return (
    <div
      className={cn(
        "absolute inset-0 flex items-stretch justify-between text-white",
        right === "restore"
          ? "group-data-[swipe=right]/row:bg-primary"
          : "group-data-[swipe=right]/row:bg-success",
        canTrash
          ? "group-data-[swipe=left]/row:bg-destructive"
          : "group-data-[swipe=left]/row:bg-chart-2",
      )}
    >
      {right === null ? (
        <span />
      ) : (
        <button
          type="button"
          tabIndex={-1}
          aria-label={right === "restore" ? "Move to Inbox" : "Archive"}
          className={cn(buttonClass, "group-data-[swipe=right]/row:visible")}
          onClick={() => {
            onRun("right");
          }}
        >
          {right === "restore" ? (
            <InboxIcon className="size-5" />
          ) : (
            <ArchiveIcon className="size-5" />
          )}
        </button>
      )}
      <span className="flex">
        <button
          type="button"
          tabIndex={-1}
          aria-label="More actions"
          className={cn(buttonClass, "bg-chart-2 group-data-[swipe=left]/row:visible")}
          onClick={onMenu}
        >
          <EllipsisIcon className="size-5" />
        </button>
        {canTrash ? (
          <button
            type="button"
            tabIndex={-1}
            aria-label={trashLabel}
            className={cn(buttonClass, "group-data-[swipe=left]/row:visible")}
            onClick={() => {
              onRun("left");
            }}
          >
            <Trash2Icon className="size-5" />
          </button>
        ) : null}
      </span>
    </div>
  );
}
