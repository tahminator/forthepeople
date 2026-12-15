import type { Address } from "@/lib/types/api";

export function addressLabel(address: Address): string {
  return address.name === "" ? address.email : address.name;
}

function isMine(address: Address, mine: Set<string>): boolean {
  return mine.has(address.email.toLowerCase());
}

function plural(count: number): string {
  return count === 1 ? "1 other" : `${count} others`;
}

export function recipientSummary(to: Address[], cc: Address[], mine: Set<string>): string {
  const everyone = [...to, ...cc];
  const me = everyone.some((address) => isMine(address, mine));
  const others = everyone.filter((address) => !isMine(address, mine));
  const [first] = others;

  if (first === undefined) {
    return me ? "to me" : "to undisclosed recipients";
  }

  if (me) {
    return `to me and ${plural(others.length)}`;
  }

  const rest = others.length - 1;

  return rest === 0 ? `to ${addressLabel(first)}` : `to ${addressLabel(first)} and ${plural(rest)}`;
}

export function senderLabel(from: Address): string {
  return addressLabel(from);
}

export function sentRecipients(to: Address[]): string {
  const [first] = to;

  if (first === undefined) {
    return "To: undisclosed recipients";
  }

  return to.length === 1
    ? `To: ${addressLabel(first)}`
    : `To: ${addressLabel(first)} +${to.length - 1}`;
}

export function formatAddresses(addresses: Address[]): string {
  return addresses
    .map((address) => (address.name === "" ? address.email : `${address.name} <${address.email}>`))
    .join(", ");
}

export interface Recipient {
  name: string;
  email: string;
  valid: boolean;
}

const emailPattern = /^[^\s@<>(),;:"[\]\\]+@[^\s@<>(),;:"[\]\\]+\.[^\s@<>(),;:"[\]\\.]{2,}$/u;

const namedPattern = /^(?<name>.*?)\s*<(?<email>[^<>]*)>$/u;

const separators = new Set([",", ";", "\n", "\r"]);

export function isValidEmail(email: string): boolean {
  return emailPattern.test(email);
}

function splitParts(text: string): string[] {
  const parts: string[] = [];
  let current = "";
  let quoted = false;
  let bracketed = false;

  for (const char of text) {
    if (char === '"') {
      quoted = !quoted;
    } else if (char === "<" || char === ">") {
      bracketed = char === "<";
    }

    if (!quoted && !bracketed && separators.has(char)) {
      parts.push(current);
      current = "";
    } else {
      current += char;
    }
  }

  return [...parts, current].map((part) => part.trim()).filter((part) => part.length > 0);
}

function unquote(name: string): string {
  return name
    .trim()
    .replace(/^"(?<inner>.*)"$/u, "$<inner>")
    .trim();
}

export function makeRecipient(name: string, email: string): Recipient {
  const trimmed = email.trim();

  return { name: unquote(name), email: trimmed, valid: isValidEmail(trimmed) };
}

function parsePart(part: string): Recipient[] {
  const named = namedPattern.exec(part);

  if (named?.groups !== undefined) {
    return [makeRecipient(named.groups["name"] ?? "", named.groups["email"] ?? "")];
  }

  return part
    .split(/\s+/u)
    .filter((token) => token.length > 0)
    .map((token) => makeRecipient("", token));
}

export function parseRecipients(text: string): Recipient[] {
  return splitParts(text).flatMap((part) => parsePart(part));
}

export function canCommitOnSpace(text: string): boolean {
  const trimmed = text.trim();

  return trimmed.length > 0 && !text.includes("<") && !text.includes('"') && isValidEmail(trimmed);
}

export function isSettled(text: string): boolean {
  const quotes = text.split('"').length - 1;

  return quotes % 2 === 0 && text.lastIndexOf("<") <= text.lastIndexOf(">");
}

export function addRecipients(current: Recipient[], added: Recipient[]): Recipient[] {
  const seen = new Set(current.map((recipient) => recipient.email.toLowerCase()));
  const next = [...current];

  for (const recipient of added) {
    const key = recipient.email.toLowerCase();

    if (!seen.has(key)) {
      seen.add(key);
      next.push(recipient);
    }
  }

  return next;
}

export function recipientLabel(recipient: { name: string; email: string }): string {
  return recipient.name.length > 0 ? recipient.name : recipient.email;
}

export function fromAddresses(addresses: Address[]): Recipient[] {
  return addresses.map((address) => makeRecipient(address.name, address.email));
}

export function toAddresses(recipients: Recipient[]): Address[] {
  return recipients
    .filter((recipient) => recipient.valid)
    .map((recipient) => ({ name: recipient.name, email: recipient.email }));
}

export function formatRecipientList(addresses: Address[]): string {
  return addresses.map((address) => recipientLabel(address)).join(", ");
}
