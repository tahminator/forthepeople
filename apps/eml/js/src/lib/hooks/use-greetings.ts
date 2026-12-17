import { useMailboxTexts } from "@/lib/hooks/use-mailbox-texts";

export interface GreetingsStore {
  getGreeting: (mailboxId: string) => string;
  setGreeting: (mailboxId: string, greeting: string) => void;
}

export function useGreetings(): GreetingsStore {
  const { getText, setText } = useMailboxTexts("eml-greetings");

  return { getGreeting: getText, setGreeting: setText };
}

export function useMailboxGreeting(mailboxId: string): string {
  const { getGreeting } = useGreetings();

  return getGreeting(mailboxId);
}
