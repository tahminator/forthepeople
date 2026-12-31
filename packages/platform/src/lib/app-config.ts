import type { paths } from "@app/api-schema";
import { createContext, useContext } from "react";
import type { ReactNode } from "react";

import type { AllowedUser, OAuthScope } from "@forthepeople/platform/lib/types/api";

type DeleteMeResponses = paths["/api/me"]["delete"]["responses"];

export type DeletedAccount =
  DeleteMeResponses extends Record<200, { content: { "application/json": infer Body } }>
    ? Body
    : undefined;

export type UpdateAllowedUserBody =
  paths["/api/admin/users/{userId}"]["put"]["requestBody"]["content"]["application/json"];

export interface OptionalScope {
  scope: OAuthScope;
  title: string;
  subtitle: string;
  short: string;
  defaultAllowed: boolean;
}

export interface ExclusiveScope {
  scope: OAuthScope;
  title: string;
  summary: string;
  limits: string;
}

export interface ConsentConfig {
  readScope: OAuthScope;
  readTitle: string;
  optionalScopes: OptionalScope[];
  exclusiveScope?: ExclusiveScope;
  limits: (allowed: OAuthScope[]) => string;
  dataNotice: string;
}

export interface AdminConfig {
  addUserHint: string;
  deleteUserWarning: string;
  section?: ReactNode;
  userBadges?: (user: AllowedUser) => ReactNode;
  editFields?: {
    render: (user: AllowedUser) => ReactNode;
    read: (form: FormData) => Partial<UpdateAllowedUserBody>;
  };
}

export interface AccountConfig {
  erasedOnDelete: string[];
  announceDeletion?: (deleted: DeletedAccount) => void;
  clearLocalData?: () => Promise<void>;
}

export interface AppsConfig {
  mcpReads: string;
}

export interface AppConfig {
  name: string;
  tagline: string;
  serverPaths: RegExp[];
  terms: ReactNode;
  signIn?: ReactNode;
  account: AccountConfig;
  apps: AppsConfig;
  consent: ConsentConfig;
  admin: AdminConfig;
}

export const AppConfigContext = createContext<AppConfig | null>(null);

export function useAppConfig(): AppConfig {
  const config = useContext(AppConfigContext);

  if (config === null) {
    throw new Error("useAppConfig must be used within PlatformRoot");
  }

  return config;
}
