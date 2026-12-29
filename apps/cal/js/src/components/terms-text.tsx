export function TermsText() {
  return (
    <div className="flex flex-col gap-4 type-body">
      <p>
        cal runs on a server kept by its operator. To show you your calendars, cal signs in to the
        Google accounts you add.
      </p>
      <p className="font-semibold">
        The operator uses your Google accounts and calendar data only to run cal for you, never for
        anything else.
      </p>
      <p>
        Running cal means syncing your calendar lists and events, showing your Google Tasks if you
        allow it, keeping what it needs to show them quickly, sending reminders and notifications
        you enable, and creating, updating, deleting or answering events and tasks when you ask it
        to. Your calendar data is not sold, shared, or used for the operator’s own purposes.
      </p>
      <p>
        Google refresh tokens that cal keeps for your accounts are encrypted before they are stored.
      </p>
      <p>
        You can cut cal off at any time by removing an account in cal or by revoking cal from your
        Google account’s third-party access. You can also delete your cal account and all of its
        data from Settings.
      </p>
    </div>
  );
}
