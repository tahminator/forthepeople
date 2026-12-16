import { EditScopeDialog, EventDeleteDialog } from "@/app/events/_components/event-dialogs";
import { ErrorState } from "@/components/error-state";
import { EventCard } from "@/components/event-card/event-card";
import { RsvpControl } from "@/components/rsvp-control";
import { DetailListSkeleton } from "@/components/skeletons";
import type { useEventDetail } from "@/lib/hooks/use-event-detail";

export function EventBody({ detail }: { detail: ReturnType<typeof useEventDetail> }) {
  if (detail.event.isPending) {
    return <DetailListSkeleton />;
  }

  if (detail.event.isError) {
    return (
      <ErrorState
        title="Couldn’t load event"
        error={detail.event.error}
        onRetry={detail.event.refetch}
      />
    );
  }

  const loaded = detail.event.data;

  return (
    <>
      <EventCard
        event={loaded}
        calendar={
          detail.cal === undefined ? undefined : { name: detail.cal.name, color: detail.cal.color }
        }
        accountEmail={detail.account?.email}
        showExternalLink
        actions={
          loaded.selfStatus !== undefined && detail.cal?.writable === true ? (
            <RsvpControl
              value={loaded.selfStatus}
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
