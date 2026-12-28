import type { components } from "@app/api-schema";

type Schemas = components["schemas"];

export type User = Schemas["User"];

export type PushSubscriptionBody = Schemas["PutPushSubscriptionBody"];
