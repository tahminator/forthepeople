export function TermsText() {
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
        When you open a song’s lyrics, your device asks LRCLIB, a free lyrics database, for them. It
        gets the song’s title, artist and length, and nothing about your account.
      </p>
      <p>
        AI assistants you connect can see the song you’re playing and the device it’s on. If you
        allow it, they can also see your devices and change what plays. Connect only assistants you
        trust, and cut one off at any time from Settings → MCP.
      </p>
      <p>
        Spotify limits how many people can use spot, so the operator can see your Spotify name and
        which of spot’s apps you use.
      </p>
      <p>
        The desktop app keeps your spot sign-in in the macOS Keychain or Windows Credential Manager.
      </p>
      <p>
        You can disconnect Spotify or delete your spot account and all of its data from Settings.
        Spotify’s own terms still apply, and playing music needs Spotify Premium.
      </p>
    </div>
  );
}
