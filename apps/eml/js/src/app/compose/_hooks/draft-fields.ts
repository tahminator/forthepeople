import { fromAddresses, toAddresses } from "@/lib/recipients";
import type { Recipient } from "@/lib/recipients";
import { signatureText } from "@/lib/signatures";
import type { Draft, SaveDraftBody } from "@/lib/types/api";

export interface DraftFields {
  mailboxId: string;
  to: Recipient[];
  cc: Recipient[];
  bcc: Recipient[];
  subject: string;
  html: string;
  text: string;
}

export function initialFields(draft: Draft): DraftFields {
  return {
    mailboxId: draft.mailboxId,
    to: fromAddresses(draft.to),
    cc: fromAddresses(draft.cc),
    bcc: fromAddresses(draft.bcc),
    subject: draft.subject,
    html: draft.bodyHtml,
    text: draft.bodyText,
  };
}

export function isBlank(fields: DraftFields, signature = ""): boolean {
  const sigText = signatureText(signature);
  const text = sigText !== "" && fields.text.trim() === sigText ? "" : fields.text;

  return (
    fields.to.length === 0 &&
    fields.cc.length === 0 &&
    fields.bcc.length === 0 &&
    fields.subject.trim().length === 0 &&
    text.trim().length === 0
  );
}

export function saveBody(version: number, fields: DraftFields): SaveDraftBody {
  return {
    version,
    mailboxId: fields.mailboxId,
    to: toAddresses(fields.to),
    cc: toAddresses(fields.cc),
    bcc: toAddresses(fields.bcc),
    subject: fields.subject,
    bodyHtml: fields.html,
    bodyText: fields.text,
  };
}
