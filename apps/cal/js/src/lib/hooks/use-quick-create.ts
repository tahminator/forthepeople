import { useState } from "react";
import { useNavigate } from "react-router";
import { toast } from "sonner";

import { HOUR_MS } from "@/lib/calendar-time";
import { draftToFormState, formStateToBody } from "@/lib/draft-fields";
import { errorMessage } from "@/lib/errors";
import { useCreateDraft, useSaveDraft, useUpdateDraft } from "@/lib/queries/drafts";
import type { EventDraft } from "@/lib/types/api";

export interface QuickDraft {
  start: Date;
  end: Date;
  title: string;
}

function usePersistQuickDraft() {
  const createDraft = useCreateDraft();
  const updateDraft = useUpdateDraft();

  const persist = async (quick: QuickDraft): Promise<EventDraft> => {
    const { timeZone } = new Intl.DateTimeFormat().resolvedOptions();
    const created = await createDraft.mutateAsync({
      body: {
        mode: "new",
        start: quick.start.toISOString(),
        end: quick.end.toISOString(),
        allDay: false,
        timeZone,
      },
    });
    const title = quick.title.trim();

    if (title === "") {
      return created;
    }

    return updateDraft.mutateAsync({
      params: { path: { draftId: created.id } },
      body: formStateToBody(
        { ...draftToFormState(created), summary: title },
        created,
        created.version,
      ),
    });
  };

  return { persist, persisting: createDraft.isPending || updateDraft.isPending };
}

export function useQuickCreate() {
  const navigate = useNavigate();
  const { persist, persisting } = usePersistQuickDraft();
  const saveDraft = useSaveDraft();
  const [draft, setDraft] = useState<QuickDraft | null>(null);

  const save = async () => {
    if (draft === null) {
      return;
    }

    try {
      const stored = await persist(draft);

      await saveDraft.mutateAsync({ params: { path: { draftId: stored.id } } });
      setDraft(null);
      toast.success("Event saved");
    } catch (error) {
      toast.error("Couldn’t save event", { description: errorMessage(error) });
    }
  };

  const openEditor = async (backLabel: string) => {
    if (draft === null) {
      return;
    }

    try {
      const stored = await persist(draft);

      setDraft(null);
      await navigate(`/compose/${stored.id}`, { state: { backLabel } });
    } catch (error) {
      toast.error("Couldn’t start draft", { description: errorMessage(error) });
    }
  };

  return {
    draft,
    busy: persisting || saveDraft.isPending,
    begin: (start: Date) => {
      setDraft((prev) => ({
        start,
        end: new Date(start.getTime() + HOUR_MS),
        title: prev?.title ?? "",
      }));
    },
    setRange: (start: Date, end: Date) => {
      setDraft((prev) => (prev === null ? prev : { ...prev, start, end }));
    },
    setTitle: (title: string) => {
      setDraft((prev) => (prev === null ? prev : { ...prev, title }));
    },
    cancel: () => {
      setDraft(null);
    },
    save: () => {
      void save();
    },
    openEditor: (backLabel: string) => {
      void openEditor(backLabel);
    },
  };
}
