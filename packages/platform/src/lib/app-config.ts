import type { paths } from "@app/api-schema";
import { createContext, useContext } from "react";
import type { ReactNode } from "react";

type DeleteMeResponses = paths["/api/me"]["delete"]["responses"];

export type DeletedAccount =
  DeleteMeResponses extends Record<200, { content: { "application/json": infer Body } }>
    ? Body
    : undefined;

export interface AccountConfig {
  erasedOnDelete: string[];
  announceDeletion?: (deleted: DeletedAccount) => void;
  clearLocalData?: () => Promise<void>;
}

export interface AppConfig {
  name: string;
  tagline: string;
  serverPaths: RegExp[];
  terms: ReactNode;
  account: AccountConfig;
}

export const AppConfigContext = createContext<AppConfig | null>(null);

export function useAppConfig(): AppConfig {
  const config = useContext(AppConfigContext);

  if (config === null) {
    throw new Error("useAppConfig must be used within PlatformRoot");
  }

  return config;
}
