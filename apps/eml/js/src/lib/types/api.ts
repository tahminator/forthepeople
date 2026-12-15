import type { components } from "@/lib/api/schema.gen";

type Schemas = components["schemas"];

export type User = Schemas["User"];

export type AllowedUser = Schemas["AllowedUser"];

export type AllowedUserBody = Schemas["AllowedUserBody"];

export type PushSubscriptionBody = Schemas["PutPushSubscriptionBody"];
