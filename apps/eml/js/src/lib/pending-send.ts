import { toast } from "sonner";

import { errorMessage } from "@forthepeople/ui/lib/errors";

const undoWindowSeconds = 5;

const secondMs = 1000;

const resultDurationMs = 4000;

interface PendingSend {
  draftId: string;
  send: () => Promise<unknown>;
  openDraft: () => void;
}

interface PendingEntry {
  timer: ReturnType<typeof setTimeout>;
  interval: ReturnType<typeof setInterval>;
  job: PendingSend;
}

const pending = new Map<string, PendingEntry>();

export function sendToastId(draftId: string): string {
  return `send-${draftId}`;
}

export function showPreparingSend(draftId: string) {
  toast.loading("Preparing to send…", { id: sendToastId(draftId), duration: Infinity });
}

function showCountdownToast(job: PendingSend, seconds: number) {
  toast.loading(`Sending in ${seconds}s…`, {
    id: sendToastId(job.draftId),
    duration: Infinity,
    action: {
      label: "Undo",
      onClick: () => {
        if (undoPendingSend(job.draftId)) {
          job.openDraft();
        }
      },
    },
  });
}

async function deliver(job: PendingSend) {
  const id = sendToastId(job.draftId);

  toast.loading("Sending…", { id, duration: Infinity, action: null });

  try {
    await job.send();

    toast.success("Sent", { id, duration: resultDurationMs, action: null });
  } catch (error) {
    toast.error("Couldn’t send", {
      id,
      description: errorMessage(error),
      duration: Infinity,
      action: { label: "Edit draft", onClick: job.openDraft },
    });
  }
}

function takeEntry(draftId: string): PendingEntry | undefined {
  const entry = pending.get(draftId);

  if (entry === undefined) {
    return undefined;
  }

  clearTimeout(entry.timer);
  clearInterval(entry.interval);
  pending.delete(draftId);

  if (pending.size === 0) {
    document.removeEventListener("visibilitychange", onVisibilityChange);
    globalThis.removeEventListener("pagehide", flushAll);
  }

  return entry;
}

function fire(draftId: string) {
  const entry = takeEntry(draftId);

  if (entry === undefined) {
    return;
  }

  void deliver(entry.job);
}

function flushAll() {
  for (const draftId of pending.keys()) {
    fire(draftId);
  }
}

function onVisibilityChange() {
  if (document.visibilityState === "hidden") {
    flushAll();
  }
}

export function undoPendingSend(draftId: string): boolean {
  const entry = takeEntry(draftId);

  if (entry === undefined) {
    return false;
  }

  toast.dismiss(sendToastId(draftId));

  return true;
}

export function startPendingSend(job: PendingSend) {
  undoPendingSend(job.draftId);

  if (pending.size === 0) {
    document.addEventListener("visibilitychange", onVisibilityChange);
    globalThis.addEventListener("pagehide", flushAll);
  }

  let remaining = undoWindowSeconds;

  const interval = setInterval(() => {
    remaining -= 1;

    if (remaining > 0) {
      showCountdownToast(job, remaining);
    }
  }, secondMs);

  const timer = setTimeout(() => {
    fire(job.draftId);
  }, undoWindowSeconds * secondMs);

  pending.set(job.draftId, { timer, interval, job });
  showCountdownToast(job, remaining);
}
