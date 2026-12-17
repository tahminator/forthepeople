import {
  CheckIcon,
  CircleCheckIcon,
  CircleHelpIcon,
  CircleXIcon,
  CopyIcon,
  LinkIcon,
  PencilIcon,
  SquareArrowOutUpRightIcon,
  Trash2Icon,
  VideoIcon,
} from "lucide-react";
import type { ReactNode } from "react";

import {
  ContextMenu,
  ContextMenuContent,
  ContextMenuItem,
  ContextMenuSeparator,
  ContextMenuSub,
  ContextMenuSubContent,
  ContextMenuSubTrigger,
  ContextMenuTrigger,
} from "@forthepeople/ui/components/ui/context-menu";

import { EventDeleteDialog } from "@/components/event-dialogs";
import { useEventContextActions } from "@/lib/hooks/use-event-context-actions";
import type { Event, RsvpStatus } from "@/lib/types/calendar";

type Actions = ReturnType<typeof useEventContextActions>;

const rsvpOptions: { status: RsvpStatus; label: string; icon: ReactNode }[] = [
  { status: "accepted", label: "Going", icon: <CircleCheckIcon /> },
  { status: "tentative", label: "Maybe", icon: <CircleHelpIcon /> },
  { status: "declined", label: "Not going", icon: <CircleXIcon /> },
];

function EditItems({ recurring, actions }: { recurring: boolean; actions: Actions }) {
  if (!recurring) {
    return (
      <ContextMenuItem
        onSelect={() => {
          actions.edit("instance");
        }}
      >
        <PencilIcon />
        Edit
      </ContextMenuItem>
    );
  }

  return (
    <ContextMenuSub>
      <ContextMenuSubTrigger>
        <PencilIcon />
        Edit
      </ContextMenuSubTrigger>
      <ContextMenuSubContent>
        <ContextMenuItem
          onSelect={() => {
            actions.edit("instance");
          }}
        >
          This event
        </ContextMenuItem>
        <ContextMenuItem
          onSelect={() => {
            actions.edit("series");
          }}
        >
          All events
        </ContextMenuItem>
      </ContextMenuSubContent>
    </ContextMenuSub>
  );
}

function RsvpItems({ actions }: { actions: Actions }) {
  return (
    <>
      <ContextMenuSeparator />
      {rsvpOptions.map((option) => (
        <ContextMenuItem
          key={option.status}
          onSelect={() => {
            actions.rsvp(option.status);
          }}
        >
          {option.icon}
          {option.label}
          {actions.selfStatus === option.status ? (
            <CheckIcon aria-label="Current answer" className="ml-auto text-muted-foreground" />
          ) : null}
        </ContextMenuItem>
      ))}
    </>
  );
}

function ShareItems({ actions }: { actions: Actions }) {
  return (
    <>
      <ContextMenuSeparator />
      <ContextMenuItem onSelect={actions.copyDetails}>
        <CopyIcon />
        Copy details
      </ContextMenuItem>
      {actions.hasLink ? (
        <ContextMenuItem onSelect={actions.copyLink}>
          <LinkIcon />
          Copy link
        </ContextMenuItem>
      ) : null}
    </>
  );
}

export function EventContextMenu({
  event,
  onOpen,
  children,
}: {
  event: Event;
  onOpen: () => void;
  children: ReactNode;
}) {
  const actions = useEventContextActions(event, onOpen);

  return (
    <>
      <ContextMenu>
        <ContextMenuTrigger asChild mouseOnly>
          {children}
        </ContextMenuTrigger>
        <ContextMenuContent>
          <ContextMenuItem onSelect={actions.open}>
            <SquareArrowOutUpRightIcon />
            Open
          </ContextMenuItem>
          {actions.canEdit ? <EditItems recurring={event.isRecurring} actions={actions} /> : null}
          {actions.hasCall ? (
            <ContextMenuItem onSelect={actions.joinCall}>
              <VideoIcon />
              Join call
            </ContextMenuItem>
          ) : null}
          {actions.canRespond ? <RsvpItems actions={actions} /> : null}
          <ShareItems actions={actions} />
          {actions.canEdit ? (
            <>
              <ContextMenuSeparator />
              <ContextMenuItem variant="destructive" onSelect={actions.remove}>
                <Trash2Icon />
                Delete
              </ContextMenuItem>
            </>
          ) : null}
        </ContextMenuContent>
      </ContextMenu>
      {actions.deleting ? (
        <EventDeleteDialog
          event={event}
          open
          onOpenChange={actions.setDeleting}
          onDeleted={() => {
            actions.setDeleting(false);
          }}
        />
      ) : null}
    </>
  );
}
