import { fetchClient } from "@forthepeople/platform/lib/api/client";
import { ProblemError, problemStatus } from "@forthepeople/ui/lib/errors";

const refreshMarginMs = 60_000;

interface Token {
  value: string;
  expiresAt: number;
}

const state: { token: Token | null; pending: Promise<string> | null; onDisconnect: () => void } = {
  token: null,
  pending: null,
  onDisconnect: () => {},
};

async function requestToken(): Promise<string> {
  const { data, error } = await fetchClient.request("post", "/api/spotify/token");

  if (data === undefined) {
    if (problemStatus(error) === 404) {
      state.onDisconnect();
    }

    throw error instanceof Error
      ? error
      : new ProblemError({ detail: "Couldn’t reach Spotify.", ...error }, null);
  }

  state.token = { value: data.accessToken, expiresAt: Date.parse(data.expiresAt) };

  return data.accessToken;
}

export function getAccessToken(): Promise<string> {
  if (state.token !== null && state.token.expiresAt - Date.now() > refreshMarginMs) {
    return Promise.resolve(state.token.value);
  }

  state.pending ??= requestToken().finally(() => {
    state.pending = null;
  });

  return state.pending;
}

export function forgetAccessToken(): void {
  state.token = null;
}

export function onSpotifyDisconnected(listener: () => void): void {
  state.onDisconnect = listener;
}
