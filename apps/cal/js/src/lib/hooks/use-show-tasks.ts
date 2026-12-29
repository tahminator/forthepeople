import { useSyncExternalStore } from "react";

import { getShowTasks, subscribeShowTasks } from "@/lib/show-tasks";

export function useShowTasks(): boolean {
  return useSyncExternalStore(subscribeShowTasks, getShowTasks);
}
