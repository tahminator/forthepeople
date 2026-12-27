import { useQuery, useQueryClient } from "@tanstack/react-query";

import { $api } from "@forthepeople/platform/lib/api/client";

import type { CredentialStatus } from "@/lib/types/api";

function credentialsQueryOptions() {
  return $api.queryOptions("get", "/api/credentials");
}

export function useCredentials() {
  return useQuery(credentialsQueryOptions());
}

export function useRefreshCredentials() {
  const queryClient = useQueryClient();

  return () => queryClient.invalidateQueries({ queryKey: credentialsQueryOptions().queryKey });
}

export function useSaveCredentials() {
  const queryClient = useQueryClient();

  return $api.useMutation("put", "/api/credentials", {
    onSuccess: (credentials) => {
      const status: CredentialStatus = { credentials };

      queryClient.setQueryData(credentialsQueryOptions().queryKey, status);
    },
  });
}

export function useDeleteCredentials() {
  const queryClient = useQueryClient();

  return $api.useMutation("delete", "/api/credentials", {
    onSuccess: () => {
      const status: CredentialStatus = {};

      queryClient.setQueryData(credentialsQueryOptions().queryKey, status);
    },
  });
}

export function useTestCredentials() {
  return $api.useMutation("post", "/api/credentials/test");
}
