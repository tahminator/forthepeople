export function TermsText() {
  return (
    <div className="flex flex-col gap-4 type-body">
      <p>
        eml runs on a server kept by its operator. To show you your mail, eml signs in to the
        mailboxes you add, with Google or with the server and password of your custom domain.
      </p>
      <p className="font-semibold">
        The operator uses your mailboxes and mail only to run eml for you, never for anything else.
      </p>
      <p>
        Running eml means fetching your messages, drafts and folders, keeping what it needs to show
        them quickly, and sending, saving and changing mail when you ask it to. Your mail is not
        sold, shared, or used for the operator’s own purposes.
      </p>
      <p>
        When a message has a shipping number, eml sends that number, and nothing else from your
        mail, to the package’s carrier to ask where it is.
      </p>
      <p>
        Google sign-ins and custom-domain passwords that eml keeps for your mailboxes are encrypted
        before they are stored.
      </p>
      <p>
        You can cut eml off at any time by removing a mailbox in eml, by removing eml from your
        Google account’s third-party access, or by changing your custom-domain password. You can
        also delete your eml account and all of its data from Settings.
      </p>
    </div>
  );
}
