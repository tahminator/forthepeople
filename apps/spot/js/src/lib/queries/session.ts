import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { getSession, signIn, signOut } from "@/lib/api";

const sessionKey = ["session"];
const waitingPollMs = 1000;

export function useSession() {
  return useQuery({
    queryKey: sessionKey,
    queryFn: getSession,
    refetchInterval: (query) => (query.state.data?.status === "waiting" ? waitingPollMs : false),
  });
}

function useSessionMutation<Input>(mutationFn: (input: Input) => Promise<void>) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn,
    onSettled: () => queryClient.invalidateQueries({ queryKey: sessionKey }),
  });
}

export function useSignIn() {
  return useSessionMutation(signIn);
}

export function useSignOut() {
  return useSessionMutation<void>(signOut);
}
