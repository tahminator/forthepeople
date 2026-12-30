import { TextField } from "@forthepeople/ui/components/text-field";
import { Button } from "@forthepeople/ui/components/ui/button";
import { Spinner } from "@forthepeople/ui/components/ui/spinner";
import { formText } from "@forthepeople/ui/lib/form-data";

const defaultSong = "https://open.spotify.com/track/4cOdK2wGLETKBW3PvgPWqT";

interface SongFormProps {
  ready: boolean;
  starting: boolean;
  onPlay: (track: string) => void;
}

export function SongForm({ ready, starting, onPlay }: SongFormProps) {
  return (
    <form
      className="flex flex-col gap-4"
      onSubmit={(event) => {
        event.preventDefault();
        onPlay(formText(new FormData(event.currentTarget), "song"));
      }}
    >
      <TextField
        label="Song link"
        name="song"
        defaultValue={defaultSong}
        required
        autoComplete="off"
        spellCheck={false}
      />
      <Button type="submit" size="lg" disabled={!ready || starting}>
        {starting ? <Spinner /> : null}
        Play song
      </Button>
    </form>
  );
}
