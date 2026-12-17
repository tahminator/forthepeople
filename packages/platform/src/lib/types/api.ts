import type { components } from "@app/api-schema";

type Schemas = components["schemas"];

export type User = Schemas["User"];

export type AllowedUser = Schemas["AllowedUser"];

export type AllowedUserBody = Schemas["AllowedUserBody"];

export type PushSubscriptionBody = Schemas["PutPushSubscriptionBody"];

export type ConsentRequest = Schemas["ConsentRequest"];

export type OAuthGrant = Schemas["OAuthGrant"];

export type OAuthScope = ConsentRequest["scopes"][number];
