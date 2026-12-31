import { isDesktopApp } from "@/lib/desktop";

function DesktopTerms() {
  return (
    <div className="flex flex-col gap-4 type-body">
      <p>
        spot runs on this computer and talks to Spotify directly. Your Spotify sign-in is kept in
        the macOS Keychain or Windows Credential Manager.
      </p>
      <p>
        Spotify limits how many people can use spot, so this app tells the operator’s server who
        you are when you sign in and when it opens. It sends a Spotify pass that expires within an
        hour. The server uses it once to read your Spotify name and ID, keeps those, and throws the
        pass away. This doesn’t happen if you use your own Client ID.
      </p>
      <p>
        Disconnecting Spotify in Settings removes the sign-in from this computer. Playing music needs
        Spotify Premium.
      </p>
    </div>
  );
}

export function TermsText() {
  if (isDesktopApp) {
    return <DesktopTerms />;
  }

  return (
    <div className="flex flex-col gap-4 type-body">
      <p>
        spot runs on a server kept by its operator. It keeps the Spotify sign-in you give it, so you
        can play your music and see your library without signing in to Spotify each time.
      </p>
      <p className="font-semibold">
        The operator uses your Spotify connection only to run spot for you, never for anything else.
      </p>
      <p>
        Your Spotify sign-in is encrypted before it is stored. Your library, searches and playback
        go straight between your device and Spotify. They are not stored on the server, sold or
        shared.
      </p>
      <p>
        AI assistants you connect can see the song you’re playing and the device it’s on. Connect
        only assistants you trust, and cut one off at any time from Settings → MCP.
      </p>
      <p>
        Spotify limits how many people can use spot, so the operator can see your Spotify name and
        which of spot’s apps you use.
      </p>
      <p>
        You can disconnect Spotify or delete your spot account and all of its data from Settings.
        Spotify’s own terms still apply, and playing music needs Spotify Premium.
      </p>
    </div>
  );
}
