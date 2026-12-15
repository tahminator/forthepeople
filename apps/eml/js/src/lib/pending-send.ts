import { toast } from "sonner";

import { errorMessage } from "@/lib/errors";

const undoWindowMs = 5000;

const resultDurationMs = 4000;

interface PendingSend {
  draftId: string;
  send: () => Promise<unknown>;
  openDraft: () => void;
}

const pending = new Map<string, { timer: ReturnType<typeof setTimeout>; job: PendingSend }>();

function toastId(draftId: string): string {
  return `send-${draftId}`;
}

async function deliver(job: PendingSend) {
  const id = toastId(job.draftId);

  toast.loading("Sending…", { id, duration: Infinity });

  try {
    await job.send();

    toast.success("Sent", { id, duration: resultDurationMs });
  } catch (error) {
    toast.error("Couldn’t send", {
      id,
      description: errorMessage(error),
      duration: Infinity,
      action: { label: "Edit draft", onClick: job.openDraft },
    });
  }
}

function fire(draftId: string) {
  const entry = pending.get(draftId);

  if (entry === undefined) {
    return;
  }

  clearTimeout(entry.timer);
  pending.delete(draftId);

  void deliver(entry.job);
}

function fireAll() {
  if (document.visibilityState === "hidden") {
    for (const draftId of pending.keys()) {
      fire(draftId);
    }
  }
}

export function undoPendingSend(draftId: string): boolean {
  const entry = pending.get(draftId);

  if (entry === undefined) {
    return false;
  }

  clearTimeout(entry.timer);
  pending.delete(draftId);
  toast.dismiss(toastId(draftId));

  return true;
}

export function startPendingSend(job: PendingSend) {
  undoPendingSend(job.draftId);

  const timer = setTimeout(() => {
    fire(job.draftId);
  }, undoWindowMs);

  if (pending.size === 0) {
    document.addEventListener("visibilitychange", fireAll);
  }

  pending.set(job.draftId, { timer, job });

  toast("Message queued", {
    id: toastId(job.draftId),
    description: "Sending in 5 seconds",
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
