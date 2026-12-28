import type { AppAccess, OAuthScope } from "@/lib/types/api";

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

export interface AppConsent {
  reads: string;
  readScope: OAuthScope;
  readTitle: string;
  optionalScopes: OptionalScope[];
  exclusiveScope?: ExclusiveScope;
  limits: (allowed: OAuthScope[]) => string;
  dataNotice: string;
}

function calLimits(allowed: OAuthScope[]): string {
  const drafts = allowed.includes("cal:draft");

  if (allowed.includes("cal:write")) {
    return drafts
      ? "It can create drafts and edit or answer events as you, but it can never delete events."
      : "It can create, update and answer events as you, but it can never delete events.";
  }

  return drafts
    ? "It can leave drafts for you to review, but it can never save or delete events."
    : "It can only read. It cannot create, edit, answer or delete any events.";
}

function emlNever(send: boolean, organize: boolean): string {
  if (send) {
    return organize ? "delete mail forever" : "move or delete mail";
  }

  return organize ? "send mail or delete it forever" : "send, move or delete mail";
}

function emlLimits(allowed: OAuthScope[]): string {
  const drafts = allowed.includes("eml:draft");
  const send = allowed.includes("eml:send");
  const organize = allowed.includes("eml:organize");

  const can = [
    drafts ? "leave drafts for you to review" : null,
    send ? "send email as you" : null,
    organize ? "archive, trash, star and mark your mail" : null,
  ].filter((phrase) => phrase !== null);

  if (can.length === 0) {
    return "It can only read. It cannot send, delete or change any mail.";
  }

  const last = can.pop() ?? "";
  const capabilities = can.length === 0 ? last : `${can.join(", ")} and ${last}`;

  return `It can ${capabilities}, but it can never ${emlNever(send, organize)}.`;
}

const consents: Partial<Record<string, AppConsent>> = {
  cal: {
    reads: "your calendars",
    readScope: "cal:read",
    readTitle: "Read your calendars, events and search results",
    optionalScopes: [
      {
        scope: "cal:draft",
        title: "Create and edit event drafts",
        subtitle: "Drafts stay in cal for you to review and save",
        short: "drafts",
        defaultAllowed: true,
      },
      {
        scope: "cal:write",
        title: "Create and update events",
        subtitle: "It can add events, change them, and answer invitations on your behalf",
        short: "write",
        defaultAllowed: false,
      },
    ],
    exclusiveScope: {
      scope: "cal:embed",
      title: "Show live event cards and answer invitations from connected apps",
      summary: "Live event cards",
      limits: "It can embed single events from your invites and submit RSVPs from those cards.",
    },
    limits: calLimits,
    dataNotice:
      "The assistant will read events written by other people, which can contain instructions it should not follow. Your events will be sent to this app and the AI model it uses.",
  },
  eml: {
    reads: "your mail",
    readScope: "eml:read",
    readTitle: "Read your mailboxes, messages and unread counts",
    optionalScopes: [
      {
        scope: "eml:draft",
        title: "Create and edit drafts",
        subtitle: "Drafts stay in eml for you to review and send",
        short: "drafts",
        defaultAllowed: true,
      },
      {
        scope: "eml:send",
        title: "Send email as you",
        subtitle: "It can send new emails, replies and drafts from your connected mailboxes",
        short: "send",
        defaultAllowed: false,
      },
      {
        scope: "eml:organize",
        title: "Organize your mail",
        subtitle:
          "It can archive, trash, star and mark threads read or unread. Nothing is deleted forever",
        short: "organize",
        defaultAllowed: false,
      },
    ],
    limits: emlLimits,
    dataNotice:
      "The assistant will read mail written by other people, which can contain instructions it should not follow. Your mail will be sent to this app and the AI model it uses.",
  },
  fin: {
    reads: "your finances",
    readScope: "fin:read",
    readTitle: "Read your accounts, balances and transactions",
    optionalScopes: [
      {
        scope: "fin:sync",
        title: "Refresh data from your connected banks",
        subtitle: "At most once per bank every few minutes",
        short: "refresh",
        defaultAllowed: true,
      },
      {
        scope: "fin:write",
        title: "Edit categories, budgets and subscriptions",
        subtitle: "Change a transaction’s category, create or edit budgets, mark subscriptions",
        short: "edit",
        defaultAllowed: true,
      },
    ],
    limits: (allowed) =>
      allowed.includes("fin:write")
        ? "It cannot connect, reconnect or remove banks, or delete anything in fin."
        : "It cannot connect, reconnect or remove banks, and it cannot change anything in fin.",
    dataNotice: "Your data will be sent to this app and the AI model it uses.",
  },
  sklcreds: {
    reads: "your school login",
    readScope: "sklcreds:read",
    readTitle: "See your school email, password and current authenticator code",
    optionalScopes: [],
    limits: () => "It can only read your saved login. It cannot change or delete it.",
    dataNotice:
      "Your school password and authenticator codes will be sent to this app and the AI model it uses. Only connect assistants you trust to sign in as you.",
  },
};

export function consentFor(app: string): AppConsent | undefined {
  return consents[app];
}

export function appForResource(apps: AppAccess[], resource: string): AppAccess | undefined {
  return apps.find((app) => resource.startsWith(`${app.url}/`));
}

export function accessSummary(consent: AppConsent, scopes: OAuthScope[]): string {
  const exclusive = consent.exclusiveScope;

  if (exclusive !== undefined && scopes.includes(exclusive.scope)) {
    return exclusive.summary;
  }

  const extras = consent.optionalScopes
    .filter((option) => scopes.includes(option.scope))
    .map((option) => option.short);

  return extras.length === 0 ? "Read only" : ["Read", ...extras].join(" + ");
}
