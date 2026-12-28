import { useParams } from "react-router";

import { DetailPanel } from "@forthepeople/ui/components/detail-panel";
import { useBackLabel } from "@forthepeople/ui/lib/hooks/use-back-label";

import { EventBody } from "@/app/events/_components/event-body";
import { EventTrailingActions } from "@/app/events/_components/event-trailing-actions";
import { useEventDetail } from "@/lib/hooks/use-event-detail";

function EventView({ eventId }: { eventId: string }) {
  const backLabel = useBackLabel("Back");
  const detail = useEventDetail(eventId);

  const trailing = detail.canEdit ? (
    <EventTrailingActions
      disabled={detail.editing}
      onEdit={() => {
        if (detail.event.data?.isRecurring === true) {
          detail.setDialog("scope");
        } else {
          detail.startEdit("instance");
        }
      }}
      onDelete={() => {
        detail.setDialog("delete");
      }}
    />
  ) : null;

  return (
    <DetailPanel backLabel={backLabel} backTo="/" trailing={trailing} motion="zoom">
      <EventBody detail={detail} />
    </DetailPanel>
  );
}

export function EventPage() {
  const { eventId = "" } = useParams();

  return <EventView key={eventId} eventId={eventId} />;
}
