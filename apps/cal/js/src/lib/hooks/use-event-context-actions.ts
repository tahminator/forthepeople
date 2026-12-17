import { useState } from "react";
import { useNavigate } from "react-router";
import { toast } from "sonner";

import { errorMessage } from "@forthepeople/ui/lib/errors";

import { copyToClipboard, eventDetails, openExternal } from "@/lib/event-share";
import { eventKind, isSelfOrganizer } from "@/lib/event-status";
import { useCalendars } from "@/lib/queries/calendars";
import { useCreateDraft } from "@/lib/queries/drafts";
import { isPendingEvent, useRespondToEvent } from "@/lib/queries/events";
import type { EditScope, Event, RsvpStatus } from "@/lib/types/calendar";

export function useEventContextActions(event: Event, onOpen: () => void) {
  const navigate = useNavigate();
  const calendars = useCalendars();
  const createDraft = useCreateDraft();
  const respond = useRespondToEvent();
  const [deleting, setDeleting] = useState(false);

  const stored = event.id !== "" && !isPendingEvent(event);
  const calendar = calendars.data?.items.find((item) => item.id === event.calendarId);
  const kind = eventKind(event);
  const canEdit = stored && calendar?.writable === true && kind !== "cancelled";
  const canRespond =
    stored &&
    kind !== "cancelled" &&
    event.attendees.some((attendee) => attendee.self) &&
    !isSelfOrganizer(event);
  const link = stored
    ? new URL(`/events/${event.id}`, globalThis.location.origin).toString()
    : event.htmlLink;

  const edit = (scope: EditScope) => {
    createDraft.mutate(
      { body: { mode: "edit", eventId: event.id, scope } },
      {
        onSuccess: (draft) => {
          void navigate(`/compose/${draft.id}`, { state: { backLabel: "Back" } });
        },
        onError: (error) => {
          toast.error("Couldn’t open editor", { description: errorMessage(error) });
        },
      },
    );
  };

  const rsvp = (status: RsvpStatus) => {
    if (status === event.selfStatus) {
      return;
    }

    respond.mutate(
      { params: { path: { eventId: event.id } }, body: { status } },
      {
        onError: (error) => {
          toast.error("Couldn’t update RSVP", { description: errorMessage(error) });
        },
      },
    );
  };

  return {
    canEdit,
    canRespond,
    selfStatus: event.selfStatus,
    hasCall: event.conferenceUrl !== "",
    hasLink: link !== "",
    deleting,
    setDeleting,
    open: onOpen,
    edit,
    rsvp,
    joinCall: () => {
      openExternal(event.conferenceUrl);
    },
    copyDetails: () => {
      void copyToClipboard(eventDetails(event), "Copied event details");
    },
    copyLink: () => {
      void copyToClipboard(link, "Copied link");
    },
    remove: () => {
      setDeleting(true);
    },
  };
}
