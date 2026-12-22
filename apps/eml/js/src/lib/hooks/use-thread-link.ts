import { useContext } from "react";

import { threadPath } from "@/lib/mail-folders";
import { ThreadQueueContext } from "@/lib/thread-queue";
import type { ThreadFolder } from "@/lib/types/api";

export function useThreadLink(threadId: string, backLabel: string, folder: ThreadFolder) {
  const queue = useContext(ThreadQueueContext);

  return { to: threadPath(threadId), state: { backLabel, folder, queue } };
}
