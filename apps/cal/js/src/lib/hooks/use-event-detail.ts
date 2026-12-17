import { useState } from "react";
import { useNavigate } from "react-router";
import { toast } from "sonner";

import { errorMessage } from "@forthepeople/ui/lib/errors";

import { useAccounts } from "@/lib/queries/accounts";
import { useCalendars } from "@/lib/queries/calendars";
import { useCreateDraft } from "@/lib/queries/drafts";
import { useEvent, useRespondToEvent } from "@/lib/queries/events";
import type { EditScope, RsvpStatus } from "@/lib/types/api";

export function useEventDetail(eventId: string) {
  const navigate = useNavigate();
  const event = useEvent(eventId);
  const calendars = useCalendars();
  const accounts = useAccounts();
  const createDraft = useCreateDraft();
  const respond = useRespondToEvent();
  const [dialog, setDialog] = useState<"none" | "delete" | "scope">("none");

  const cal = calendars.data?.items.find((item) => item.id === event.data?.calendarId);
  const account = accounts.data?.items.find((item) => item.id === event.data?.accountId);
  const canEdit = cal?.writable === true && event.data?.status !== "cancelled";

  const startEdit = (scope: EditScope) => {
    if (event.data === undefined) {
      return;
    }

    createDraft.mutate(
      { body: { mode: "edit", eventId: event.data.id, scope } },
      {
        onSuccess: (draft) => {
          setDialog("none");
          void navigate(`/compose/${draft.id}`, { state: { backLabel: "Event" } });
        },
        onError: (error) => {
          toast.error("Couldn’t open editor", { description: errorMessage(error) });
        },
      },
    );
  };

  const onRespond = (status: RsvpStatus, comment: string) => {
    if (event.data === undefined) {
      return;
    }

    respond.mutate(
      {
        params: { path: { eventId: event.data.id } },
        body: comment === "" ? { status } : { status, comment },
      },
      {
        onError: (error) => {
          toast.error("Couldn’t update RSVP", { description: errorMessage(error) });
        },
      },
    );
  };

  return {
    event,
    cal,
    account,
    canEdit,
    dialog,
    setDialog,
    editing: createDraft.isPending,
    responding: respond.isPending,
    startEdit,
    onRespond,
    navigateBack: () => {
      void navigate(-1);
    },
  };
}
