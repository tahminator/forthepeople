import { useQueryClient } from "@tanstack/react-query";
import type { QueryClient } from "@tanstack/react-query";
import { toast } from "sonner";

import { $api } from "@forthepeople/platform/lib/api/client";
import { errorMessage } from "@forthepeople/ui/lib/errors";

import { placeholderTask, taskKey } from "@/lib/tasks";
import type { Task, TaskBoard } from "@/lib/types/api";

const listPath = "/api/accounts/{accountId}/task-lists/{listId}/tasks";
const itemPath = "/api/accounts/{accountId}/task-lists/{listId}/tasks/{taskId}";
const boardKey = $api.queryOptions("get", "/api/tasks", {}).queryKey;

export function useTasks() {
  return $api.useQuery("get", "/api/tasks", {}, { staleTime: 60_000 });
}

function setItems(queryClient: QueryClient, update: (items: Task[]) => Task[]) {
  queryClient.setQueryData<TaskBoard>(boardKey, (board) =>
    board === undefined ? board : { ...board, items: update(board.items) },
  );
}

function findItem(queryClient: QueryClient, key: string): Task | undefined {
  return queryClient.getQueryData<TaskBoard>(boardKey)?.items.find((item) => taskKey(item) === key);
}

function pathKey(path: { accountId: string; listId: string; taskId: string }): string {
  return taskKey({ accountId: path.accountId, listId: path.listId, id: path.taskId });
}

async function refreshWhenIdle(queryClient: QueryClient) {
  const writes =
    queryClient.isMutating({ mutationKey: ["post", listPath] }) +
    queryClient.isMutating({ mutationKey: ["patch", itemPath] }) +
    queryClient.isMutating({ mutationKey: ["delete", itemPath] });

  if (writes <= 1) {
    await queryClient.invalidateQueries({ queryKey: boardKey });
  }
}

export function useCreateTask() {
  const queryClient = useQueryClient();

  return $api.useMutation("post", listPath, {
    onMutate: async ({ params, body }) => {
      await queryClient.cancelQueries({ queryKey: boardKey });

      const pending = placeholderTask(
        { accountId: params.path.accountId, id: params.path.listId },
        { title: body.title, notes: body.notes ?? "", due: body.due ?? "", time: body.time ?? "" },
      );

      setItems(queryClient, (items) => [...items, pending]);

      return { pendingId: pending.id };
    },
    onSuccess: (task, _variables, context) => {
      setItems(queryClient, (items) =>
        items.map((item) => (item.id === context.pendingId ? task : item)),
      );
    },
    onError: (_error, _variables, context) => {
      setItems(queryClient, (items) => items.filter((item) => item.id !== context?.pendingId));
    },
    onSettled: () => refreshWhenIdle(queryClient),
  });
}

export function useUpdateTask() {
  const queryClient = useQueryClient();

  return $api.useMutation("patch", itemPath, {
    onMutate: async ({ params, body }) => {
      await queryClient.cancelQueries({ queryKey: boardKey });

      const key = pathKey(params.path);
      const previous = findItem(queryClient, key);
      const { completed } = body;

      setItems(queryClient, (items) =>
        items.map((item) =>
          taskKey(item) === key
            ? {
                ...item,
                ...body,
                ...(completed === undefined
                  ? {}
                  : { completedAt: completed ? new Date().toISOString() : "" }),
              }
            : item,
        ),
      );

      return { previous };
    },
    onError: (error, { params }, context) => {
      const previous = context?.previous;

      if (previous !== undefined) {
        const key = pathKey(params.path);

        setItems(queryClient, (items) =>
          items.map((item) => (taskKey(item) === key ? previous : item)),
        );
      }

      toast.error("Couldn’t update task", { description: errorMessage(error) });
    },
    onSettled: () => refreshWhenIdle(queryClient),
  });
}

export function useDeleteTask() {
  const queryClient = useQueryClient();

  return $api.useMutation("delete", itemPath, {
    onMutate: async ({ params }) => {
      await queryClient.cancelQueries({ queryKey: boardKey });

      const key = pathKey(params.path);
      const previous = findItem(queryClient, key);

      setItems(queryClient, (items) => items.filter((item) => taskKey(item) !== key));

      return { previous };
    },
    onError: (error, _variables, context) => {
      const previous = context?.previous;

      if (previous !== undefined) {
        setItems(queryClient, (items) => [...items, previous]);
      }

      toast.error("Couldn’t delete task", { description: errorMessage(error) });
    },
    onSettled: () => refreshWhenIdle(queryClient),
  });
}
