import { z } from "zod";

import { ProblemError } from "@forthepeople/ui/lib/errors";

const problemSchema = z.object({ status: z.number(), detail: z.string() });

const sessionSchema = z.object({
  status: z.enum(["signed_out", "waiting", "signed_in"]),
  error: z.string().optional(),
  clientId: z.string(),
  redirectUri: z.string(),
});

const tokenSchema = z.object({ accessToken: z.string() });

export type Session = z.infer<typeof sessionSchema>;

async function request(method: string, path: string, body?: object): Promise<Response> {
  const response = await fetch(path, {
    method,
    ...(body === undefined
      ? {}
      : { body: JSON.stringify(body), headers: { "Content-Type": "application/json" } }),
  });

  if (!response.ok) {
    const problem = problemSchema.safeParse(await response.json().catch(() => null));

    throw new ProblemError(problem.data ?? { status: response.status }, null);
  }

  return response;
}

export async function getSession(): Promise<Session> {
  const response = await request("GET", "/api/session");

  return sessionSchema.parse(await response.json());
}

export async function signIn(clientId: string): Promise<void> {
  await request("POST", "/api/session", { clientId });
}

export async function signOut(): Promise<void> {
  await request("DELETE", "/api/session");
}

export async function getAccessToken(): Promise<string> {
  const response = await request("POST", "/api/token");

  return tokenSchema.parse(await response.json()).accessToken;
}

export async function playTrack(deviceId: string, track: string): Promise<void> {
  await request("POST", "/api/play", { deviceId, track });
}

export async function copyText(text: string): Promise<void> {
  await request("POST", "/api/clipboard", { text });
}
