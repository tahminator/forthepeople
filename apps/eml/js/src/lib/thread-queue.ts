import { createContext } from "react";
import { z } from "zod";

export const ThreadQueueContext = createContext<readonly string[]>([]);

const queueState = z.object({ queue: z.array(z.string()) });

export interface QueueNeighbors {
  prev: string | null;
  next: string | null;
}

export function threadQueue(state: unknown): string[] {
  const parsed = queueState.safeParse(state);

  return parsed.success ? parsed.data.queue : [];
}

export function queueNeighbors(queue: readonly string[], threadId: string): QueueNeighbors {
  const index = queue.indexOf(threadId);

  if (index === -1) {
    return { prev: null, next: null };
  }

  return { prev: queue[index - 1] ?? null, next: queue[index + 1] ?? null };
}
