import { z } from "zod";

import { ProblemError } from "@forthepeople/ui/lib/errors";

import { delay } from "@/lib/delay";
import { forgetAccessToken, getAccessToken } from "@/lib/spotify/token";

const apiUrl = "https://api.spotify.com/v1";
const longestWaitSeconds = 5;

export type Query = Record<string, string | number | undefined>;

interface RequestOptions {
  method?: "DELETE" | "GET" | "POST" | "PUT";
  query?: Query;
  body?: unknown;
  signal?: AbortSignal | undefined;
}

const problemSchema = z.object({
  error: z.object({ message: z.string().optional(), reason: z.string().optional() }),
});

const reasonMessages: Partial<Record<string, string>> = {
  PREMIUM_REQUIRED: "Playing music needs Spotify Premium.",
  NO_ACTIVE_DEVICE: "Nothing is playing on any of your devices.",
};

const statusMessages: Partial<Record<number, string>> = {
  401: "Spotify didn’t accept the sign-in. Disconnect and connect it again in Settings.",
  403: "Spotify doesn’t allow this for your account.",
  404: "Spotify couldn’t find this.",
  429: "Spotify is getting too many requests. Try again in a minute.",
};

function buildUrl(path: string, query: Query = {}): string {
  const url = new URL(`${apiUrl}${path}`);

  for (const [key, value] of Object.entries(query)) {
    if (value !== undefined) {
      url.searchParams.set(key, String(value));
    }
  }

  return url.toString();
}

async function send(path: string, options: RequestOptions): Promise<Response> {
  const token = await getAccessToken();

  return fetch(buildUrl(path, options.query), {
    method: options.method ?? "GET",
    headers: {
      Authorization: `Bearer ${token}`,
      ...(options.body === undefined ? {} : { "Content-Type": "application/json" }),
    },
    ...(options.body === undefined ? {} : { body: JSON.stringify(options.body) }),
    ...(options.signal === undefined ? {} : { signal: options.signal }),
  });
}

function retryAfter(response: Response): number | null {
  const seconds = Number(response.headers.get("Retry-After") ?? Number.NaN);

  return Number.isFinite(seconds) ? seconds : null;
}

async function toProblem(response: Response): Promise<ProblemError> {
  const body: unknown = await response.json().catch(() => null);
  const problem = problemSchema.safeParse(body).data?.error;
  const detail =
    reasonMessages[problem?.reason ?? ""] ??
    statusMessages[response.status] ??
    problem?.message ??
    `Spotify answered ${String(response.status)}.`;

  return new ProblemError(
    { status: response.status === 401 ? 424 : response.status, detail },
    retryAfter(response),
  );
}

async function sendWithRetry(path: string, options: RequestOptions): Promise<Response> {
  const response = await send(path, options);

  if (response.status === 401) {
    forgetAccessToken();

    return send(path, options);
  }

  const seconds = response.status === 429 ? retryAfter(response) : null;

  if (seconds !== null && seconds <= longestWaitSeconds) {
    await delay(seconds * 1000);

    return send(path, options);
  }

  return response;
}

export async function spotifySend(path: string, options: RequestOptions): Promise<void> {
  const response = await sendWithRetry(path, options);

  if (!response.ok) {
    throw await toProblem(response);
  }
}

export async function spotifyFind<Schema extends z.ZodType>(
  schema: Schema,
  path: string,
  options: RequestOptions = {},
): Promise<z.output<Schema> | null> {
  const response = await sendWithRetry(path, options);

  if (!response.ok) {
    throw await toProblem(response);
  }

  const text = response.status === 204 ? "" : await response.text();

  return text === "" ? null : schema.parse(JSON.parse(text));
}

export async function spotifyGet<Schema extends z.ZodType>(
  schema: Schema,
  path: string,
  options: RequestOptions = {},
): Promise<z.output<Schema>> {
  const found = await spotifyFind(schema, path, options);

  if (found === null) {
    throw new ProblemError({ status: 502, detail: "Spotify sent an empty answer." }, null);
  }

  return found;
}
