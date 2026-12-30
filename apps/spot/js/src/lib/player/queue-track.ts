import { toast } from "sonner";

import { player } from "@/lib/player/player";
import type { Track } from "@/lib/spotify/models";

export async function queueTrack(track: Track): Promise<void> {
  if (await player.addToQueue(track)) {
    toast.success("Added to queue");
  }
}
