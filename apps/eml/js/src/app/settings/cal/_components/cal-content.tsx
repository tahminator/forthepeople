import { CalendarIcon } from "lucide-react";
import { toast } from "sonner";

import { ListRow, ListRowLabel, ListSection } from "@forthepeople/ui/components/list-section";
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
  AlertDialogTrigger,
} from "@forthepeople/ui/components/ui/alert-dialog";
import { Button } from "@forthepeople/ui/components/ui/button";
import { errorMessage } from "@forthepeople/ui/lib/errors";

import { useDisconnectCal } from "@/lib/queries/cal";
import type { CalStatus } from "@/lib/types/api";

const dateFormat = new Intl.DateTimeFormat(undefined, { dateStyle: "medium" });

function DisconnectButton({
  onDisconnect,
  pending,
}: {
  onDisconnect: () => void;
  pending: boolean;
}) {
  return (
    <AlertDialog>
      <AlertDialogTrigger asChild>
        <Button variant="ghost" className="text-destructive" disabled={pending}>
          Disconnect
        </Button>
      </AlertDialogTrigger>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>Disconnect cal?</AlertDialogTitle>
          <AlertDialogDescription>
            Calendar invites in mail will return to eml’s static preview cards.
          </AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel>Cancel</AlertDialogCancel>
          <AlertDialogAction variant="destructive" onClick={onDisconnect}>
            Disconnect
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}

export function CalContent({ status }: { status: CalStatus }) {
  const disconnect = useDisconnectCal();

  return (
    <ListSection
      header="Live calendar cards"
      footer="Invitations in your inbox show live status, edits, and RSVP controls from cal."
    >
      <ListRow className="justify-between gap-3 py-3">
        <div className="flex min-w-0 items-center gap-3">
          <div className="flex size-10 shrink-0 items-center justify-center rounded-2xl bg-primary/15 text-primary">
            <CalendarIcon className="size-5" />
          </div>
          <ListRowLabel
            title={status.connected ? "Connected to cal" : "Not connected"}
            subtitle={
              status.connected && status.connectedAt !== null
                ? `Connected ${dateFormat.format(new Date(status.connectedAt))}`
                : status.calUrl
            }
          />
        </div>
        {status.connected ? (
          <DisconnectButton
            pending={disconnect.isPending}
            onDisconnect={() => {
              disconnect.mutate(undefined, {
                onError: (error) => {
                  toast.error("Couldn’t disconnect", { description: errorMessage(error) });
                },
              });
            }}
          />
        ) : (
          <Button
            onClick={() => {
              globalThis.location.assign("/cal/connect/start");
            }}
          >
            Connect to cal
          </Button>
        )}
      </ListRow>
    </ListSection>
  );
}
