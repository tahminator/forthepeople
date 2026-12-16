import { useState } from "react";

import { useMailboxes } from "@/lib/queries/mailboxes";
import { useMe } from "@/lib/queries/me";

export type SettingsMatchFn = (terms: readonly string[]) => boolean;

export const notificationTerms = [
  "notifications",
  "push",
  "alerts",
  "previews",
  "badge",
  "sound",
  "bell",
] as const;

export const appearanceTerms = [
  "appearance",
  "theme",
  "dark",
  "light",
  "system",
  "text",
  "size",
  "font",
  "scale",
  "display",
] as const;

export const storageTerms = [
  "storage",
  "cache",
  "offline",
  "data",
  "device",
  "space",
  "shell",
] as const;

export const signatureTerms = ["signatures", "signature", "sign", "footer", "compose"] as const;

export const mcpTerms = [
  "mcp",
  "apps",
  "ai",
  "claude",
  "oauth",
  "connected",
  "endpoint",
  "bot",
] as const;

export const calTerms = ["cal", "calendar", "embed", "invite", "invites", "rsvp"] as const;

export const adminTerms = [
  "admin",
  "users",
  "allow",
  "access",
  "permissions",
  "shield",
  "workspace",
] as const;

const mailboxBaseTerms = [
  "mailbox",
  "mailboxes",
  "inbox",
  "email",
  "google",
  "imap",
  "smtp",
  "reconnect",
  "sync",
  "add",
] as const;

const accountBaseTerms = [
  "account",
  "profile",
  "email",
  "sign out",
  "logout",
  "delete",
  "erase",
  "terms",
] as const;

export interface SettingsSearchState {
  query: string;
  setQuery: (value: string) => void;
  clear: () => void;
  searching: boolean;
  matches: SettingsMatchFn;
  showMailboxes: boolean;
  noResults: boolean;
}

export function useSettingsSearch(): SettingsSearchState {
  const [query, setQuery] = useState("");
  const mailboxes = useMailboxes();
  const me = useMe();
  const normalized = query.trim().toLowerCase();
  const tokens = normalized === "" ? [] : normalized.split(/\s+/u);

  const matches: SettingsMatchFn = (terms) => {
    if (tokens.length === 0) {
      return true;
    }

    const haystack = terms.join(" ").toLowerCase();

    return tokens.every((token) => haystack.includes(token));
  };

  const mailboxItems = mailboxes.data?.items ?? [];
  const mailboxTerms = mailboxItems.flatMap((mailbox) => [
    mailbox.email,
    mailbox.displayName ?? "",
  ]);
  const showMailboxes = matches([...mailboxBaseTerms, ...mailboxTerms]);
  const showPreferences =
    matches(notificationTerms) ||
    matches(appearanceTerms) ||
    matches(storageTerms) ||
    matches(signatureTerms);
  const showAccount = matches([...accountBaseTerms, me.data?.email ?? "", me.data?.name ?? ""]);
  const showWorkspace =
    matches(mcpTerms) || matches(calTerms) || (me.data?.isAdmin === true && matches(adminTerms));
  const searching = tokens.length > 0;

  return {
    query,
    setQuery,
    clear: () => {
      setQuery("");
    },
    searching,
    matches,
    showMailboxes,
    noResults: searching && !showMailboxes && !showPreferences && !showAccount && !showWorkspace,
  };
}
