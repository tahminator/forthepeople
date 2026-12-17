import { useState } from "react";

import {
  AlertDialog,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@forthepeople/ui/components/ui/alert-dialog";
import { Button } from "@forthepeople/ui/components/ui/button";
import { Label } from "@forthepeople/ui/components/ui/label";
import { Switch } from "@forthepeople/ui/components/ui/switch";

import { slotWhenLabel } from "@/lib/calendar-format";
import type { PendingMove } from "@/lib/hooks/use-reschedule";

interface RescheduleDialogProps {
  move: PendingMove;
  onCancel: () => void;
  onConfirm: (sendUpdates: boolean) => void;
}

export function RescheduleDialog({ move, onCancel, onConfirm }: RescheduleDialogProps) {
  const hasGuests = move.event.attendees.length > 0;
  const [notify, setNotify] = useState(hasGuests);
  const title = move.event.summary === "" ? "this event" : `“${move.event.summary}”`;

  return (
    <AlertDialog
      open
      onOpenChange={(open) => {
        if (!open) {
          onCancel();
        }
      }}
    >
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>Move {title}?</AlertDialogTitle>
          <AlertDialogDescription>
            {slotWhenLabel(move.start, move.end)}
            {move.event.isRecurring ? ". Only this occurrence moves." : null}
          </AlertDialogDescription>
        </AlertDialogHeader>
        {hasGuests ? (
          <div className="flex items-center justify-between gap-3 rounded-xl bg-muted/60 px-4 py-3">
            <Label htmlFor="reschedule-notify" className="text-sm font-normal">
              Email guests about the change
            </Label>
            <Switch id="reschedule-notify" checked={notify} onCheckedChange={setNotify} />
          </div>
        ) : null}
        <AlertDialogFooter>
          <AlertDialogCancel>Cancel</AlertDialogCancel>
          <Button
            onClick={() => {
              onConfirm(notify);
            }}
          >
            Move
          </Button>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}
