import { RescheduleDialog } from "@/app/_components/calendar/reschedule-dialog";
import type { useReschedule } from "@/lib/hooks/use-reschedule";

export function GridOverlays({ reschedule }: { reschedule: ReturnType<typeof useReschedule> }) {
  return reschedule.pending === null ? null : (
    <RescheduleDialog
      move={reschedule.pending}
      onCancel={reschedule.cancel}
      onConfirm={reschedule.confirm}
    />
  );
}
