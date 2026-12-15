const pasteTags = new Set(["B", "STRONG", "I", "EM", "A", "UL", "OL", "LI", "BR", "P"]);

const loadTags = new Set([...pasteTags, "DIV", "BLOCKQUOTE"]);

const blockAliases: Record<string, string> = { DIV: "p" };

const droppedTags = new Set(["SCRIPT", "STYLE", "TEMPLATE", "HEAD", "TITLE", "META", "LINK"]);

const safeLink = /^(?:https?:|mailto:)/iu;

function isKept(tagName: string, paste: boolean): boolean {
  return pasteTags.has(tagName) || (paste ? tagName in blockAliases : loadTags.has(tagName));
}

function copyElement(source: Element, target: Document, paste: boolean): Element {
  const element = target.createElement(
    (paste ? blockAliases[source.tagName] : undefined) ?? source.tagName.toLowerCase(),
  );
  const href = source.getAttribute("href");

  if (source.tagName === "A" && href !== null && safeLink.test(href.trim())) {
    element.setAttribute("href", href.trim());
  }

  if (
    !paste &&
    source instanceof HTMLParagraphElement &&
    element instanceof HTMLParagraphElement &&
    source.dataset["emlSignature"] === "true"
  ) {
    element.dataset["emlSignature"] = "true";
  }

  return element;
}

interface CopyContext {
  target: Document;
  paste: boolean;
}

function copyChildren(source: Node, parent: ParentNode, context: CopyContext) {
  const { target, paste } = context;

  for (const child of source.childNodes) {
    if (child.nodeType === Node.TEXT_NODE) {
      parent.append(target.createTextNode(child.textContent ?? ""));
    } else if (child instanceof Element && !droppedTags.has(child.tagName)) {
      if (isKept(child.tagName, paste)) {
        const copy = copyElement(child, target, paste);

        copyChildren(child, copy, context);
        parent.append(copy);
      } else {
        copyChildren(child, parent, context);
      }
    }
  }
}

export function composeFragment(html: string, target: Document, paste = false): DocumentFragment {
  const parsed = new DOMParser().parseFromString(html, "text/html");
  const fragment = target.createDocumentFragment();

  copyChildren(parsed.body, fragment, { target, paste });

  return fragment;
}

export function plainTextFragment(text: string, target: Document): DocumentFragment {
  const fragment = target.createDocumentFragment();

  text.split(/\r?\n/u).forEach((line, index) => {
    if (index > 0) {
      fragment.append(target.createElement("br"));
    }

    fragment.append(target.createTextNode(line));
  });

  return fragment;
}

const blockTags = new Set(["P", "DIV", "LI", "BLOCKQUOTE", "UL", "OL"]);

function collectText(node: Node, lines: string[]) {
  for (const child of node.childNodes) {
    if (child.nodeType === Node.TEXT_NODE) {
      lines.push(child.textContent ?? "");
    } else if (child instanceof Element) {
      const block = blockTags.has(child.tagName);

      if (block && lines.length > 0 && lines.at(-1) !== "\n") {
        lines.push("\n");
      }

      if (child.tagName === "BR") {
        lines.push("\n");
      }

      collectText(child, lines);

      if (block && lines.at(-1) !== "\n") {
        lines.push("\n");
      }
    }
  }
}

export function plainText(root: Node): string {
  const lines: string[] = [];

  collectText(root, lines);

  return lines.join("").replaceAll("\u00A0", " ").trim();
}

function placeCaretAfter(selection: Selection, range: Range, node: Node | null) {
  if (node !== null) {
    range.setStartAfter(node);
    range.collapse(true);
    selection.removeAllRanges();
    selection.addRange(range);
  }
}

export function pasteInto(editor: HTMLElement, data: DataTransfer): boolean {
  const selection = globalThis.getSelection();

  if (selection === null || selection.rangeCount === 0) {
    return false;
  }

  const html = data.getData("text/html");
  const plain = data.getData("text/plain");
  const fragment =
    html.length > 0
      ? composeFragment(html, editor.ownerDocument, true)
      : plainTextFragment(plain, editor.ownerDocument);
  const last = fragment.lastChild;
  const range = selection.getRangeAt(0);

  range.deleteContents();
  range.insertNode(fragment);
  placeCaretAfter(selection, range, last);
  editor.dispatchEvent(new Event("input", { bubbles: true }));

  return true;
}
