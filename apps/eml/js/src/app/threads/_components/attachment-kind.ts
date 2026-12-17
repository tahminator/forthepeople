import { FileIcon, FileImageIcon, FileMusicIcon, FilePlayIcon, FileTextIcon } from "lucide-react";
import type { LucideIcon } from "lucide-react";

import { formatBytes } from "@forthepeople/ui/lib/file-size";

import type { MessageAttachment } from "@/lib/types/api";

export type AttachmentKind = "image" | "pdf" | "video" | "audio" | "text" | "file";

function kinds(kind: AttachmentKind, keys: string[]): [string, AttachmentKind][] {
  return keys.map((key) => [key, kind]);
}

const typeKinds = new Map<string, AttachmentKind>([
  ...kinds("image", [
    "image/png",
    "image/jpeg",
    "image/jpg",
    "image/gif",
    "image/webp",
    "image/bmp",
    "image/avif",
    "image/x-icon",
    "image/vnd.microsoft.icon",
  ]),
  ...kinds("pdf", ["application/pdf"]),
  ...kinds("video", ["video/mp4", "video/webm", "video/ogg"]),
  ...kinds("audio", [
    "audio/mpeg",
    "audio/mp3",
    "audio/wav",
    "audio/wave",
    "audio/x-wav",
    "audio/ogg",
    "audio/opus",
    "application/ogg",
  ]),
  ...kinds("text", [
    "application/json",
    "application/xml",
    "application/javascript",
    "application/x-sh",
    "application/yaml",
    "application/x-yaml",
    "application/toml",
    "application/sql",
    "application/ics",
    "image/svg+xml",
    "message/rfc822",
  ]),
]);

const extensionKinds = new Map<string, AttachmentKind>([
  ...kinds("image", ["png", "jpg", "jpeg", "gif", "webp", "bmp", "avif", "ico"]),
  ...kinds("pdf", ["pdf"]),
  ...kinds("video", ["mp4", "m4v", "webm", "ogv"]),
  ...kinds("audio", ["mp3", "wav", "ogg", "oga", "opus"]),
  ...kinds("text", [
    "txt",
    "text",
    "md",
    "markdown",
    "csv",
    "tsv",
    "log",
    "json",
    "xml",
    "html",
    "htm",
    "svg",
    "ics",
    "vcf",
    "yaml",
    "yml",
    "toml",
    "ini",
    "conf",
    "cfg",
    "env",
    "sql",
    "sh",
    "js",
    "mjs",
    "ts",
    "tsx",
    "jsx",
    "css",
    "go",
    "py",
    "rb",
    "rs",
    "java",
    "kt",
    "swift",
    "c",
    "h",
    "cpp",
    "eml",
  ]),
]);

export const attachmentKindIcons: Record<AttachmentKind, LucideIcon> = {
  image: FileImageIcon,
  pdf: FileTextIcon,
  video: FilePlayIcon,
  audio: FileMusicIcon,
  text: FileTextIcon,
  file: FileIcon,
};

function fileExtension(filename: string): string {
  const dot = filename.lastIndexOf(".");

  return dot > 0 ? filename.slice(dot + 1).toLowerCase() : "";
}

export function attachmentKind(attachment: MessageAttachment): AttachmentKind {
  const mimeType = attachment.mimeType.toLowerCase().split(";")[0]?.trim() ?? "";
  const byType = typeKinds.get(mimeType) ?? (mimeType.startsWith("text/") ? "text" : undefined);

  return byType ?? extensionKinds.get(fileExtension(attachment.filename)) ?? "file";
}

export function attachmentSummary(attachment: MessageAttachment): string {
  const extension = fileExtension(attachment.filename);
  const subtype = attachment.mimeType.split("/")[1]?.split(";")[0] ?? "";
  const label = extension.length > 0 && extension.length <= 8 ? extension : subtype;
  const size = formatBytes(attachment.sizeBytes);

  return label.length > 0 && label !== "octet-stream" ? `${label.toUpperCase()} · ${size}` : size;
}
