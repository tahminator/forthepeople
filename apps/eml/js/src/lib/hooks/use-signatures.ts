import { useSyncExternalStore } from "react";
import { z } from "zod";

import { useMe } from "@forthepeople/platform/lib/queries/me";

const signatureMapSchema = z.record(z.string(), z.string());

const listeners = new Set<() => void>();

const emptySignatures: Record<string, string> = {};

let cachedKey = "";
let cachedRaw: string | null = null;
let cachedValue: Record<string, string> = emptySignatures;

function storageKey(userId: string): string {
  return `eml-signatures:${userId}`;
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

function parseSignatures(raw: string | null): Record<string, string> {
  if (raw === null) {
    return emptySignatures;
  }

  try {
    const parsed = signatureMapSchema.safeParse(JSON.parse(raw));

    return parsed.success ? parsed.data : emptySignatures;
  } catch {
    return emptySignatures;
  }
}

function readSignatures(userId: string): Record<string, string> {
  if (userId === "") {
    return emptySignatures;
  }

  const key = storageKey(userId);
  const raw = globalThis.localStorage.getItem(key);

  if (key === cachedKey && raw === cachedRaw) {
    return cachedValue;
  }

  cachedKey = key;
  cachedRaw = raw;
  cachedValue = parseSignatures(raw);

  return cachedValue;
}

function writeSignature(userId: string, mailboxId: string, signature: string) {
  if (userId === "" || mailboxId === "") {
    return;
  }

  const current = readSignatures(userId);
  const trimmed = signature.trim();
  const entries = Object.entries(current).filter(([id]) => id !== mailboxId);

  if (trimmed !== "") {
    entries.push([mailboxId, trimmed]);
  }

  const next = Object.fromEntries(entries);
  const key = storageKey(userId);

  if (Object.keys(next).length === 0) {
    globalThis.localStorage.removeItem(key);
  } else {
    globalThis.localStorage.setItem(key, JSON.stringify(next));
  }

  notify();
}

function removeAllSignatures(userId: string) {
  if (userId === "") {
    return;
  }

  globalThis.localStorage.removeItem(storageKey(userId));
  notify();
}

export interface SignaturesStore {
  getSignature: (mailboxId: string) => string;
  setSignature: (mailboxId: string, signature: string) => void;
  clearSignatures: () => void;
}

export function useSignatures(): SignaturesStore {
  const me = useMe();
  const userId = me.data?.id ?? "";
  const signatures = useSyncExternalStore(subscribe, () => readSignatures(userId));

  return {
    getSignature: (mailboxId: string) => signatures[mailboxId] ?? "",
    setSignature: (mailboxId: string, signature: string) => {
      writeSignature(userId, mailboxId, signature);
    },
    clearSignatures: () => {
      removeAllSignatures(userId);
    },
  };
}

export function useMailboxSignature(mailboxId: string): string {
  const { getSignature } = useSignatures();

  return getSignature(mailboxId);
}
