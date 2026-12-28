import type { components } from "@/lib/api/schema.gen";

type Schemas = components["schemas"];

export type Me = Schemas["Me"];

export type AppAccess = Schemas["AppAccess"];

export type Member = Schemas["Member"];

export type MemberBody = Schemas["MemberBody"];

export type MemberAccess = Schemas["MemberAccess"];

export type ConsentRequest = Schemas["ConsentRequest"];

export type OAuthGrant = Schemas["OAuthGrant"];

export type OAuthScope = ConsentRequest["scopes"][number];
