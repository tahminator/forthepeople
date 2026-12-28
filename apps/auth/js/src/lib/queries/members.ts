import { useQueryClient } from "@tanstack/react-query";

import { $api } from "@/lib/api/client";

const pageSize = 25;

function invalidateMembers(queryClient: ReturnType<typeof useQueryClient>) {
  return queryClient.invalidateQueries({ queryKey: ["get", "/api/admin/users"] });
}

export function useMembers() {
  return $api.useInfiniteQuery(
    "get",
    "/api/admin/users",
    { params: { query: { pageSize } } },
    {
      pageParamName: "page",
      initialPageParam: 1,
      getNextPageParam: (last) => (last.hasNext ? last.page + 1 : undefined),
      select: (data) => data.pages.flatMap((page) => page.items),
    },
  );
}

export function useCreateMember() {
  const queryClient = useQueryClient();

  return $api.useMutation("post", "/api/admin/users", {
    onSuccess: () => invalidateMembers(queryClient),
  });
}

export function useUpdateMember() {
  const queryClient = useQueryClient();

  return $api.useMutation("put", "/api/admin/users/{userId}", {
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ["get", "/api/me"] });
      await invalidateMembers(queryClient);
    },
  });
}

export function useDeleteMember() {
  const queryClient = useQueryClient();

  return $api.useMutation("delete", "/api/admin/users/{userId}", {
    onSuccess: () => invalidateMembers(queryClient),
  });
}
