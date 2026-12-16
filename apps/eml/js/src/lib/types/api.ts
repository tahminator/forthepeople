import type { components, operations, paths } from "@/lib/api/schema.gen";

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

export type Address = Schemas["Address"];

export type ThreadSummary = Schemas["ThreadSummary"];

export type ThreadPage = Schemas["CursorPageThreadSummary"];

export type Thread = Schemas["Thread"];

export type ThreadMessage = Schemas["Message"];

export type MessageAttachment = Schemas["Attachment"];

export type MessageBody = Schemas["MessageBody"];

export type CalendarEvent = Schemas["CalendarEvent"];

export type CalendarAttendee = Schemas["CalendarAttendee"];

export type AttendeeStatus = CalendarAttendee["status"];

export type ThreadListQuery = NonNullable<operations["list-threads"]["parameters"]["query"]>;

export type ThreadFolder = NonNullable<ThreadListQuery["folder"]>;

export type MoveTarget = Schemas["MoveThreadBody"]["to"];

export type UpdateThreadBody = Schemas["UpdateThreadBody"];

export type MailboxSync = Schemas["MailboxSync"];

export type UnreadCounts = Schemas["UnreadCounts"];

export type Contact = Schemas["Contact"];

export type Draft = Schemas["Draft"];

export type DraftSummary = Schemas["DraftSummary"];

export type DraftAttachment = Schemas["DraftAttachment"];

export type DraftMode = Draft["mode"];

export type SaveDraftBody = Schemas["SaveDraftBody"];

export type CreateDraftBody = Schemas["CreateDraftBody"];

export type CalStatus = Schemas["CalStatus"];

export type CalEmbed = Schemas["CalEmbed"];

export type CreateCalEmbedBody = Schemas["CreateCalEmbedBody"];

export type ConsentRequest = Schemas["ConsentRequest"];

export type OAuthGrant = Schemas["OAuthGrant"];

export type OAuthScope = ConsentRequest["scopes"][number];
