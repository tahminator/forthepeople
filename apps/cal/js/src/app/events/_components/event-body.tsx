import { QueryContent } from "@forthepeople/ui/components/query-content";
import { DetailListSkeleton } from "@forthepeople/ui/components/skeletons";

import { EventPlace } from "@/app/events/_components/event-place";
import { EventDetails } from "@/components/event-card/event-details";
import { EditScopeDialog, EventDeleteDialog } from "@/components/event-dialogs";
import { RsvpControl } from "@/components/rsvp-control";
import type { useEventDetail } from "@/lib/hooks/use-event-detail";

type EventDetail = ReturnType<typeof useEventDetail>;

export function EventBody({ detail }: { detail: EventDetail }) {
  return (
    <QueryContent
      query={detail.event}
      skeleton={<DetailListSkeleton />}
      errorTitle="Couldn’t load event"
    >
      {(loaded) => <LoadedEvent detail={detail} loaded={loaded} />}
    </QueryContent>
  );
}

function LoadedEvent({
  detail,
  loaded,
}: {
  detail: EventDetail;
  loaded: NonNullable<EventDetail["event"]["data"]>;
}) {
  return (
    <>
      <EventDetails
        event={loaded}
        calendar={
          detail.cal === undefined ? undefined : { name: detail.cal.name, color: detail.cal.color }
        }
        accountEmail={detail.account?.email}
        place={
          <EventPlace
            event={loaded}
            alerts={detail.account?.notify === true && detail.cal?.visible === true}
            onAddLocation={
              detail.canEdit
                ? () => {
                    if (loaded.isRecurring) {
                      detail.setDialog("scope");
                    } else {
                      detail.startEdit("instance");
                    }
                  }
                : undefined
            }
          />
        }
        actions={
          loaded.selfStatus !== undefined && detail.cal?.writable === true ? (
            <RsvpControl
              value={loaded.selfStatus}
              note={loaded.attendees.find((attendee) => attendee.self)?.comment ?? ""}
              disabled={detail.responding}
              onRespond={detail.onRespond}
            />
          ) : null
        }
      />
      <EventDeleteDialog
        event={loaded}
        open={detail.dialog === "delete"}
        onOpenChange={(open) => {
          detail.setDialog(open ? "delete" : "none");
        }}
        onDeleted={detail.navigateBack}
      />
      <EditScopeDialog
        open={detail.dialog === "scope"}
        onOpenChange={(open) => {
          detail.setDialog(open ? "scope" : "none");
        }}
        pending={detail.editing}
        onChoose={detail.startEdit}
      />
    </>
  );
}
