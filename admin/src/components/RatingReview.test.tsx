import { describe, expect, it } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import { RatingReview } from "./RatingReview";

describe("RatingReview", () => {
  it("distinguishes loading, provider error and absent Peru classification", () => {
    const base = { selected: null, reason: "", onSelect: () => {}, onReasonChange: () => {} };
    expect(renderToStaticMarkup(<RatingReview {...base} loading candidates={[]} />)).toContain("Consultando clasificaciones");
    expect(renderToStaticMarkup(<RatingReview {...base} error="timeout" candidates={[]} />)).toContain("Proveedor temporalmente no disponible");
    const foreign = renderToStaticMarkup(<RatingReview {...base} currentAge="18+" candidates={[{provider:"TMDB",country:"US",system:"TMDB_RELEASE_DATES",raw_rating:"R",suggested_level:"18+",mapping_version:"v2",media_type:"movie",reference:"https://tmdb.test/42"}]} />);
    expect(foreign).toContain("TMDB no tiene clasificación para Perú");
    expect(foreign).toContain("equivalencia automática");
    expect(foreign).toContain("18+");
  });

  it("reports unrecognized Peru evidence and OMDb evidence accurately", () => {
	const base = { selected: null, reason: "", onSelect: () => {}, onReasonChange: () => {} };
	const pe = renderToStaticMarkup(<RatingReview {...base} candidates={[{provider:"TMDB",country:"PE",system:"TMDB_RELEASE_DATES",raw_rating:"XYZ",mapping_version:"v1",media_type:"movie",reference:"https://tmdb.test/42"}]} />);
	expect(pe).toContain("etiqueta de Perú sin equivalencia");
	expect(pe).not.toContain("TMDB no tiene clasificación para Perú");
	const omdb = renderToStaticMarkup(<RatingReview {...base} candidates={[{provider:"OMDB",country:"US",system:"OMDB_RATED",raw_rating:"R",mapping_version:"v1",media_type:"movie",reference:"https://imdb.test/42"}]} />);
	expect(omdb).toContain("OMDb presenta");
	expect(omdb).not.toContain("TMDB no tiene clasificación para Perú");
	const unknown = renderToStaticMarkup(<RatingReview {...base} candidates={[{provider:"TMDB",country:"US",system:"TMDB_RELEASE_DATES",raw_rating:"NR",mapping_version:"v2",media_type:"movie",reference:"https://tmdb.test/42"}]} />);
	expect(unknown).toContain("revisión editorial");
  });

  it("flags conflicting Peru editions even when one label is recognized", () => {
	const candidates = [
	  {provider:"TMDB",country:"PE",system:"TMDB_RELEASE_DATES",raw_rating:"13+",suggested_level:"13+",mapping_version:"v1",media_type:"movie",reference:"https://tmdb.test/42",edition:"2020"},
	  {provider:"TMDB",country:"PE",system:"TMDB_RELEASE_DATES",raw_rating:"UNKNOWN",mapping_version:"v1",media_type:"movie",reference:"https://tmdb.test/42",edition:"2022"},
	];
	const html = renderToStaticMarkup(<RatingReview candidates={candidates} selected={null} reason="" onSelect={() => {}} onReasonChange={() => {}} />);
	expect(html).toContain("conflicto entre certificaciones de Perú");
	expect(html).toContain("revisión editorial");
  });
  it("opens review when refreshed evidence differs from the saved decision", () => {
    const html=renderToStaticMarkup(<RatingReview candidates={[{provider:"TMDB",country:"GB",system:"TMDB_RELEASE_DATES",raw_rating:"18",suggested_level:"18+",mapping_version:"v2",media_type:"movie",reference:"https://tmdb.test/42"}]} currentAge="13+" selected={null} reason="" onSelect={()=>{}} onReasonChange={()=>{}} />);
    expect(html).toContain("difieren de la edad guardada");
    expect(html).toContain("La decisión vigente se conserva");
  });
});
