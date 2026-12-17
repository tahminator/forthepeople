import { useMailboxTexts } from "@/lib/hooks/use-mailbox-texts";

export interface SignaturesStore {
  getSignature: (mailboxId: string) => string;
  setSignature: (mailboxId: string, signature: string) => void;
}

export function useSignatures(): SignaturesStore {
  const { getText, setText } = useMailboxTexts("eml-signatures");

  return { getSignature: getText, setSignature: setText };
}

export function useMailboxSignature(mailboxId: string): string {
  const { getSignature } = useSignatures();

  return getSignature(mailboxId);
}
