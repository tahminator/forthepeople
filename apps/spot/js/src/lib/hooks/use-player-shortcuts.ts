import { useNavigate } from "react-router";

import { useKeyboardShortcuts } from "@/lib/hooks/use-keyboard-shortcuts";
import { player } from "@/lib/player/player";

export function usePlayerShortcuts(): void {
  const navigate = useNavigate();

  useKeyboardShortcuts(
    new Map([
      [
        " ",
        () => {
          void player.toggle();
        },
      ],
      [
        "Shift+ArrowRight",
        () => {
          void player.skip("next");
        },
      ],
      [
        "Shift+ArrowLeft",
        () => {
          void player.skip("previous");
        },
      ],
      [
        "/",
        () => {
          void navigate("/search");
        },
      ],
    ]),
  );
}
