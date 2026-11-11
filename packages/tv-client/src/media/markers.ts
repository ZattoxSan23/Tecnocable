export interface EpisodeMarkers {
  intro_start_seconds: number;
  intro_end_seconds: number;
  credits_start_seconds: number | null;
}

export function playbackMarkerState(position: number, duration: number, markers: EpisodeMarkers | null, nextEpisodeAvailable: boolean) {
  const introStart = markers?.intro_start_seconds;
  const introEnd = markers?.intro_end_seconds;
  const creditsStart = markers?.credits_start_seconds;
  const validIntro = Number.isFinite(introStart) && Number.isFinite(introEnd) && introStart! >= 0 && introEnd! > introStart!;
  const atIntro = validIntro && position >= introStart! && position < introEnd!;
  const atCredits = Number.isFinite(creditsStart) && creditsStart! > 0 && position >= creditsStart!;
  const nearEnd = Number.isFinite(duration) && duration > 8 && position >= duration - 8;
  return { showSkipIntro: atIntro, showSkipCredits: atCredits, showNextEpisode: nextEpisodeAvailable && (atCredits || nearEnd) };
}
