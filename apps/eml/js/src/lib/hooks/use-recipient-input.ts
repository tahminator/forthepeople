import { useState } from "react";
import type { ClipboardEvent, KeyboardEvent } from "react";

import { useContacts } from "@/lib/queries/drafts";
import {
  addRecipients,
  canCommitOnSpace,
  isSettled,
  makeRecipient,
  parseRecipients,
} from "@/lib/recipients";
import type { Recipient } from "@/lib/recipients";
import type { Contact } from "@/lib/types/api";

interface InputState {
  text: string;
  active: number;
  focused: boolean;
  dismissed: boolean;
}

const idle: InputState = { text: "", active: -1, focused: false, dismissed: false };

const maxSuggestions = 6;

const pastedList = /[,;\n<]|\s/u;

function isPastedList(event: ClipboardEvent<HTMLInputElement>): boolean {
  return pastedList.test(event.clipboardData.getData("text").trim());
}

function endsWithSeparator(value: string): boolean {
  if (/[,;]$/u.test(value)) {
    return isSettled(value);
  }

  return /\s$/u.test(value) && canCommitOnSpace(value);
}

function filterContacts(contacts: Contact[], taken: Set<string>): Contact[] {
  return contacts
    .filter((contact) => !taken.has(contact.email.toLowerCase()))
    .slice(0, maxSuggestions);
}

export function useRecipientInput(recipients: Recipient[], onChange: (next: Recipient[]) => void) {
  const [state, setState] = useState(idle);
  const contacts = useContacts(state.text, state.focused);
  const taken = new Set(recipients.map((recipient) => recipient.email.toLowerCase()));

  const suggestions = filterContacts(contacts.data ?? [], taken);

  const open = state.focused && !state.dismissed && suggestions.length > 0;

  const commit = (text: string, keepFocus: boolean) => {
    onChange(addRecipients(recipients, parseRecipients(text)));
    setState((current) => ({ ...current, text: "", active: -1, focused: keepFocus }));
  };

  const pick = (contact: Contact) => {
    onChange(addRecipients(recipients, [makeRecipient(contact.name, contact.email)]));
    setState((current) => ({ ...current, text: "", active: -1 }));
  };

  const move = (event: KeyboardEvent, step: number) => {
    event.preventDefault();
    setState((current) => ({
      ...current,
      active: (current.active + step + suggestions.length) % suggestions.length,
    }));
  };

  const accept = (event: KeyboardEvent, chosen: Contact | undefined) => {
    event.preventDefault();

    if (open && chosen !== undefined) {
      pick(chosen);
    } else {
      commit(state.text, true);
    }
  };

  const onKeyDown = (event: KeyboardEvent<HTMLInputElement>) => {
    const chosen = suggestions[state.active];

    if (event.key === "ArrowDown" && open) {
      move(event, 1);
    } else if (event.key === "ArrowUp" && open) {
      move(event, -1);
    } else if (event.key === "Enter" && (chosen !== undefined || state.text.trim().length > 0)) {
      accept(event, chosen);
    } else if (event.key === "Escape" && open) {
      event.preventDefault();
      setState((current) => ({ ...current, dismissed: true }));
    } else if (event.key === "Backspace" && state.text.length === 0 && recipients.length > 0) {
      event.preventDefault();
      onChange(recipients.slice(0, -1));
    }
  };

  return {
    text: state.text,
    active: state.active,
    open,
    suggestions,
    pick,
    onKeyDown,
    onPaste: (event: ClipboardEvent<HTMLInputElement>) => {
      if (isPastedList(event)) {
        event.preventDefault();
        commit(`${state.text}${event.clipboardData.getData("text")}`, true);
      }
    },
    onTextChange: (value: string) => {
      if (endsWithSeparator(value)) {
        commit(value, true);
      } else {
        setState((current) => ({ ...current, text: value, active: -1, dismissed: false }));
      }
    },
    onFocus: () => {
      setState((current) => ({ ...current, focused: true }));
    },
    onBlur: () => {
      if (state.text.trim().length > 0) {
        commit(state.text, false);
      } else {
        setState((current) => ({ ...current, focused: false, dismissed: false }));
      }
    },
    remove: (index: number) => {
      onChange(recipients.filter((_recipient, position) => position !== index));
    },
  };
}
