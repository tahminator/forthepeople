import { useRemoveSource } from "@/lib/hooks/use-remove-source";
import { useSaveQuickEvent } from "@/lib/hooks/use-save-quick-event";
import { useSaveQuickTask } from "@/lib/hooks/use-save-quick-task";
import type { QuickDraft } from "@/lib/quick-draft";

export function useSaveQuickDraft() {
  const { saveEvent, saving } = useSaveQuickEvent();
  const { taskLists, defaultListKey, saveTask } = useSaveQuickTask();
  const removeSource = useRemoveSource();

  const saveDraft = async (draft: QuickDraft, calendarId: string) => {
    await (draft.task === null ? saveEvent(draft, calendarId) : saveTask(draft.task, draft.form));

    if (draft.source !== null) {
      removeSource(draft.source);
    }
  };

  return { taskLists, defaultListKey, saveDraft, saving };
}
