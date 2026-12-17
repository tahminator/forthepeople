import { useCallback, useEffect, useLayoutEffect, useRef, useState } from "react";
import type { RefObject } from "react";
import { z } from "zod";

import { fetchEmbedEvent, respondEmbedEvent } from "@/lib/queries/embed";
import type { EmbedEvent, RsvpStatus } from "@/lib/types/api";

const refreshIntervalMs = 30_000;
const tokenOriginSchema = z.record(z.string(), z.unknown());
const expiredSchema = z.object({ status: z.string().optional() });

type EmbedStatus = "ready" | "not_found" | "expired" | "error";

function decodeTokenOrigin(token: string): string {
  const parts = token.split(".");
  const [, payload] = parts;

  if (parts.length !== 3 || payload === undefined || payload === "") {
    return "";
  }

  try {
    const normalized = payload.replaceAll("-", "+").replaceAll("_", "/");
    const json: unknown = JSON.parse(globalThis.atob(normalized));
    const parsed = tokenOriginSchema.safeParse(json);
    const origin = parsed.success ? parsed.data["o"] : undefined;

    return typeof origin === "string" ? origin : "";
  } catch {
    return "";
  }
}

function readTokenFromHash(): string {
  const rawHash = globalThis.location.hash;
  const params = new URLSearchParams(rawHash.startsWith("#") ? rawHash.slice(1) : rawHash);
  const token = params.get("token") ?? "";

  if (rawHash !== "") {
    globalThis.history.replaceState(
      null,
      "",
      `${globalThis.location.pathname}${globalThis.location.search}`,
    );
  }

  return token;
}

function postEmbedMessage(targetOrigin: string, payload: Record<string, unknown>) {
  if (targetOrigin === "" || globalThis.parent === globalThis.window) {
    return;
  }

  globalThis.parent.postMessage({ source: "cal-embed", ...payload }, targetOrigin);
}

function mapFailureStatus(status: number, errorBody: unknown): EmbedStatus {
  if (status === 404) {
    return "not_found";
  }

  if (status === 401) {
    const parsed = expiredSchema.safeParse(errorBody);

    if (parsed.success && parsed.data.status === "expired") {
      return "expired";
    }
  }

  return "error";
}

function useEmbedAppearance() {
  useLayoutEffect(() => {
    const params = new URLSearchParams(globalThis.location.search);
    const theme = params.get("theme");
    const scale = Number(params.get("scale"));
    const root = globalThis.document.documentElement;
    const dark =
      theme === "dark" ||
      (theme !== "light" && globalThis.matchMedia("(prefers-color-scheme: dark)").matches);

    root.classList.toggle("dark", dark);
    root.style.colorScheme = dark ? "dark" : "light";

    if (Number.isFinite(scale) && scale >= 0.5 && scale <= 2) {
      root.style.setProperty("--type-scale", String(scale));
    }
  }, []);
}

function useEmbedRefresh(load: () => Promise<void>) {
  useEffect(() => {
    const initial = globalThis.setTimeout(() => {
      void load();
    }, 0);

    const timer = globalThis.setInterval(() => {
      if (globalThis.document.visibilityState === "visible") {
        void load();
      }
    }, refreshIntervalMs);

    const onVisibility = () => {
      if (globalThis.document.visibilityState === "visible") {
        void load();
      }
    };

    globalThis.document.addEventListener("visibilitychange", onVisibility);

    return () => {
      globalThis.clearTimeout(initial);
      globalThis.clearInterval(timer);
      globalThis.document.removeEventListener("visibilitychange", onVisibility);
    };
  }, [load]);
}

function useEmbedResize(
  boxRef: RefObject<HTMLDivElement | null>,
  parentOrigin: string | undefined,
) {
  useEffect(() => {
    const node = boxRef.current;

    if (node === null || parentOrigin === undefined) {
      return () => {};
    }

    const sendSize = () => {
      postEmbedMessage(parentOrigin, {
        type: "resize",
        height: Math.ceil(node.getBoundingClientRect().height),
      });
    };

    sendSize();

    const observer = new ResizeObserver(sendSize);

    observer.observe(node);

    return () => {
      observer.disconnect();
    };
  }, [boxRef, parentOrigin]);
}

export function useEmbedSession() {
  useEmbedAppearance();

  const [state, setState] = useState<{
    token: string;
    fallbackOrigin: string;
    data: EmbedEvent | null;
    responding: boolean;
  }>(() => {
    const token = readTokenFromHash();

    return { token, fallbackOrigin: decodeTokenOrigin(token), data: null, responding: false };
  });

  const boxRef = useRef<HTMLDivElement>(null);
  const lastStatusRef = useRef<EmbedStatus | null>(null);

  const reportStatus = useCallback(
    (origin: string, next: EmbedStatus) => {
      if (lastStatusRef.current === next && next === "ready") {
        return;
      }

      lastStatusRef.current = next;
      postEmbedMessage(origin === "" ? state.fallbackOrigin : origin, {
        type: "status",
        status: next,
      });
    },
    [state.fallbackOrigin],
  );

  const load = useCallback(async () => {
    if (state.token === "") {
      postEmbedMessage(state.fallbackOrigin, { type: "status", status: "error" });

      return;
    }

    try {
      const result = await fetchEmbedEvent(state.token);

      if (result.data !== undefined) {
        const loaded = result.data;

        setState((prev) => ({ ...prev, data: loaded }));
        reportStatus(loaded.parentOrigin, "ready");

        return;
      }

      reportStatus(state.fallbackOrigin, mapFailureStatus(result.response.status, result.error));
    } catch {
      reportStatus(state.fallbackOrigin, "error");
    }
  }, [reportStatus, state.fallbackOrigin, state.token]);

  useEmbedRefresh(load);
  useEmbedResize(boxRef, state.data?.parentOrigin);

  const onRespond = async (status: RsvpStatus, comment: string) => {
    if (state.token === "" || state.responding) {
      return;
    }

    setState((prev) => ({ ...prev, responding: true }));

    try {
      const result = await respondEmbedEvent(state.token, status, comment);

      if (result.data !== undefined) {
        const updated = result.data;

        setState((prev) => ({ ...prev, data: updated }));
        reportStatus(updated.parentOrigin, "ready");
      }
    } finally {
      setState((prev) => ({ ...prev, responding: false }));
    }
  };

  return { boxRef, data: state.data, responding: state.responding, onRespond };
}
