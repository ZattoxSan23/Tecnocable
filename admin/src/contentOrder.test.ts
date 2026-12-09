import { describe, expect, it } from "vitest";
import { orderEpisodes, orderSeasons } from "./contentOrder";

describe("numeric series content order", () => {
  it("orders episodes numerically instead of by title or registration order", () => {
    const episodes = [
      { id: "ten", episode_number: 10, title: "Antes" },
      { id: "two", episode_number: 2, title: "Último" },
      { id: "one", episode_number: 1, title: "Medio" },
    ];
    expect(orderEpisodes(episodes).map((episode) => episode.id)).toEqual(["one", "two", "ten"]);
    expect(episodes.map((episode) => episode.id)).toEqual(["ten", "two", "one"]);
  });

  it("keeps equal episode numbers stable by title and id", () => {
    expect(orderEpisodes([
      { id: "b", episode_number: 2, title: "Beta" },
      { id: "a", episode_number: 2, title: "Alfa" },
    ]).map((episode) => episode.id)).toEqual(["a", "b"]);
  });

  it("orders seasons by their numeric season number", () => {
    expect(orderSeasons([
      { id: "s10", season_number: 10 },
      { id: "s2", season_number: 2 },
      { id: "s1", season_number: 1 },
    ]).map((season) => season.id)).toEqual(["s1", "s2", "s10"]);
  });
});
