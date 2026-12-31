import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { z } from "zod";

import { ProblemError } from "@forthepeople/ui/lib/errors";

const signInPath = "/api/desktop/sign-in";
const queryKey = ["get", signInPath];
const pollMs = 1000;

const signInSchema = z.object({
  status: z.enum(["signed_in", "signed_out", "waiting"]),
  error: z.enum(["not_allowed", "failed", "expired"]).optional(),
});

export type DesktopSignInState = z.infer<typeof signInSchema>;

const problemSchema = z.object({ status: z.number(), detail: z.string() });

async function request(method: string, path: string): Promise<Response> {
  const response = await fetch(path, { method });

  if (!response.ok) {
    throw new ProblemError(problemSchema.parse(await response.json()), null);
  }

  return response;
}

export function useDesktopSignIn() {
  return useQuery({
    queryKey,
    queryFn: async () => {
      const response = await request("GET", signInPath);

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
    mutationFn: () => request("POST", signInPath),
    onSettled: () => queryClient.invalidateQueries({ queryKey }),
  });
}

export function useCancelDesktopSignIn() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: () => request("DELETE", signInPath),
    onSettled: () => queryClient.invalidateQueries({ queryKey }),
  });
}

export function useOpenSpotifyConnect() {
  return useMutation({
    mutationFn: () => request("POST", "/api/desktop/connect-spotify"),
  });
}
