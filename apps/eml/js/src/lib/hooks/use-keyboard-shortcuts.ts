import { useEffect, useEffectEvent } from "react";

export type ShortcutHandlers = ReadonlyMap<string, () => void>;

function isTypingTarget(target: EventTarget | null): boolean {
  if (!(target instanceof HTMLElement)) {
    return false;
  }

  return (
    target.isContentEditable ||
    target.closest("input, textarea, select, [role='textbox'], [role='dialog']") !== null
  );
}

export function useKeyboardShortcuts(enabled: boolean, handlers: ShortcutHandlers) {
  const onKeyDown = useEffectEvent((event: KeyboardEvent) => {
    if (
      event.defaultPrevented ||
      event.metaKey ||
      event.ctrlKey ||
      event.altKey ||
      isTypingTarget(event.target) ||
      document.querySelector("[role='dialog']") !== null
    ) {
      return;
    }

    const handler = handlers.get(event.key.length === 1 ? event.key.toLowerCase() : event.key);

    if (handler !== undefined) {
      event.preventDefault();
      handler();
    }
  });

  useEffect(() => {
    const listener = (event: KeyboardEvent) => {
      onKeyDown(event);
    };

    if (enabled) {
      globalThis.addEventListener("keydown", listener);
    }

    return () => {
      globalThis.removeEventListener("keydown", listener);
    };
  }, [enabled]);
}
