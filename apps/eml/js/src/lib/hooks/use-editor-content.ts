import { useLayoutEffect } from "react";
import type { RefObject } from "react";

import { composeFragment } from "@/lib/compose-html";

export function useEditorContent(ref: RefObject<HTMLElement | null>, html: string): void {
  useLayoutEffect(() => {
    const editor = ref.current;

    if (editor === null) {
      return;
    }

    editor.replaceChildren(composeFragment(html, editor.ownerDocument));
  }, [ref, html]);
}
