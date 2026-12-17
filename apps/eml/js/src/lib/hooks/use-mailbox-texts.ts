import { useSyncExternalStore } from "react";
import { z } from "zod";

import { useMe } from "@forthepeople/platform/lib/queries/me";

const textMapSchema = z.record(z.string(), z.string());

const listeners = new Set<() => void>();

const emptyTexts: Record<string, string> = {};

const cache = new Map<string, { raw: string | null; value: Record<string, string> }>();

function storageKey(prefix: string, userId: string): string {
  return userId === "" ? "" : `${prefix}:${userId}`;
}

function notify() {
  for (const listener of listeners) {
    listener();
  }
}

function subscribe(onChange: () => void): () => void {
  listeners.add(onChange);
  globalThis.addEventListener("storage", onChange);

  return () => {
    listeners.delete(onChange);
    globalThis.removeEventListener("storage", onChange);
  };
}

function parseTexts(raw: string | null): Record<string, string> {
  if (raw === null) {
    return emptyTexts;
  }

  try {
    const parsed = textMapSchema.safeParse(JSON.parse(raw));

    return parsed.success ? parsed.data : emptyTexts;
  } catch {
    return emptyTexts;
  }
}

function readTexts(key: string): Record<string, string> {
  if (key === "") {
    return emptyTexts;
  }

  const raw = globalThis.localStorage.getItem(key);
  const cached = cache.get(key);

  if (cached?.raw === raw) {
    return cached.value;
  }

  const value = parseTexts(raw);

  cache.set(key, { raw, value });

  return value;
}

function writeText(key: string, mailboxId: string, text: string) {
  if (key === "" || mailboxId === "") {
    return;
  }

  const current = readTexts(key);
  const trimmed = text.trim();
  const entries = Object.entries(current).filter(([id]) => id !== mailboxId);

  if (trimmed !== "") {
    entries.push([mailboxId, trimmed]);
  }

  const next = Object.fromEntries(entries);

  if (Object.keys(next).length === 0) {
    globalThis.localStorage.removeItem(key);
  } else {
    globalThis.localStorage.setItem(key, JSON.stringify(next));
  }

  notify();
}

export interface MailboxTexts {
  getText: (mailboxId: string) => string;
  setText: (mailboxId: string, text: string) => void;
}

export function useMailboxTexts(prefix: string): MailboxTexts {
  const me = useMe();
  const key = storageKey(prefix, me.data?.id ?? "");
  const texts = useSyncExternalStore(subscribe, () => readTexts(key));

  return {
    getText: (mailboxId: string) => texts[mailboxId] ?? "",
    setText: (mailboxId: string, text: string) => {
      writeText(key, mailboxId, text);
    },
  };
}
