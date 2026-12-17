import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useNavigate } from "react-router";

import { $api } from "@forthepeople/platform/lib/api/client";
import { useAppConfig } from "@forthepeople/platform/lib/app-config";
import { refreshPushDevice, unsubscribeDevice } from "@forthepeople/platform/lib/pwa/push";
import { useRemovePushDevice } from "@forthepeople/platform/lib/queries/push";

export function meQueryOptions() {
  return $api.queryOptions("get", "/api/me");
}

export function useMe() {
  return useQuery({ ...meQueryOptions(), staleTime: "static" });
}

export function useAcceptTerms() {
  const queryClient = useQueryClient();

  return $api.useMutation("put", "/api/me/terms", {
    onSuccess: (user) => {
      queryClient.setQueryData(meQueryOptions().queryKey, user);
    },
  });
}

export function useLogout() {
  const { clearLocalData: clear } = useAppConfig().account;
  const queryClient = useQueryClient();
  const navigate = useNavigate();
  const removePushDevice = useRemovePushDevice();

  return $api.useMutation("post", "/api/auth/logout", {
    onMutate: () => removePushDevice().catch(() => null),
    onSuccess: async () => {
      queryClient.clear();
      await clear?.();

      await navigate("/login", { replace: true });
    },
  });
}

export function useDeleteAccount() {
  const { clearLocalData: clear } = useAppConfig().account;
  const queryClient = useQueryClient();
  const navigate = useNavigate();

  return $api.useMutation("delete", "/api/me", {
    onSuccess: async () => {
      await unsubscribeDevice().catch(() => null);
      await refreshPushDevice().catch(() => null);

      queryClient.clear();
      await clear?.();

      await navigate("/login", { replace: true });
    },
  });
}
