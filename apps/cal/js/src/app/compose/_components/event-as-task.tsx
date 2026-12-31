import { useNavigate } from "react-router";

import { ConvertSwitch } from "@/app/_components/convert-switch";
import { useQuickCreate } from "@/app/_components/quick-create-provider";
import { canBecomeTask, eventAsTask } from "@/lib/convert-item";
import type { DraftFormState } from "@/lib/draft-fields";
import { useDeleteDraft } from "@/lib/queries/drafts";
import { useEvent } from "@/lib/queries/events";
import { taskListKey } from "@/lib/tasks";
import type { EventDraft } from "@/lib/types/api";

export function EventAsTask({ draft, form }: { draft: EventDraft; form: DraftFormState }) {
  const navigate = useNavigate();
  const quick = useQuickCreate();
  const deleteDraft = useDeleteDraft();
  const event = useEvent(draft.mode === "edit" ? (draft.eventId ?? "") : "").data;

  if (
    draft.mode !== "edit" ||
    event === undefined ||
    quick.taskLists.length === 0 ||
    !canBecomeTask(event)
  ) {
    return null;
  }

  const list = quick.taskLists.find((item) => item.accountId === event.accountId);
  const listKey = list === undefined ? quick.defaultListKey : taskListKey(list);

  return (
    <ConvertSwitch
      value="default"
      onConvert={() => {
        quick.convert(eventAsTask(event, form, listKey));
        deleteDraft.mutate({ params: { path: { draftId: draft.id } } });
        void navigate("/tasks");
      }}
    />
  );
}
