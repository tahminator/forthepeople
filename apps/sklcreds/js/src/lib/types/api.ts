import type { components } from "@/lib/api/schema.gen";

type Schemas = components["schemas"];

export type CredentialStatus = Schemas["CredentialStatus"];

export type SavedCredentials = Schemas["SavedCredentials"];

export type Authenticator = Schemas["Authenticator"];

export type SaveCredentialsBody = Schemas["SaveCredentialsBody"];

export type Login = Schemas["Login"];
