import { plainText } from "@/lib/compose-html";

interface NamedAddress {
  name: string;
  email: string;
}

const placeholderPattern = /\{\s*(?:name|team)\s*\}/giu;

const unnamedPlaceholderPattern = /\s*\{\s*(?:name|team)\s*\}/giu;

const teamWords = new Set([
  "accounts",
  "admin",
  "billing",
  "careers",
  "club",
  "co",
  "committee",
  "community",
  "company",
  "contact",
  "corp",
  "corporation",
  "customer",
  "department",
  "dept",
  "desk",
  "finance",
  "foundation",
  "group",
  "hello",
  "help",
  "helpdesk",
  "hr",
  "inc",
  "info",
  "jobs",
  "legal",
  "llc",
  "ltd",
  "mail",
  "mailer",
  "marketing",
  "news",
  "newsletter",
  "noreply",
  "no-reply",
  "notifications",
  "office",
  "operations",
  "ops",
  "orders",
  "recruiting",
  "sales",
  "security",
  "service",
  "services",
  "staff",
  "support",
  "team",
  "the",
  "university",
]);

const personWord = /^\p{L}[\p{L}'’-]*$/u;

function tokens(text: string): string[] {
  return text
    .toLowerCase()
    .split(/[^\p{L}\p{N}-]+/u)
    .filter((token) => token.length > 0);
}

function cleanName(name: string): string {
  const withoutExtras = name
    .replaceAll(/\([^)]*\)/gu, " ")
    .replaceAll(/<[^>]*>/gu, " ")
    .replaceAll(/["“”]/gu, " ")
    .trim();
  const parts = withoutExtras.split(",").map((part) => part.trim());

  if (parts.length === 2 && parts[0] !== "" && parts[1] !== "") {
    return `${parts[1]} ${parts[0]}`;
  }

  return withoutExtras;
}

function domainLabels(email: string): Set<string> {
  const domain = email.split("@")[1] ?? "";

  return new Set(domain.toLowerCase().split(".").slice(0, -1));
}

function isAcronym(word: string): boolean {
  return word.length > 1 && word === word.toUpperCase() && word !== word.toLowerCase();
}

function capitalize(word: string): string {
  if (word !== word.toLowerCase() && word !== word.toUpperCase()) {
    return word;
  }

  return word.toLowerCase().replaceAll(/(?:^|[-'’])\p{L}/gu, (match) => match.toUpperCase());
}

export function firstName(address: NamedAddress): string | null {
  const name = cleanName(address.name);
  const words = name.split(/\s+/u).filter((word) => word.length > 0);
  const [first] = words;

  if (first === undefined || /[\d&@|/]/u.test(name)) {
    return null;
  }

  const local = address.email.split("@")[0] ?? "";
  const nameTokens = tokens(name);
  const labels = domainLabels(address.email);

  if (
    [...nameTokens, ...tokens(local)].some((token) => teamWords.has(token)) ||
    nameTokens.some((token) => labels.has(token))
  ) {
    return null;
  }

  if (!personWord.test(first) || (isAcronym(first) && (words.length === 1 || first.length <= 3))) {
    return null;
  }

  return capitalize(first);
}

export function greetingName(to: NamedAddress[]): string | null {
  const [only] = to;

  if (only === undefined || to.length > 1) {
    return null;
  }

  return firstName(only);
}

export function renderGreeting(template: string, to: NamedAddress[]): string {
  const trimmed = template.trim();

  if (trimmed === "" || to.length === 0) {
    return "";
  }

  const name = greetingName(to);

  if (name !== null) {
    return trimmed.replaceAll(placeholderPattern, name);
  }

  return trimmed
    .replaceAll(unnamedPlaceholderPattern, "")
    .replace(/^[\s,;:.!-]+/u, "")
    .trim();
}

function isBlankParagraph(node: Element | null): boolean {
  return node !== null && node.tagName === "P" && plainText(node) === "";
}

function createParagraph(doc: Document, text: string): HTMLParagraphElement {
  const paragraph = doc.createElement("p");

  if (text === "") {
    paragraph.append(doc.createElement("br"));
  } else {
    paragraph.append(doc.createTextNode(text));
  }

  return paragraph;
}

function findGreeting(body: HTMLElement, greeting: string): Element | null {
  const first = body.firstElementChild;

  if (first?.tagName === "P" && plainText(first) === greeting) {
    return first;
  }

  return null;
}

function insertGreeting(body: HTMLElement, greeting: string) {
  const doc = body.ownerDocument;
  const empty = plainText(body) === "";

  if (empty) {
    body.replaceChildren();
  }

  body.prepend(createParagraph(doc, greeting), createParagraph(doc, ""));

  if (empty) {
    body.append(createParagraph(doc, ""));
  }
}

function removeGreeting(existing: Element) {
  const next = existing.nextElementSibling;

  if (isBlankParagraph(next)) {
    next?.remove();
  }

  existing.remove();
}

export function swapGreeting(html: string, prevGreeting: string, nextGreeting: string): string {
  if (prevGreeting === nextGreeting) {
    return html;
  }

  const { body } = new DOMParser().parseFromString(html, "text/html");

  if (prevGreeting === "") {
    insertGreeting(body, nextGreeting);

    return body.innerHTML;
  }

  const existing = findGreeting(body, prevGreeting);

  if (existing === null) {
    return html;
  }

  if (nextGreeting === "") {
    removeGreeting(existing);

    return plainText(body) === "" ? "" : body.innerHTML;
  }

  existing.replaceChildren(body.ownerDocument.createTextNode(nextGreeting));

  return body.innerHTML;
}

export const greetingPlaceholder = "Hello {name},";

export const greetingFooter =
  "Starts replies and new messages on this device. {name} becomes the recipient’s first name. For a team, a company, several people or anyone eml isn’t sure about, the name is left out, so “Hello {name},” becomes “Hello,”.";
