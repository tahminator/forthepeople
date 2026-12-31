const longestSongSeconds = 10_800;
const msPerSecond = 1000;

export function positionInSeconds(state?: MediaPositionState): MediaPositionState | undefined {
  if (state?.duration === undefined || state.duration <= longestSongSeconds) {
    return state;
  }

  return {
    ...state,
    duration: state.duration / msPerSecond,
    position: (state.position ?? 0) / msPerSecond,
  };
}
