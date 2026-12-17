import { useId, useState } from "react";
import { toast } from "sonner";

import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@forthepeople/ui/components/ui/alert-dialog";
import { Button } from "@forthepeople/ui/components/ui/button";
import { Checkbox } from "@forthepeople/ui/components/ui/checkbox";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@forthepeople/ui/components/ui/dialog";
import { errorMessage } from "@forthepeople/ui/lib/errors";

import { useDeleteEvent } from "@/lib/queries/events";
import type { EditScope, Event } from "@/lib/types/api";

function DeleteScopeRadios({
  scope,
  onSelect,
}: {
  scope: EditScope;
  onSelect: (scope: EditScope) => void;
}) {
  const instanceId = useId();
  const seriesId = useId();

  return (
    <div className="flex flex-col gap-2">
      <div className="flex items-center gap-2 type-subheadline">
        <input
          id={instanceId}
          type="radio"
          name="delete-scope"
          checked={scope === "instance"}
          onChange={() => {
            onSelect("instance");
          }}
        />
        <label htmlFor={instanceId}>This event only</label>
      </div>
      <div className="flex items-center gap-2 type-subheadline">
        <input
          id={seriesId}
          type="radio"
          name="delete-scope"
          checked={scope === "series"}
          onChange={() => {
            onSelect("series");
          }}
        />
        <label htmlFor={seriesId}>All events in this series</label>
      </div>
    </div>
  );
}

export function EventDeleteDialog({
  event,
  open,
  onOpenChange,
  onDeleted,
}: {
  event: Event;
  open: boolean;
  onOpenChange: (open: boolean) => void;
  onDeleted: () => void;
}) {
  const remove = useDeleteEvent();
  const [state, setState] = useState<{ scope: EditScope; notify: boolean }>({
    scope: "instance",
    notify: true,
  });
  const notifyId = useId();

  return (
    <AlertDialog open={open} onOpenChange={onOpenChange}>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>Delete event?</AlertDialogTitle>
          <AlertDialogDescription>
            {event.summary === "" ? "This event" : event.summary} will be removed from Google
            Calendar.
          </AlertDialogDescription>
        </AlertDialogHeader>
        {event.isRecurring ? (
          <DeleteScopeRadios
            scope={state.scope}
            onSelect={(scope) => {
              setState((prev) => ({ ...prev, scope }));
            }}
          />
        ) : null}
        {event.attendees.length > 0 ? (
          <div className="flex items-center gap-2 type-subheadline">
            <Checkbox
              id={notifyId}
              checked={state.notify}
              onCheckedChange={(checked) => {
                setState((prev) => ({ ...prev, notify: checked === true }));
              }}
            />
            <label htmlFor={notifyId}>Notify guests</label>
          </div>
        ) : null}
        <AlertDialogFooter>
          <AlertDialogCancel>Cancel</AlertDialogCancel>
          <AlertDialogAction
            variant="destructive"
            disabled={remove.isPending}
            onClick={() => {
              remove.mutate(
                {
                  params: {
                    path: { eventId: event.id },
                    query: { scope: state.scope, notify: state.notify },
                  },
                },
                {
                  onSuccess: () => {
                    onOpenChange(false);
                    onDeleted();
                  },
                  onError: (error) => {
                    toast.error("Couldn’t delete event", { description: errorMessage(error) });
                  },
                },
              );
            }}
          >
            Delete
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}

export function EditScopeDialog({
  open,
  onOpenChange,
  pending,
  onChoose,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  pending: boolean;
  onChoose: (scope: EditScope) => void;
}) {
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-sm">
        <DialogHeader>
          <DialogTitle>Edit recurring event</DialogTitle>
          <DialogDescription>
            Choose whether to change just this event or the whole series.
          </DialogDescription>
        </DialogHeader>
        <div className="flex flex-col gap-2">
          <Button
            variant="secondary"
            disabled={pending}
            onClick={() => {
              onChoose("instance");
            }}
          >
            This event
          </Button>
          <Button
            variant="secondary"
            disabled={pending}
            onClick={() => {
              onChoose("series");
            }}
          >
            All events
          </Button>
        </div>
      </DialogContent>
    </Dialog>
  );
}
