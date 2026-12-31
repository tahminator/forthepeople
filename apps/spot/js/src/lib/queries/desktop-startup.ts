import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { z } from "zod";

import { isDesktopApp } from "@/lib/desktop";
import { desktopRequest } from "@/lib/queries/desktop-request";

const startupPath = "/api/desktop/startup";
const queryKey = ["get", startupPath];

const startupSchema = z.object({ enabled: z.boolean() });

async function requestStartup(method: string) {
  const response = await desktopRequest(method, startupPath);

  return startupSchema.parse(await response.json());
}

export function useDesktopStartup() {
  return useQuery({
    queryKey,
    queryFn: () => requestStartup("GET"),
    enabled: isDesktopApp,
    staleTime: 0,
  });
}

export function useSetDesktopStartup() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (enabled: boolean) => requestStartup(enabled ? "POST" : "DELETE"),
    onSuccess: (startup) => {
      queryClient.setQueryData(queryKey, startup);
    },
  });
}
