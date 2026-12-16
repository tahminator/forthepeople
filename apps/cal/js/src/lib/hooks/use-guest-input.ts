import { useState } from "react";
import type { ClipboardEvent, Dispatch, KeyboardEvent, SetStateAction } from "react";

import {
  addGuestChips,
  canCommitOnSpace,
  isSettled,
  makeGuestChip,
  parseGuestChips,
} from "@/lib/guests";
import type { GuestChip } from "@/lib/guests";
import { useContacts } from "@/lib/queries/contacts";
import type { Contact } from "@/lib/types/api";

interface InputState {
  text: string;
  active: number;
  focused: boolean;
  dismissed: boolean;
}

const idle: InputState = { text: "", active: -1, focused: false, dismissed: false };

const maxSuggestions = 12;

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

function isPopoverOpen(state: InputState, suggestions: Contact[], searching: boolean): boolean {
  const queryingName = searching && state.text.trim().length > 0 && !state.text.includes("@");

  return state.focused && !state.dismissed && (suggestions.length > 0 || queryingName);
}

interface KeyHandlerOptions {
  state: InputState;
  open: boolean;
  suggestions: Contact[];
  guests: GuestChip[];
  setState: Dispatch<SetStateAction<InputState>>;
  onChange: (next: GuestChip[]) => void;
  pick: (contact: Contact) => void;
  commit: (text: string, keepFocus: boolean) => void;
}

function handleGuestKeyDown(event: KeyboardEvent<HTMLInputElement>, options: KeyHandlerOptions) {
  const { state, open, suggestions, guests, setState, onChange, pick, commit } = options;
  const chosen = suggestions[state.active];

  if ((event.key === "ArrowDown" || event.key === "ArrowUp") && open && suggestions.length > 0) {
    event.preventDefault();
    const step = event.key === "ArrowDown" ? 1 : -1;

    setState((current) => ({
      ...current,
      active: (current.active + step + suggestions.length) % suggestions.length,
    }));
  } else if (event.key === "Enter" && (chosen !== undefined || state.text.trim().length > 0)) {
    event.preventDefault();

    if (open && chosen !== undefined) {
      pick(chosen);
    } else {
      commit(state.text, true);
    }
  } else if (event.key === "Escape" && open) {
    event.preventDefault();
    setState((current) => ({ ...current, dismissed: true }));
  } else if (event.key === "Backspace" && state.text.length === 0 && guests.length > 0) {
    event.preventDefault();
    onChange(guests.slice(0, -1));
  }
}

export function useGuestInput(guests: GuestChip[], onChange: (next: GuestChip[]) => void) {
  const [state, setState] = useState(idle);
  const contacts = useContacts(state.text, state.focused);
  const taken = new Set(guests.map((guest) => guest.email.toLowerCase()));

  const suggestions = filterContacts(contacts.data ?? [], taken);
  const searching = contacts.isFetching;
  const open = isPopoverOpen(state, suggestions, searching);

  const commit = (text: string, keepFocus: boolean) => {
    onChange(addGuestChips(guests, parseGuestChips(text)));
    setState((current) => ({ ...current, text: "", active: -1, focused: keepFocus }));
  };

  const pick = (contact: Contact) => {
    onChange(addGuestChips(guests, [makeGuestChip(contact.name, contact.email)]));
    setState((current) => ({ ...current, text: "", active: -1 }));
  };

  return {
    text: state.text,
    active: state.active,
    open,
    searching,
    suggestions,
    pick,
    onKeyDown: (event: KeyboardEvent<HTMLInputElement>) => {
      handleGuestKeyDown(event, {
        state,
        open,
        suggestions,
        guests,
        setState,
        onChange,
        pick,
        commit,
      });
    },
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
      onChange(guests.filter((_guest, position) => position !== index));
    },
  };
}
