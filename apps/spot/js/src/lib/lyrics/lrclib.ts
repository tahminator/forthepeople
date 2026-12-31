import { z } from "zod";

import { ProblemError } from "@forthepeople/ui/lib/errors";

import { parseTimedLines } from "@/lib/lyrics/lines";
import type { LyricLine } from "@/lib/lyrics/lines";
import type { Track } from "@/lib/spotify/models";

const apiUrl = "https://lrclib.net/api";
const longestSongSeconds = 3600;
const closeEnoughSeconds = 3;

const recordSchema = z
  .object({
    duration: z.number().nullish(),
    instrumental: z.boolean().nullish(),
    plainLyrics: z.string().nullish(),
    syncedLyrics: z.string().nullish(),
  })
  .transform((record) => ({
    seconds: record.duration ?? 0,
    instrumental: record.instrumental === true,
    lines: parseTimedLines(record.syncedLyrics ?? ""),
    text: record.plainLyrics?.trim() ?? "",
  }));

type LyricsRecord = z.output<typeof recordSchema>;

export type Lyrics =
  | { kind: "instrumental" }
  | { kind: "none" }
  | { kind: "plain"; text: string }
  | { kind: "timed"; lines: LyricLine[] };

const statusMessages: Partial<Record<number, string>> = {
  429: "LRCLIB is getting too many requests. Try again in a minute.",
};

interface LyricsRequest {
  path: "/get" | "/search";
  query: Record<string, string>;
  signal: AbortSignal;
}

async function request<Schema extends z.ZodType>(
  schema: Schema,
  { path, query, signal }: LyricsRequest,
): Promise<z.output<Schema> | null> {
  const response = await fetch(`${apiUrl}${path}?${new URLSearchParams(query).toString()}`, {
    headers: { "Lrclib-Client": "spot" },
    signal,
  });

  if (response.status === 404) {
    return null;
  }

  if (!response.ok) {
    const detail = statusMessages[response.status] ?? `LRCLIB answered ${String(response.status)}.`;

    throw new ProblemError({ status: response.status, detail }, null);
  }

  return schema.parse(await response.json());
}

function plainTitle(name: string): string {
  const title = name
    .replace(/\s+-\s.*$/u, "")
    .replaceAll(/\s*[([](?:feat|ft|with)\b[^)\]]*[)\]]/giu, "")
    .trim();

  return title === "" ? name : title;
}

function toLyrics(record: LyricsRecord): Lyrics {
  if (record.lines.length > 0) {
    return { kind: "timed", lines: record.lines };
  }

  if (record.text !== "") {
    return { kind: "plain", text: record.text };
  }

  return { kind: record.instrumental ? "instrumental" : "none" };
}

async function searchLyrics(track: Track, artist: string, signal: AbortSignal): Promise<Lyrics[]> {
  const found = await request(z.array(recordSchema), {
    path: "/search",
    query: { track_name: plainTitle(track.name), artist_name: artist },
    signal,
  });

  return (found ?? [])
    .filter(({ seconds }) => Math.abs(seconds - track.durationMs / 1000) <= closeEnoughSeconds)
    .map((record) => toLyrics(record));
}

export async function getLyrics(track: Track, signal: AbortSignal): Promise<Lyrics> {
  const artist = track.artists.at(0)?.name ?? "";
  const seconds = Math.round(track.durationMs / 1000);

  if (artist === "" || seconds < 1 || seconds > longestSongSeconds) {
    return { kind: "none" };
  }

  const exact = await request(recordSchema, {
    path: "/get",
    query: { track_name: track.name, artist_name: artist, duration: String(seconds) },
    signal,
  });
  const best: Lyrics = exact === null ? { kind: "none" } : toLyrics(exact);

  if (best.kind === "timed" || best.kind === "instrumental") {
    return best;
  }

  const others = await searchLyrics(track, artist, signal);

  return (
    others.find(({ kind }) => kind === "timed") ??
    (best.kind === "plain" ? best : others.find(({ kind }) => kind !== "none")) ??
    best
  );
}
