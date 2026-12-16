import { useParams } from "react-router";

import { EventBody } from "@/app/events/_components/event-body";
import { EventTrailingActions } from "@/app/events/_components/event-trailing-actions";
import { DetailPanel } from "@/components/detail-panel";
import { useBackLabel } from "@/lib/hooks/use-back-label";
import { useEventDetail } from "@/lib/hooks/use-event-detail";

export function EventPage() {
  const { eventId = "" } = useParams();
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
    <DetailPanel backLabel={backLabel} backTo="/" trailing={trailing} dismiss="close">
      <EventBody detail={detail} />
    </DetailPanel>
  );
}
