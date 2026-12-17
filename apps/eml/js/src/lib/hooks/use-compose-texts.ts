import { useGreetings } from "@/lib/hooks/use-greetings";
import type { GreetingsStore } from "@/lib/hooks/use-greetings";
import { useSignatures } from "@/lib/hooks/use-signatures";
import type { SignaturesStore } from "@/lib/hooks/use-signatures";

export type ComposeTextsStore = GreetingsStore & SignaturesStore;

export function useComposeTexts(): ComposeTextsStore {
  return { ...useGreetings(), ...useSignatures() };
}
