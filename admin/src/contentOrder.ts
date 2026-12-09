type EpisodeOrder = { id: string; episode_number: number; title: string };
type SeasonOrder = { id: string; season_number: number };

export function orderEpisodes<T extends EpisodeOrder>(items: readonly T[]): T[] {
  return [...items].sort((left, right) =>
    left.episode_number - right.episode_number ||
    left.title.localeCompare(right.title, "es", { sensitivity: "base" }) ||
    left.id.localeCompare(right.id),
  );
}

export function orderSeasons<T extends SeasonOrder>(items: readonly T[]): T[] {
  return [...items].sort((left, right) =>
    left.season_number - right.season_number || left.id.localeCompare(right.id),
  );
}
