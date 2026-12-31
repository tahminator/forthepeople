import { useEffect, useEffectEvent } from "react";

export type ShortcutHandlers = ReadonlyMap<string, () => void>;

const typingTargets =
  "input, textarea, select, [contenteditable='true'], [role='textbox'], [role='dialog']";
const pressTargets = "a, button, [role='slider'], [role='menuitem']";

function shortcutFor({ key, shiftKey }: KeyboardEvent): string {
  return shiftKey && key.length > 1 ? `Shift+${key}` : key.toLowerCase();
}

function handlesKey(target: EventTarget | null, shortcut: string): boolean {
  if (!(target instanceof HTMLElement)) {
    return false;
  }

  return (
    target.closest(typingTargets) !== null ||
    (shortcut === " " && target.closest(pressTargets) !== null)
  );
}

function isPlainKey(event: KeyboardEvent): boolean {
  return !event.defaultPrevented && !event.metaKey && !event.ctrlKey && !event.altKey;
}

export function useKeyboardShortcuts(handlers: ShortcutHandlers): void {
  const onKeyDown = useEffectEvent((event: KeyboardEvent) => {
    const shortcut = shortcutFor(event);
    const handler = handlers.get(shortcut);

    if (
      handler === undefined ||
      event.repeat ||
      !isPlainKey(event) ||
      handlesKey(event.target, shortcut) ||
      document.querySelector("[role='dialog']") !== null
    ) {
      return;
    }

    event.preventDefault();
    handler();
  });

  useEffect(() => {
    const listener = (event: KeyboardEvent) => {
      onKeyDown(event);
    };

    globalThis.addEventListener("keydown", listener);

    return () => {
      globalThis.removeEventListener("keydown", listener);
    };
  }, []);
}
