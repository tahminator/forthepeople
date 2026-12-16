import { QuickCreateSheet } from "@/app/_components/calendar/quick-create-sheet";
import { RescheduleDialog } from "@/app/_components/calendar/reschedule-dialog";
import type { useQuickCreate } from "@/lib/hooks/use-quick-create";
import type { useReschedule } from "@/lib/hooks/use-reschedule";

interface GridOverlaysProps {
  quick: ReturnType<typeof useQuickCreate>;
  reschedule: ReturnType<typeof useReschedule>;
  backLabel: string;
}

export function GridOverlays({ quick, reschedule, backLabel }: GridOverlaysProps) {
  return (
    <>
      {reschedule.pending === null ? null : (
        <RescheduleDialog
          move={reschedule.pending}
          onCancel={reschedule.cancel}
          onConfirm={reschedule.confirm}
        />
      )}
      {quick.draft === null ? null : (
        <QuickCreateSheet
          draft={quick.draft}
          busy={quick.busy}
          onTitleChange={quick.setTitle}
          onGuestsChange={quick.setGuests}
          onCancel={quick.cancel}
          onSave={quick.save}
          onMoreOptions={() => {
            quick.openEditor(backLabel);
          }}
        />
      )}
    </>
  );
}
