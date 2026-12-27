import { $api } from "@/lib/api/client";

export const requestLength = 43;

export function useSignInRequest(requestId: string) {
  return $api.useQuery(
    "get",
    "/api/sso/requests/{requestId}",
    { params: { path: { requestId } } },
    { enabled: requestId.length === requestLength, staleTime: "static" },
  );
}

export function useContinueSignIn() {
  return $api.useMutation("post", "/api/sso/requests/{requestId}/continue");
}
