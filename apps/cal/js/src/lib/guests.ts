import type { Guest } from "@/lib/types/calendar";

export interface GuestChip {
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

export function makeGuestChip(name: string, email: string): GuestChip {
  const trimmed = email.trim();

  return { name: unquote(name), email: trimmed, valid: isValidEmail(trimmed) };
}

function parsePart(part: string): GuestChip[] {
  const named = namedPattern.exec(part);

  if (named?.groups !== undefined) {
    return [makeGuestChip(named.groups["name"] ?? "", named.groups["email"] ?? "")];
  }

  return part
    .split(/\s+/u)
    .filter((token) => token.length > 0)
    .map((token) => makeGuestChip("", token));
}

export function parseGuestChips(text: string): GuestChip[] {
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

export function addGuestChips(current: GuestChip[], added: GuestChip[]): GuestChip[] {
  const seen = new Set(current.map((chip) => chip.email.toLowerCase()));
  const next = [...current];

  for (const chip of added) {
    const key = chip.email.toLowerCase();

    if (!seen.has(key)) {
      seen.add(key);
      next.push(chip);
    }
  }

  return next;
}

export function guestLabel(guest: { name: string; email: string }): string {
  return guest.name.length > 0 ? guest.name : guest.email;
}

export function guestChips(guests: readonly Guest[], optional: boolean): GuestChip[] {
  return guests
    .filter((guest) => guest.optional === optional)
    .map((guest) => makeGuestChip(guest.name, guest.email));
}

export function chipsToGuests(chips: readonly GuestChip[], optional: boolean): Guest[] {
  return chips
    .filter((chip) => chip.valid)
    .map((chip) => ({ name: chip.name, email: chip.email, optional }));
}
