import { useNavigate, useSearchParams } from "react-router";
import { toast } from "sonner";

import { DetailPanel } from "@/components/detail-panel";
import { FormCardSkeleton } from "@/components/skeletons";
import { HOUR_MS } from "@/lib/calendar-time";
import { errorMessage } from "@/lib/errors";
import { useBackLabel } from "@/lib/hooks/use-back-label";
import { useNow } from "@/lib/hooks/use-now";
import { useOnceWhen } from "@/lib/hooks/use-once-when";
import { useCreateDraft } from "@/lib/queries/drafts";

function initialRange(startParam: string | null, nowMs: number): { start: string; end: string } {
  const parsed = startParam === null ? null : new Date(startParam);
  const validStart =
    parsed !== null && !Number.isNaN(parsed.getTime())
      ? parsed
      : new Date(Math.ceil(nowMs / HOUR_MS) * HOUR_MS);

  return {
    start: validStart.toISOString(),
    end: new Date(validStart.getTime() + HOUR_MS).toISOString(),
  };
}

export function NewComposePage() {
  const navigate = useNavigate();
  const [searchParams] = useSearchParams();
  const backLabel = useBackLabel("Back");
  const nowMs = useNow();
  const createDraft = useCreateDraft();

  useOnceWhen(true, () => {
    const { start, end } = initialRange(searchParams.get("start"), nowMs);
    const { timeZone } = new Intl.DateTimeFormat().resolvedOptions();

    createDraft.mutate(
      { body: { mode: "new", start, end, allDay: false, timeZone } },
      {
        onSuccess: (draft) => {
          void navigate(`/compose/${draft.id}`, {
            replace: true,
            state: { backLabel, entered: true },
          });
        },
        onError: (error) => {
          toast.error("Couldn’t start draft", { description: errorMessage(error) });
          void navigate(-1);
        },
      },
    );
  });

  return (
    <DetailPanel title="New event" backLabel={backLabel} backTo="/" dismiss="close" motion="zoom">
      <FormCardSkeleton />
    </DetailPanel>
  );
}
