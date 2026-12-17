import { useSyncExternalStore } from "react";
import { useLocation, useNavigate, useSearchParams } from "react-router";

import { useMe } from "@forthepeople/platform/lib/queries/me";

import { isThreadFolder } from "@/lib/mail-folders";
import { useMailboxes } from "@/lib/queries/mailboxes";
import type { ThreadFilters } from "@/lib/queries/threads";
import type { Mailbox, ThreadFolder } from "@/lib/types/api";

const allMailboxes = "all";

export type FilterFlag = "unread" | "starred" | "important";

const listeners = new Set<() => void>();

function storageKey(userId: string): string {
  return `eml-mailbox:${userId}`;
}

function notify() {
  for (const listener of listeners) {
    listener();
  }
}

function subscribe(onChange: () => void): () => void {
  listeners.add(onChange);
  globalThis.addEventListener("storage", onChange);

  return () => {
    listeners.delete(onChange);
    globalThis.removeEventListener("storage", onChange);
  };
}

function resolveMailbox(mailboxes: Mailbox[], requested: string): Mailbox | null {
  if (mailboxes.length === 1) {
    return mailboxes[0] ?? null;
  }

  return mailboxes.find((mailbox) => mailbox.id === requested) ?? null;
}

function scopeOrder(mailboxes: Mailbox[]): (Mailbox | null)[] {
  return mailboxes.length > 1 ? [null, ...mailboxes] : mailboxes;
}

export interface MailboxScope extends ThreadFilters {
  mailbox: Mailbox | null;
  mailboxes: Mailbox[];
  searching: boolean;
  filtered: boolean;
  selectMailbox: (mailboxId: string | null) => void;
  cycleMailbox: (step: 1 | -1) => void;
  selectFolder: (folder: ThreadFolder) => void;
  setQuery: (q: string) => void;
  toggleFilter: (flag: FilterFlag) => void;
}

function useParamUpdate() {
  const [, setParams] = useSearchParams();
  const location = useLocation();
  const navigate = useNavigate();

  return (change: (next: URLSearchParams) => void, home = false) => {
    if (home && location.pathname !== "/") {
      const next = new URLSearchParams(location.search);

      change(next);
      void navigate({ pathname: "/", search: next.toString() });

      return;
    }

    setParams(
      (current) => {
        const next = new URLSearchParams(current);

        change(next);

        return next;
      },
      { replace: true, preventScrollReset: true },
    );
  };
}

function useStoredMailbox(userId: string) {
  const stored = useSyncExternalStore(subscribe, () =>
    globalThis.localStorage.getItem(storageKey(userId)),
  );

  return {
    stored,
    remember: (mailboxId: string | null) => {
      globalThis.localStorage.setItem(storageKey(userId), mailboxId ?? allMailboxes);
      notify();
    },
  };
}

export function useMailboxScope(): MailboxScope {
  const me = useMe();
  const mailboxes = useMailboxes();
  const [params] = useSearchParams();
  const update = useParamUpdate();
  const { stored, remember } = useStoredMailbox(me.data?.id ?? "");
  const items = mailboxes.data?.items ?? [];
  const mailbox = resolveMailbox(items, params.get("mailbox") ?? stored ?? allMailboxes);
  const folderParam = params.get("folder");
  const q = params.get("q") ?? "";
  const unread = params.get("unread") === "1";
  const starred = params.get("starred") === "1";
  const important = params.get("important") === "1";

  const selectMailbox = (mailboxId: string | null) => {
    remember(mailboxId);
    update((next) => {
      if (mailboxId === null) {
        next.delete("mailbox");
      } else {
        next.set("mailbox", mailboxId);
      }
    });
  };

  return {
    mailbox,
    mailboxes: items,
    mailboxId: mailbox?.id ?? null,
    folder: isThreadFolder(folderParam) ? folderParam : "inbox",
    q,
    unread,
    starred,
    important,
    searching: q !== "",
    filtered: q !== "" || unread || starred || important,
    selectMailbox,
    cycleMailbox: (step) => {
      const order = scopeOrder(items);
      const index = order.findIndex((entry) => entry?.id === mailbox?.id);
      const next = order[(index + step + order.length) % order.length];

      if (next !== undefined && order.length > 1) {
        selectMailbox(next?.id ?? null);
      }
    },
    selectFolder: (next) => {
      update((target) => {
        if (next === "inbox") {
          target.delete("folder");
        } else {
          target.set("folder", next);
        }
      }, true);
    },
    setQuery: (next) => {
      update((target) => {
        if (next.trim() === "") {
          target.delete("q");
        } else {
          target.set("q", next);
        }
      });
    },
    toggleFilter: (flag) => {
      update((target) => {
        if (target.get(flag) === "1") {
          target.delete(flag);
        } else {
          target.set(flag, "1");
        }
      });
    },
  };
}
