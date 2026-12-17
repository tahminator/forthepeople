import { createContext } from "react";

export interface ShellState {
  pathname: string;
  wide: boolean;
  covered: boolean;
  titleFor: (pathname: string) => string;
  registerPanel: () => () => void;
}

export const ShellContext = createContext<ShellState | null>(null);
