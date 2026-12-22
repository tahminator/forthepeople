import { useContext } from "react";

import { useIsDark } from "@forthepeople/ui/lib/hooks/use-is-dark";
import { SwipeTouchContext } from "@forthepeople/ui/lib/swipe-touch";

import { routeFrameLinks } from "@/lib/frame-links";
import { forwardFrameSwipes } from "@/lib/frame-swipe";
import { useFrameFit } from "@/lib/hooks/use-frame-fit";

const csp =
  "default-src 'none'; img-src 'self' data:; style-src 'unsafe-inline'; font-src data:; form-action 'none'";

const urlPattern = /https?:\/\/[^\s<>"']+/gu;

const trailingPunctuation = /[.,;:!?)\]}]+$/u;

function escapeHtml(text: string): string {
  return text
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;");
}

function linkify(text: string): string {
  return escapeHtml(text).replaceAll(urlPattern, (match) => {
    const trailing = trailingPunctuation.exec(match)?.[0] ?? "";
    const url = match.slice(0, match.length - trailing.length);

    return `<a href="${url}" target="_blank" rel="noopener noreferrer">${url}</a>${trailing}`;
  });
}

function baseStyles(dark: boolean): string {
  const text = dark ? "#f2f2f7" : "#000000";
  const link = dark ? "#0a84ff" : "#0088ff";

  return `
    :root { color-scheme: ${dark ? "dark" : "light"}; }
    html { overflow: hidden; }
    body {
      margin: 0;
      padding: 0;
      display: flow-root;
      color: ${text};
      background: transparent;
      font: 15px/1.45 -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif;
      overflow-wrap: anywhere;
      -webkit-text-size-adjust: 100%;
    }
    a { color: ${link}; }
    img { max-width: 100%; height: auto; }
    pre { white-space: pre-wrap; }
    pre.plain { margin: 0; font: inherit; word-break: break-word; }
    blockquote { margin-left: 0; padding-left: 12px; border-left: 3px solid rgba(128, 128, 128, 0.4); }
  `;
}

export function messageDocument(html: string | null, text: string | null, dark: boolean): string {
  const content = html ?? `<pre class="plain">${linkify(text ?? "")}</pre>`;

  return `<!doctype html><html><head><meta charset="utf-8"><meta http-equiv="Content-Security-Policy" content="${csp}"><meta name="viewport" content="width=device-width, initial-scale=1"><base target="_blank"><style>${baseStyles(dark)}</style></head><body>${content}</body></html>`;
}

interface MessageFrameProps {
  html: string | null;
  text: string | null;
  title: string;
}

export function MessageFrame({ html, text, title }: MessageFrameProps) {
  const dark = useIsDark();
  const { ref, height, onLoad } = useFrameFit();
  const swipe = useContext(SwipeTouchContext);

  return (
    <iframe
      ref={ref}
      title={title}
      sandbox="allow-same-origin allow-popups allow-popups-to-escape-sandbox allow-top-navigation-by-user-activation"
      srcDoc={messageDocument(html, text, dark)}
      onLoad={() => {
        routeFrameLinks(ref.current);
        forwardFrameSwipes(ref.current, swipe);
        onLoad();
      }}
      className="block w-full border-0"
      style={{ height: height ?? 96 }}
    />
  );
}
