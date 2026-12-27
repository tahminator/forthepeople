export function TermsText() {
  return (
    <div className="flex flex-col gap-4 type-body">
      <p>
        sklcreds runs on a server kept by its operator. It keeps the school email, password and
        authenticator key you save, and gives them to the AI assistants you connect so they can sign
        in to your school’s sites for you.
      </p>
      <p className="font-semibold">
        The operator uses your school login only to run sklcreds for you, never for anything else.
      </p>
      <p>
        Running sklcreds means storing your login, making authenticator codes from your key, and
        sending your email, password and a current code to each assistant you connect when it asks.
        sklcreds never signs in to your school itself. Your login is not sold, shared, or used for
        the operator’s own purposes.
      </p>
      <p>
        Your password and authenticator key are encrypted before they are stored. Assistants you
        connect receive them in plain text, so connect only assistants you trust.
      </p>
      <p>
        You can cut an assistant off at any time from Settings → Apps, delete your saved login from
        the main page, or delete your sklcreds account and all of its data from Settings. Changing
        your school password also stops the saved one from working.
      </p>
    </div>
  );
}
