import { useSyncExternalStore } from "react";

import { deleteForeverSnapshot, subscribeDeleteForever } from "@/lib/delete-forever";

export function useDeleteForeverRequest() {
  return useSyncExternalStore(subscribeDeleteForever, deleteForeverSnapshot);
}
