export interface CopyableCode {
  kind: "code" | "password";
  value: string;
}

const codeKeyword =
  /\b(?:verification|verify|security|confirmation|confirm|login|log[- ]?in|sign[- ]?in|one[- ]time|access|authentication|authenticate|2fa|mfa|otp|passcode|pass code|pin|code)\b/iu;

const passwordPattern =
  /\b(?:temporary|temp|one[- ]time|new|initial|your)?\s*password\s*(?:is|:)\s*(?<value>\S{6,64})/iu;

const codeCandidate =
  /(?<![\w$€£#.,:/-])(?<value>\d{3}[ -]\d{3}|\d{4,8}|[A-Z0-9]{2,5}-[A-Z0-9]{2,6}|(?=[A-Z0-9]*\d)(?=[A-Z0-9]*[A-Z])[A-Z0-9]{5,10})(?![\w%/:@-]|[.,]\d)/gu;

const yearPattern = /^(?:19|20)\d{2}$/u;

const lookaheadLines = 2;

function cleanPassword(value: string): string {
  return value.replace(/[.,;)]+$/u, "");
}

function isPlausibleCode(value: string): boolean {
  return !yearPattern.test(value);
}

function codeValue(value: string): string {
  return /^\d{3}[ -]\d{3}$/u.test(value) ? value.replaceAll(/[ -]/gu, "") : value;
}

function firstCode(text: string): string | null {
  for (const match of text.matchAll(codeCandidate)) {
    const value = match.groups?.["value"] ?? "";

    if (isPlausibleCode(value)) {
      return codeValue(value);
    }
  }

  return null;
}

function afterKeyword(line: string): string | null {
  const keyword = codeKeyword.exec(line);

  if (keyword === null) {
    return null;
  }

  return firstCode(line.slice(keyword.index + keyword[0].length)) ?? firstCode(line);
}

function findPassword(lines: string[]): CopyableCode | null {
  for (const line of lines) {
    const value = passwordPattern.exec(line)?.groups?.["value"];

    if (value !== undefined && /[\p{L}\p{N}]/u.test(value)) {
      return { kind: "password", value: cleanPassword(value) };
    }
  }

  return null;
}

function findCode(lines: string[]): string | null {
  for (const [index, line] of lines.entries()) {
    if (codeKeyword.test(line)) {
      const inline = afterKeyword(line);

      if (inline !== null) {
        return inline;
      }

      for (const next of lines.slice(index + 1, index + 1 + lookaheadLines)) {
        const standalone = next.length <= 12 ? firstCode(next) : null;

        if (standalone !== null) {
          return standalone;
        }
      }
    }
  }

  return null;
}

export function findCopyableCode(subject: string, text: string): CopyableCode | null {
  const lines = text
    .split(/\r?\n/u)
    .map((line) => line.trim())
    .filter((line) => line.length > 0);
  const fromSubject = codeKeyword.test(subject) ? afterKeyword(subject) : null;

  if (fromSubject !== null) {
    return { kind: "code", value: fromSubject };
  }

  const code = findCode(lines);

  if (code !== null) {
    return { kind: "code", value: code };
  }

  return findPassword(lines);
}

export function htmlText(html: string): string {
  const doc = new DOMParser().parseFromString(html, "text/html");

  for (const hidden of doc.querySelectorAll("style, script, head, template")) {
    hidden.remove();
  }

  for (const block of doc.body.querySelectorAll("p, div, br, tr, li, h1, h2, h3, h4, td")) {
    block.append(doc.createTextNode("\n"));
  }

  return doc.body.textContent;
}
