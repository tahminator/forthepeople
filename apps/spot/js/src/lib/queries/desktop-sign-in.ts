import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { z } from "zod";

import { desktopRequest } from "@/lib/queries/desktop-request";

const signInPath = "/api/desktop/sign-in";
const queryKey = ["get", signInPath];
const pollMs = 1000;

const signInSchema = z.object({
  status: z.enum(["signed_in", "signed_out", "waiting"]),
  error: z.enum(["not_allowed", "failed", "expired"]).optional(),
});

export type DesktopSignInState = z.infer<typeof signInSchema>;

export function useDesktopSignIn() {
  return useQuery({
    queryKey,
    queryFn: async () => {
      const response = await desktopRequest("GET", signInPath);

      return signInSchema.parse(await response.json());
    },
    staleTime: 0,
    refetchInterval: ({ state }) => (state.data?.status === "waiting" ? pollMs : false),
    refetchIntervalInBackground: true,
  });
}

export function useStartDesktopSignIn() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: () => desktopRequest("POST", signInPath),
    onSettled: () => queryClient.invalidateQueries({ queryKey }),
  });
}

export function useCancelDesktopSignIn() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: () => desktopRequest("DELETE", signInPath),
    onSettled: () => queryClient.invalidateQueries({ queryKey }),
  });
}

export function useOpenSpotifyConnect() {
  return useMutation({
    mutationFn: () => desktopRequest("POST", "/api/desktop/connect-spotify"),
  });
}
