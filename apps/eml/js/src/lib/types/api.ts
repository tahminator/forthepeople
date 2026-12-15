import type { components, paths } from "@/lib/api/schema.gen";

type Schemas = components["schemas"];

export type User = Schemas["User"];

export type AllowedUser = Schemas["AllowedUser"];

export type AllowedUserBody = Schemas["AllowedUserBody"];

export type PushSubscriptionBody = Schemas["PutPushSubscriptionBody"];

export type Mailbox = Schemas["Mailbox"];

export type MailboxList = Schemas["MailboxList"];

export type MailboxColor = Mailbox["color"];

export type MailboxDiscovery = Schemas["MailboxDiscovery"];

export type ServerSettings = Schemas["ServerSettings"];

export type ServerSecurity = ServerSettings["security"];

export type AddImapMailboxBody = Schemas["AddIMAPMailboxBody"];

export type UpdateMailboxBody = Schemas["UpdateMailboxBody"];

type SettingsPath = paths["/api/notifications/settings"];

export type NotificationSettings =
  SettingsPath["get"]["responses"][200]["content"]["application/json"];

export type MailboxNotification = NotificationSettings["mailboxes"][number];
