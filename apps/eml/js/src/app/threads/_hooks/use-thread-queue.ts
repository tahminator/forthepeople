import { useLocation, useNavigate } from "react-router";

import { threadPath } from "@/lib/mail-folders";
import { queueNeighbors, threadQueue } from "@/lib/thread-queue";

export interface ThreadQueue {
  prev: (() => void) | undefined;
  next: (() => void) | undefined;
}

export function useThreadQueue(threadId: string): ThreadQueue {
  const location = useLocation();
  const navigate = useNavigate();
  const state: unknown = location.state;
  const { prev, next } = queueNeighbors(threadQueue(state), threadId);

  const open = (target: string | null) =>
    target === null
      ? undefined
      : () => {
          void navigate(threadPath(target), { replace: true, state });
        };

  return { prev: open(prev), next: open(next) };
}
