import { z } from "zod";

const storageKey = "spot-play-log";
const longestLog = 20;

const playSchema = z.object({ startedAt: z.number(), likedUris: z.array(z.string()) });

export type LoggedPlay = z.output<typeof playSchema>;

const listeners = new Set<() => void>();

function savedPlays(): LoggedPlay[] {
  try {
    return z.array(playSchema).parse(JSON.parse(localStorage.getItem(storageKey) ?? "[]"));
  } catch {
    return [];
  }
}

let plays = savedPlays();

function change(next: LoggedPlay[]): void {
  plays = next;

  for (const listener of listeners) {
    listener();
  }
}

export function subscribeToPlays(listener: () => void): () => void {
  listeners.add(listener);

  return () => {
    listeners.delete(listener);
  };
}

export function loggedPlays(): LoggedPlay[] {
  return plays;
}

export function logPlay(play: LoggedPlay): void {
  change([play, ...plays].slice(0, longestLog));

  try {
    localStorage.setItem(storageKey, JSON.stringify(plays));
  } catch {
    localStorage.removeItem(storageKey);
  }
}

export function forgetPlays(): void {
  localStorage.removeItem(storageKey);
  change([]);
}
