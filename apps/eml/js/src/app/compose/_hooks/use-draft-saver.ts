import { useRef, useState } from "react";
import type { Dispatch, SetStateAction } from "react";

import { useLifecycle } from "@forthepeople/ui/lib/hooks/use-lifecycle";

import { initialFields, saveBody } from "@/app/compose/_hooks/draft-fields";
import type { DraftFields } from "@/app/compose/_hooks/draft-fields";
import { isDraftConflict, useSaveDraft } from "@/lib/queries/drafts";
import type { Draft } from "@/lib/types/api";

export type SaveState = "saved" | "saving" | "retrying";

interface Machine {
  fields: DraftFields;
  version: number;
  dirty: boolean;
  conflict: boolean;
  disposed: boolean;
  attempts: number;
  inFlight: Promise<boolean> | null;
  timer: ReturnType<typeof setTimeout> | undefined;
}

interface SaverView {
  status: SaveState;
  conflict: boolean;
}

const autosaveMs = 2000;

const maxBackoffMs = 30_000;

function createMachine(draft: Draft): Machine {
  return {
    fields: initialFields(draft),
    version: draft.version,
    dirty: false,
    conflict: false,
    disposed: false,
    attempts: 0,
    inFlight: null,
    timer: undefined,
  };
}

function resumeMachine(state: Machine, latest: Draft, mine: DraftFields | null) {
  state.version = latest.version;
  state.conflict = false;
  state.attempts = 0;
  state.fields = mine ?? initialFields(latest);
  state.dirty = mine !== null;
}

function recordFailure(state: Machine, error: unknown): boolean {
  state.dirty = true;

  if (isDraftConflict(error)) {
    state.conflict = true;

    return true;
  }

  state.attempts += 1;

  return false;
}

function backoffMs(attempts: number): number {
  return Math.min(autosaveMs * 2 ** attempts, maxBackoffMs);
}

function markMachine(state: Machine, fields: DraftFields) {
  state.fields = fields;
  state.dirty = true;
}

function disposeMachine(state: Machine) {
  state.disposed = true;
  clearTimeout(state.timer);
}

function isDirty(machine: Machine): boolean {
  return machine.dirty;
}

type SetView = Dispatch<SetStateAction<SaverView>>;

function useSaveLoop(draft: Draft, setView: SetView) {
  const save = useSaveDraft();
  const machine = useRef(createMachine(draft));
  const draftId = draft.id;

  const show = (status: SaveState) => {
    setView((current) => ({ ...current, status }));
  };

  const schedule = (delay: number) => {
    clearTimeout(machine.current.timer);

    machine.current.timer = setTimeout(() => {
      void persist();
    }, delay);
  };

  const failed = (error: unknown) => {
    if (recordFailure(machine.current, error)) {
      setView((current) => ({ ...current, conflict: true }));
    } else {
      show("retrying");
      schedule(backoffMs(machine.current.attempts));
    }
  };

  const attempt = async (): Promise<boolean> => {
    const state = machine.current;
    const { fields } = state;

    state.dirty = false;
    show("saving");

    try {
      const saved = await save.mutateAsync({
        params: { path: { draftId } },
        body: saveBody(state.version, fields),
      });

      state.version = saved.version;
      state.attempts = 0;
      show(isDirty(state) ? "saving" : "saved");

      return true;
    } catch (error) {
      failed(error);

      return false;
    } finally {
      state.inFlight = null;
    }
  };

  async function persist(): Promise<boolean> {
    const state = machine.current;

    if (state.inFlight !== null) {
      await state.inFlight;

      return persist();
    }

    if (state.disposed || state.conflict || !isDirty(state)) {
      return !state.disposed && !state.conflict;
    }

    state.inFlight = attempt();

    const saved = await state.inFlight;

    return saved && isDirty(state) ? persist() : saved;
  }

  const flush = () => {
    clearTimeout(machine.current.timer);

    return persist();
  };

  return { machine, show, schedule, flush };
}

export function useDraftSaver(draft: Draft) {
  const [view, setView] = useState<SaverView>({ status: "saved", conflict: false });
  const { machine, show, schedule, flush } = useSaveLoop(draft, setView);

  useLifecycle({
    onHide: () => {
      void flush();
    },
    onUnmount: () => {
      void flush();
    },
  });

  return {
    ...view,
    flush,
    mark: (fields: DraftFields) => {
      markMachine(machine.current, fields);
      show("saving");

      if (!machine.current.conflict) {
        schedule(autosaveMs);
      }
    },
    dispose: () => {
      disposeMachine(machine.current);
    },
    resume: (latest: Draft, mine: DraftFields | null) => {
      resumeMachine(machine.current, latest, mine);
      setView({ status: mine === null ? "saved" : "saving", conflict: false });

      return mine === null ? Promise.resolve(true) : flush();
    },
  };
}
