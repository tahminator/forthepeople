import { toast } from "sonner";

import { errorMessage } from "@forthepeople/ui/lib/errors";

import { useDeleteEvent } from "@/lib/queries/events";
import { useOptimisticEvents } from "@/lib/queries/optimistic-events";
import { useDeleteTask } from "@/lib/queries/tasks";
import type { QuickSource } from "@/lib/quick-draft";

export function useRemoveSource() {
  const cache = useOptimisticEvents();
  const deleteEvent = useDeleteEvent();
  const deleteTask = useDeleteTask();

  return (source: QuickSource) => {
    if (source.kind === "task") {
      const { accountId, listId, id: taskId } = source.task;

      deleteTask.mutate({ params: { path: { accountId, listId, taskId } } });

      return;
    }

    const { id: eventId } = source.event;
    const rollback = cache.remove(eventId);

    deleteEvent.mutate(
      { params: { path: { eventId }, query: { scope: "instance", notify: false } } },
      {
        onError: (error) => {
          rollback();
          toast.error("Couldn’t delete event", { description: errorMessage(error) });
        },
      },
    );
  };
}
