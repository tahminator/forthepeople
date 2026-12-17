import { composeFragment, plainText } from "@/lib/compose-html";

function escapeHtml(text: string): string {
  return text
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;")
    .replaceAll("'", "&#39;");
}

export function signatureText(signature: string): string {
  const trimmed = signature.trim();

  if (trimmed === "") {
    return "";
  }

  return `-- \n${trimmed.replaceAll("\r\n", "\n")}`;
}

export function signatureHtml(signature: string): string {
  const trimmed = signature.trim();

  if (trimmed === "") {
    return "";
  }

  const lines = trimmed.split(/\r?\n/u).map((line) => escapeHtml(line));

  return `<p data-eml-signature="true">-- <br>${lines.join("<br>")}</p>`;
}

export function htmlPlainText(html: string): string {
  if (html.trim() === "") {
    return "";
  }

  const doc = new DOMParser().parseFromString(html, "text/html");

  return plainText(doc.body);
}

export interface InitialSignatureInput {
  html: string;
  text: string;
  signature: string;
  isNew: boolean;
}

export function applyInitialSignature({ html, text, signature, isNew }: InitialSignatureInput): {
  html: string;
  text: string;
} {
  const trimmed = signature.trim();

  if (trimmed === "") {
    return { html, text };
  }

  const sigBlock = signatureHtml(trimmed);
  const sigPlain = signatureText(trimmed);

  if (isNew && text.trim() === "") {
    return { html: `<p><br></p>${sigBlock}`, text: sigPlain };
  }

  const quoteIndex = html.search(/<blockquote\b/iu);

  if (quoteIndex !== -1 && !text.includes(trimmed)) {
    const nextHtml = `${html.slice(0, quoteIndex)}${sigBlock}${html.slice(quoteIndex)}`;

    return { html: nextHtml, text: htmlPlainText(nextHtml) };
  }

  if (!isNew && text.trim() === "") {
    return { html: `<p><br></p>${sigBlock}`, text: sigPlain };
  }

  return { html, text };
}

function findSignatureParagraph(body: HTMLElement, expectedText: string): Element | null {
  for (const child of [...body.children].toReversed()) {
    if (child.tagName === "P" && plainText(child) === expectedText) {
      return child;
    }
  }

  return null;
}

function createSignatureElement(doc: Document, signature: string): Element | null {
  const html = signatureHtml(signature);

  if (html === "") {
    return null;
  }

  return composeFragment(html, doc).firstElementChild;
}

function createBlankParagraph(doc: Document): HTMLParagraphElement {
  const paragraph = doc.createElement("p");

  paragraph.append(doc.createElement("br"));

  return paragraph;
}

function insertNextSignature(body: HTMLElement, nextSig: string): boolean {
  const doc = body.ownerDocument;
  const nextElement = createSignatureElement(doc, nextSig);

  if (nextElement === null) {
    return false;
  }

  const text = plainText(body);

  if (text === "") {
    body.replaceChildren(createBlankParagraph(doc), nextElement);

    return true;
  }

  if (text.includes(nextSig.trim())) {
    return false;
  }

  const quote = body.querySelector("blockquote");

  if (quote === null) {
    body.append(nextElement);
  } else {
    quote.before(nextElement);
  }

  return true;
}

function replaceExistingSignature(body: HTMLElement, existing: Element, nextSig: string): string {
  const replacement = createSignatureElement(body.ownerDocument, nextSig);

  if (replacement === null) {
    existing.remove();

    return plainText(body) === "" ? "" : body.innerHTML;
  }

  existing.replaceWith(replacement);

  return body.innerHTML;
}

export function swapSignature(html: string, prevSig: string, nextSig: string): string {
  const prevTrimmed = prevSig.trim();
  const nextTrimmed = nextSig.trim();

  if (prevTrimmed === nextTrimmed) {
    return html;
  }

  const { body } = new DOMParser().parseFromString(html, "text/html");

  if (prevTrimmed === "") {
    return insertNextSignature(body, nextTrimmed) ? body.innerHTML : html;
  }

  const existing = findSignatureParagraph(body, signatureText(prevTrimmed));

  if (existing === null) {
    return html;
  }

  return replaceExistingSignature(body, existing, nextTrimmed);
}

function focusAfter(editor: HTMLElement, node: Node) {
  editor.focus();

  const selection = globalThis.getSelection();

  if (selection === null) {
    return;
  }

  const range = editor.ownerDocument.createRange();

  range.setStartAfter(node);
  range.collapse(true);
  selection.removeAllRanges();
  selection.addRange(range);
}

export function appendSignature(editor: HTMLElement, signature: string): void {
  const trimmed = signature.trim();

  if (trimmed === "") {
    return;
  }

  const doc = editor.ownerDocument;
  const sigElement = createSignatureElement(doc, trimmed);

  if (sigElement === null) {
    return;
  }

  if (plainText(editor) === "" && editor.childNodes.length === 0) {
    editor.append(createBlankParagraph(doc));
  }

  editor.append(sigElement);
  focusAfter(editor, sigElement);
  editor.dispatchEvent(new Event("input", { bubbles: true }));
}
