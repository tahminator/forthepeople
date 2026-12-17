import { z } from "zod";

import type { Address } from "@/lib/types/api";

export type SenderLogoStatus = "unknown" | "logo" | "icon" | "none";

const storageKey = "eml:sender-logos";
const maxEntries = 600;
const hitTtl = 7 * 24 * 60 * 60 * 1000;
const missTtl = 12 * 60 * 60 * 1000;
const smallIconPixels = 64;
const refreshAfter = 24 * 60 * 60 * 1000;

const entrySchema = z.tuple([z.enum(["logo", "icon", "none"]), z.number()]);
const storeSchema = z.record(z.string(), entrySchema);

type Entry = z.infer<typeof entrySchema>;

const listeners = new Set<() => void>();

let snapshot: { raw: string | null; entries: Record<string, Entry> } | null = null;

function readRaw(): string | null {
  try {
    return globalThis.localStorage.getItem(storageKey);
  } catch {
    return null;
  }
}

function parseEntries(raw: string | null): Record<string, Entry> {
  if (raw === null) {
    return {};
  }

  try {
    const parsed = storeSchema.safeParse(JSON.parse(raw));

    return parsed.success ? parsed.data : {};
  } catch {
    return {};
  }
}

function readEntries(): Record<string, Entry> {
  const raw = readRaw();

  if (snapshot?.raw !== raw) {
    snapshot = { raw, entries: parseEntries(raw) };
  }

  return snapshot.entries;
}

export function subscribeSenderLogos(onChange: () => void): () => void {
  listeners.add(onChange);
  globalThis.addEventListener("storage", onChange);

  return () => {
    listeners.delete(onChange);
    globalThis.removeEventListener("storage", onChange);
  };
}

export function senderLogoStatus(domain: string, now: number): SenderLogoStatus {
  const entry = readEntries()[domain];

  if (entry === undefined) {
    return "unknown";
  }

  const [status, savedAt] = entry;
  const ttl = status === "none" ? missTtl : hitTtl;

  return now - savedAt < ttl ? status : "unknown";
}

function saveStatus(domain: string, status: Exclude<SenderLogoStatus, "unknown">) {
  const current = readEntries()[domain];

  if (current?.[0] === status && Date.now() - current[1] < refreshAfter) {
    return;
  }

  const entries = Object.entries(readEntries()).filter(([key]) => key !== domain);

  entries.push([domain, [status, Date.now()]]);
  entries.sort(([, left], [, right]) => right[1] - left[1]);

  const raw = JSON.stringify(Object.fromEntries(entries.slice(0, maxEntries)));

  try {
    globalThis.localStorage.setItem(storageKey, raw);
  } catch {
    return;
  }

  for (const listener of listeners) {
    listener();
  }
}

export function recordSenderLogoLoad(domain: string, image: HTMLImageElement) {
  saveStatus(domain, image.naturalWidth < smallIconPixels ? "icon" : "logo");
}

export function recordSenderLogoMissing(domain: string) {
  saveStatus(domain, "none");
}

export function senderLogoUrl(domain: string): string {
  return `/api/sender-logos/${encodeURIComponent(domain)}`;
}

export function senderDomain(address: Address | undefined): string {
  const email = address?.email.trim().toLowerCase() ?? "";
  const at = email.lastIndexOf("@");
  const domain = at === -1 ? "" : email.slice(at + 1);

  return /^[a-z0-9.-]+\.[a-z][a-z0-9-]+$/u.test(domain) ? domain : "";
}

export function senderInitials(address: Address | undefined): string {
  const name = address?.name.trim() ?? "";
  const source = name === "" ? (address?.email.split("@")[0] ?? "") : name;
  const words = source
    .replaceAll(/["'()[\]<>]/gu, "")
    .split(/[\s._-]+/u)
    .filter((word) => /\p{L}|\p{N}/u.test(word));
  const letters = words.length > 1 ? [words[0], words.at(-1)] : [words[0]];

  return letters
    .map((word) => /[\p{L}\p{N}]/u.exec(word ?? "")?.[0] ?? "")
    .join("")
    .toLocaleUpperCase();
}

const avatarColors = [
  "bg-chart-1",
  "bg-chart-3",
  "bg-chart-4",
  "bg-chart-5",
  "bg-success",
  "bg-chart-2",
] as const;

export function senderColorClass(address: Address | undefined): string {
  const key = (address?.email ?? "").toLowerCase();
  let hash = 0;

  for (const char of key) {
    hash = (hash * 31 + (char.codePointAt(0) ?? 0)) % 2_147_483_647;
  }

  return avatarColors[hash % avatarColors.length] ?? "bg-chart-2";
}
