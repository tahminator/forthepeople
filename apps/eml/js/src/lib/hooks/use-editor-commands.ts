import { useRef, useState } from "react";
import type { RefObject } from "react";

import { appendSignature } from "@/lib/signatures";

export type EditorCommand = "bold" | "italic" | "insertUnorderedList" | "insertOrderedList";

interface LinkState {
  open: boolean;
  url: string;
}

const schemePattern = /^[a-z][a-z0-9+.-]*:/iu;

function normalizeUrl(url: string): string {
  const trimmed = url.trim();

  if (schemePattern.test(trimmed)) {
    return trimmed;
  }

  return trimmed.includes("@") ? `mailto:${trimmed}` : `https://${trimmed}`;
}

function selectionInside(editor: HTMLElement): Range | null {
  const selection = globalThis.getSelection();
  const range = selection !== null && selection.rangeCount > 0 ? selection.getRangeAt(0) : null;

  return range !== null && editor.contains(range.commonAncestorContainer)
    ? range.cloneRange()
    : null;
}

function restoreSelection(range: Range | null) {
  const selection = globalThis.getSelection();

  if (range !== null && selection !== null) {
    selection.removeAllRanges();
    selection.addRange(range);
  }
}

function insertAnchor(target: Range | HTMLElement | null, url: string) {
  const anchor = document.createElement("a");

  anchor.setAttribute("href", normalizeUrl(url));
  anchor.textContent = url;

  if (target instanceof Range) {
    target.insertNode(anchor);
  } else {
    target?.append(anchor);
  }
}

export function useEditorCommands(editorRef: RefObject<HTMLElement | null>, onChange: () => void) {
  const [link, setLink] = useState<LinkState>({ open: false, url: "" });
  const savedRange = useRef<Range | null>(null);

  const execute = (command: string, value?: string) => {
    editorRef.current?.focus();
    document.execCommand(command, false, value);
    onChange();
  };

  return {
    link,
    run: (command: EditorCommand) => {
      execute(command);
    },
    setLinkUrl: (url: string) => {
      setLink((current) => ({ ...current, url }));
    },
    setLinkOpen: (open: boolean) => {
      const editor = editorRef.current;

      if (open && editor !== null) {
        savedRange.current = selectionInside(editor);
      }

      setLink({ open, url: "" });
    },
    applyLink: () => {
      const url = link.url.trim();

      setLink({ open: false, url: "" });

      if (url.length === 0) {
        return;
      }

      editorRef.current?.focus();
      restoreSelection(savedRange.current);

      if (savedRange.current === null || savedRange.current.collapsed) {
        insertAnchor(savedRange.current ?? editorRef.current, url);
        onChange();

        return;
      }

      execute("createLink", normalizeUrl(url));
    },
    insertSignature: (signature: string) => {
      if (editorRef.current !== null) {
        appendSignature(editorRef.current, signature);
      }
    },
  };
}
