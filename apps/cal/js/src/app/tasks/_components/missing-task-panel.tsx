import { DetailPanel } from "@forthepeople/ui/components/detail-panel";
import { EmptyState } from "@forthepeople/ui/components/empty-state";
import { QueryContent } from "@forthepeople/ui/components/query-content";
import { FormCardSkeleton } from "@forthepeople/ui/components/skeletons";
import { useBackLabel } from "@forthepeople/ui/lib/hooks/use-back-label";

import { useTasks } from "@/lib/queries/tasks";

export function MissingTaskPanel() {
  const backLabel = useBackLabel("Tasks");
  const tasks = useTasks();

  return (
    <DetailPanel backLabel={backLabel} backTo="/tasks" motion="zoom">
      <QueryContent query={tasks} skeleton={<FormCardSkeleton />} errorTitle="Couldn’t load task">
        {() => (
          <EmptyState
            title="Task not found"
            description="It may have been deleted in Google Tasks."
          />
        )}
      </QueryContent>
    </DetailPanel>
  );
}
