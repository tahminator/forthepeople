import { useQuery, useQueryClient } from "@tanstack/react-query";

import { $api, fetchClient } from "@forthepeople/platform/lib/api/client";

import type { CalEmbed } from "@/lib/types/api";

const calStatusKey = $api.queryOptions("get", "/api/cal").queryKey;
const { POST: postCal } = fetchClient;

export function useCalStatus() {
  return $api.useQuery("get", "/api/cal", undefined, { staleTime: 60_000 });
}

export function useDisconnectCal() {
  const queryClient = useQueryClient();

  return $api.useMutation("delete", "/api/cal", {
    onSettled: () => {
      queryClient.removeQueries({ queryKey: ["cal-embed"] });

      return queryClient.invalidateQueries({ queryKey: calStatusKey });
    },
  });
}

export function useMintCalEmbed({
  icalUid,
  start,
  mailboxId,
  enabled,
}: {
  icalUid: string;
  start: string;
  mailboxId: string;
  enabled: boolean;
}) {
  return useQuery<CalEmbed>({
    queryKey: ["cal-embed", icalUid, mailboxId],
    enabled: enabled && icalUid !== "" && mailboxId !== "",
    retry: false,
    staleTime: (query) => {
      const { data } = query.state;

      if (data === undefined) {
        return 0;
      }

      return Math.max(0, new Date(data.expiresAt).getTime() - Date.now() - 30_000);
    },
    queryFn: async () => {
      const result = await postCal("/api/cal/embeds", {
        body: { icalUid, start, mailboxId },
      });

      if (result.data !== undefined) {
        return result.data;
      }

      throw new Error(`cal embed mint failed (${result.response.status})`);
    },
  });
}
