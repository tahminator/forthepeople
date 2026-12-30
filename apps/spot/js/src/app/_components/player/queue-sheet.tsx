import { PageHeader } from "@forthepeople/ui/components/page-header";

import { QueueList } from "@/app/_components/player/queue-list";
import { DragSheet } from "@/components/drag-sheet";
import type { DragSheet as DragSheetState } from "@/lib/hooks/use-drag-sheet";

export function QueueSheet({ sheet }: { sheet: DragSheetState }) {
  return (
    <DragSheet sheet={sheet} label="Up next" closeLabel="Close up next" className="z-41">
      <PageHeader title="Up next" />
      <QueueList />
    </DragSheet>
  );
}
