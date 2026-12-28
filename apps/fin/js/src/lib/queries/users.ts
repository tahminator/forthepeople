import { useQueryClient } from "@tanstack/react-query";

import { $api } from "@forthepeople/platform/lib/api/client";
import { flattenPages, nextPage, pageSize } from "@forthepeople/platform/lib/queries/pagination";

export function useUsers() {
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

export function useUpdateConnectionsLinked() {
  const queryClient = useQueryClient();

  return $api.useMutation("put", "/api/admin/users/{userId}", {
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["get", "/api/admin/users"] }),
  });
}
