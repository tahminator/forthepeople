import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { z } from "zod";

import { isDesktopApp } from "@/lib/desktop";
import { desktopRequest } from "@/lib/queries/desktop-request";

const updatePath = "/api/desktop/update";
const queryKey = ["get", updatePath];
const pollMs = 1000;

const updateSchema = z.object({
  status: z.enum([
    "unsupported",
    "idle",
    "up_to_date",
    "available",
    "installing",
    "install_failed",
  ]),
  version: z.string().optional(),
});

async function requestUpdate(method: string, path: string) {
  const response = await desktopRequest(method, path);

  return updateSchema.parse(await response.json());
}

export function useDesktopUpdate() {
  return useQuery({
    queryKey,
    queryFn: () => requestUpdate("GET", updatePath),
    enabled: isDesktopApp,
    staleTime: 0,
    refetchInterval: ({ state }) => (state.data?.status === "installing" ? pollMs : false),
  });
}

function useUpdateAction(action: "check" | "install") {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: () => requestUpdate("POST", `${updatePath}/${action}`),
    onSuccess: (update) => {
      queryClient.setQueryData(queryKey, update);
    },
  });
}

export function useCheckForDesktopUpdate() {
  return useUpdateAction("check");
}

export function useInstallDesktopUpdate() {
  return useUpdateAction("install");
}
