import { useQuery } from "@tanstack/react-query";

import { ProblemError } from "@forthepeople/ui/lib/errors";

import { attachmentPreviewHref } from "@/lib/mail-folders";

export const attachmentTextLimit = 256 * 1024;

export interface AttachmentText {
  text: string;
  truncated: boolean;
}

interface Prefix {
  text: string;
  bytes: number;
}

async function readPrefix(
  reader: ReadableStreamDefaultReader<Uint8Array>,
  decoder: TextDecoder,
  prefix: Prefix,
): Promise<AttachmentText> {
  if (prefix.bytes > attachmentTextLimit) {
    await reader.cancel();

    return { text: prefix.text, truncated: true };
  }

  const chunk = await reader.read();

  if (chunk.done) {
    return { text: prefix.text + decoder.decode(), truncated: false };
  }

  const part = chunk.value.subarray(0, attachmentTextLimit - prefix.bytes);

  return readPrefix(reader, decoder, {
    text: prefix.text + decoder.decode(part, { stream: true }),
    bytes: prefix.bytes + chunk.value.byteLength,
  });
}

async function fetchAttachmentText(
  href: string,
  signal: AbortSignal,
): Promise<AttachmentText | null> {
  const response = await fetch(href, { credentials: "same-origin", signal });

  if (!response.ok) {
    throw new ProblemError({ status: response.status, title: response.statusText }, null);
  }

  const contentType = response.headers.get("Content-Type") ?? "";

  if (!contentType.startsWith("text/plain")) {
    await response.body?.cancel();

    return null;
  }

  if (response.body === null) {
    return { text: "", truncated: false };
  }

  return readPrefix(response.body.getReader(), new TextDecoder(), { text: "", bytes: 0 });
}

export function useAttachmentText(messageId: string, attachmentId: string) {
  const href = attachmentPreviewHref(messageId, attachmentId);

  return useQuery({
    queryKey: ["attachment-text", messageId, attachmentId],
    queryFn: ({ signal }) => fetchAttachmentText(href, signal),
    staleTime: Infinity,
  });
}
