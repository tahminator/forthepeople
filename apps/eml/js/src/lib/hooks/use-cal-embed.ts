import { useEffect, useRef, useState } from "react";
import { z } from "zod";

import { useMintCalEmbed } from "@/lib/queries/cal";

const loadTimeoutMs = 10_000;

const resizeMessageSchema = z.object({
  source: z.literal("cal-embed"),
  type: z.literal("resize"),
  height: z.number(),
});

const statusMessageSchema = z.object({
  source: z.literal("cal-embed"),
  type: z.literal("status"),
  status: z.enum(["ready", "not_found", "expired", "error"]),
});

interface EmbedFrameState {
  ready: boolean;
  failed: boolean;
  height: number;
  retriedExpired: boolean;
}

function decorateEmbedUrl(
  rawUrl: string | undefined,
  theme: "light" | "dark",
  scale: string | number,
): string | null {
  if (rawUrl === undefined || rawUrl === "") {
    return null;
  }

  try {
    const parsed = new URL(rawUrl);

    parsed.searchParams.set("theme", theme);

    if (scale !== "system") {
      parsed.searchParams.set("scale", String(scale));
    }

    return parsed.toString();
  } catch {
    return rawUrl;
  }
}

function originOf(url: string): string {
  try {
    return new URL(url).origin;
  } catch {
    return "";
  }
}

function processPayload({
  data,
  retriedExpired,
  setState,
  onRetryExpired,
}: {
  data: unknown;
  retriedExpired: boolean;
  setState: React.Dispatch<React.SetStateAction<EmbedFrameState>>;
  onRetryExpired: () => void;
}) {
  const resize = resizeMessageSchema.safeParse(data);

  if (resize.success) {
    setState((prev) => ({ ...prev, height: Math.max(0, resize.data.height) }));

    return;
  }

  const status = statusMessageSchema.safeParse(data);

  if (!status.success) {
    return;
  }

  if (status.data.status === "ready") {
    setState((prev) => ({ ...prev, ready: true, failed: false }));

    return;
  }

  if (status.data.status === "expired" && !retriedExpired) {
    setState((prev) => ({ ...prev, ready: false, retriedExpired: true }));
    onRetryExpired();

    return;
  }

  setState((prev) => ({ ...prev, failed: true }));
}

export function useCalEmbed({
  calUrl,
  icalUid,
  start,
  mailboxId,
  theme,
  scale,
}: {
  calUrl: string;
  icalUid: string;
  start: string;
  mailboxId: string;
  theme: "light" | "dark";
  scale: string | number;
}) {
  const embed = useMintCalEmbed({ icalUid, start, mailboxId, enabled: true });
  const iframeRef = useRef<HTMLIFrameElement>(null);
  const [state, setState] = useState<EmbedFrameState>({
    ready: false,
    failed: false,
    height: 0,
    retriedExpired: false,
  });

  const calOrigin = originOf(calUrl);
  const src = decorateEmbedUrl(embed.data?.url, theme, scale);

  useEffect(() => {
    if (src === null || state.ready || state.failed) {
      return () => {};
    }

    const timer = globalThis.setTimeout(() => {
      setState((prev) => (prev.ready ? prev : { ...prev, failed: true }));
    }, loadTimeoutMs);

    return () => {
      globalThis.clearTimeout(timer);
    };
  }, [src, state.failed, state.ready]);

  useEffect(() => {
    if (calOrigin === "") {
      return () => {};
    }

    const onMessage = (event: MessageEvent) => {
      if (event.origin !== calOrigin || event.source !== iframeRef.current?.contentWindow) {
        return;
      }

      processPayload({
        data: event.data,
        retriedExpired: state.retriedExpired,
        setState,
        onRetryExpired: () => {
          void embed.refetch();
        },
      });
    };

    globalThis.addEventListener("message", onMessage);

    return () => {
      globalThis.removeEventListener("message", onMessage);
    };
  }, [calOrigin, embed, state.retriedExpired]);

  return [
    iframeRef,
    {
      src,
      ready: state.ready,
      failed: state.failed || embed.isError,
      height: state.height,
    },
  ] as const;
}
