import { useRef } from "react";

import { EditorToolbar } from "@/components/editor-toolbar";
import { pasteInto, plainText } from "@/lib/compose-html";
import { useEditorCommands } from "@/lib/hooks/use-editor-commands";
import { useEditorContent } from "@/lib/hooks/use-editor-content";

export interface EditorContent {
  html: string;
  text: string;
}

interface ComposeEditorProps {
  initialHtml: string;
  signature?: string | undefined;
  onChange: (content: EditorContent) => void;
}

function readContent(editor: HTMLElement): EditorContent {
  const text = plainText(editor);

  return { html: text.length === 0 ? "" : editor.innerHTML, text };
}

export function ComposeEditor({ initialHtml, signature, onChange }: ComposeEditorProps) {
  const editorRef = useRef<HTMLDivElement>(null);

  useEditorContent(editorRef, initialHtml);

  const emit = () => {
    if (editorRef.current !== null) {
      onChange(readContent(editorRef.current));
    }
  };

  const tools = useEditorCommands(editorRef, emit);
  const trimmedSignature = signature?.trim() ?? "";

  return (
    <>
      <div
        ref={editorRef}
        contentEditable
        role="textbox"
        aria-multiline="true"
        aria-label="Message"
        tabIndex={0}
        spellCheck
        className="min-h-72 rounded-[26px] bg-card px-4 py-3.5 type-body transition-shadow outline-none focus-visible:ring-4 focus-visible:ring-ring/25 [&_a]:text-primary [&_blockquote]:border-l-2 [&_blockquote]:border-border [&_blockquote]:pl-3 [&_blockquote]:text-muted-foreground [&_ol]:list-decimal [&_ol]:pl-6 [&_p]:min-h-[1lh] [&_ul]:list-disc [&_ul]:pl-6"
        onInput={emit}
        onPaste={(event) => {
          if (pasteInto(event.currentTarget, event.clipboardData)) {
            event.preventDefault();
          }
        }}
      />
      <EditorToolbar
        tools={tools}
        onInsertSignature={
          trimmedSignature === ""
            ? undefined
            : () => {
                tools.insertSignature(trimmedSignature);
              }
        }
      />
    </>
  );
}
