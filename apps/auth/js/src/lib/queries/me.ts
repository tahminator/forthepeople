import { useQueryClient } from "@tanstack/react-query";
import { useNavigate } from "react-router";

import { $api } from "@/lib/api/client";

export function useMe() {
  return $api.useQuery("get", "/api/me", {}, { staleTime: "static" });
}

export function useLogout() {
  const queryClient = useQueryClient();
  const navigate = useNavigate();

  return $api.useMutation("post", "/api/auth/logout", {
    onSuccess: async () => {
      queryClient.clear();

      await navigate("/login", { replace: true });
    },
  });
}

export function useDeleteAccount() {
  const queryClient = useQueryClient();
  const navigate = useNavigate();

  return $api.useMutation("delete", "/api/me", {
    onSuccess: async () => {
      queryClient.clear();

      await navigate("/login", { replace: true });
    },
  });
}
