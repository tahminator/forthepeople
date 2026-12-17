import { useQueryClient } from "@tanstack/react-query";
import type { QueryClient } from "@tanstack/react-query";

import { $api } from "@forthepeople/platform/lib/api/client";
import { meQueryOptions } from "@forthepeople/platform/lib/queries/me";
import { flattenPages, nextPage, pageSize } from "@forthepeople/platform/lib/queries/pagination";
import type { AllowedUser, User } from "@forthepeople/platform/lib/types/api";

function invalidateAllowedUsers(queryClient: QueryClient) {
  return queryClient.invalidateQueries({ queryKey: ["get", "/api/admin/users"] });
}

function syncMe(queryClient: QueryClient, user: AllowedUser) {
  queryClient.setQueryData(meQueryOptions().queryKey, (me: User | undefined) =>
    me?.id === user.id ? { ...me, email: user.email, name: user.name, isAdmin: user.isAdmin } : me,
  );
}

export function useAllowedUsers() {
  return $api.useInfiniteQuery(
    "get",
    "/api/admin/users",
    { params: { query: { pageSize } } },
    {
      pageParamName: "page",
      initialPageParam: 1,
      getNextPageParam: nextPage,
      select: (data) => flattenPages(data),
    },
  );
}

export function useCreateAllowedUser() {
  const queryClient = useQueryClient();

  return $api.useMutation("post", "/api/admin/users", {
    onSuccess: () => invalidateAllowedUsers(queryClient),
  });
}

export function useUpdateAllowedUser() {
  const queryClient = useQueryClient();

  return $api.useMutation("put", "/api/admin/users/{userId}", {
    onSuccess: async (user) => {
      syncMe(queryClient, user);

      await invalidateAllowedUsers(queryClient);
    },
  });
}

export function useDeleteAllowedUser() {
  const queryClient = useQueryClient();

  return $api.useMutation("delete", "/api/admin/users/{userId}", {
    onSuccess: () => invalidateAllowedUsers(queryClient),
  });
}
