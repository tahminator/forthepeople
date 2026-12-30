import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { z } from "zod";

import { ProblemError } from "@forthepeople/ui/lib/errors";

import { spotifyStatusOptions } from "@/lib/queries/spotify";

const path = "/api/desktop/sign-in";
const queryKey = ["get", path];
const pollMs = 1000;

const signInSchema = z.object({
  status: z.enum(["signed_in", "signed_out", "waiting"]),
  error: z.string().optional(),
  clientId: z.string(),
  redirectUri: z.string(),
});

export type DesktopSignIn = z.infer<typeof signInSchema>;

const problemSchema = z.object({ status: z.number(), detail: z.string() });

async function request(method: string, body?: unknown): Promise<Response> {
  const response = await fetch(path, {
    method,
    ...(body === undefined
      ? {}
      : { headers: { "Content-Type": "application/json" }, body: JSON.stringify(body) }),
  });

  if (!response.ok) {
    throw new ProblemError(problemSchema.parse(await response.json()), null);
  }

  return response;
}

export function useDesktopSignIn() {
  const queryClient = useQueryClient();

  return useQuery({
    queryKey,
    queryFn: async () => {
      const response = await request("GET");
      const session = signInSchema.parse(await response.json());

      if (session.status === "signed_in") {
        await queryClient.invalidateQueries({ queryKey: spotifyStatusOptions().queryKey });
      }

      return session;
    },
    refetchInterval: ({ state }) => (state.data?.status === "waiting" ? pollMs : false),
    refetchIntervalInBackground: true,
  });
}

export function useStartDesktopSignIn() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (clientId: string) => request("POST", { clientId }),
    onSettled: () => queryClient.invalidateQueries({ queryKey }),
  });
}

export function useCancelDesktopSignIn() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: () => request("DELETE"),
    onSettled: () => queryClient.invalidateQueries({ queryKey }),
  });
}
