import { readFileSync } from "node:fs";
import { describe, expect, it } from "vitest";

const source = readFileSync(new URL("./main.tsx", import.meta.url), "utf8");
const styles = readFileSync(new URL("./styles.css", import.meta.url), "utf8");

describe("device activation copy", () => {
  it("distinguishes the one-time TV pairing code from the parental PIN", () => {
    expect(source).toContain("Código de vinculación del televisor");
    expect(source).toContain("El código vence y se usa una sola vez; no es tu PIN parental.");
  });
});

function declaration(name: string) {
  const start = source.search(new RegExp(`^(?:function|type) ${name}\\b`, "m"));
  if (start < 0) return "";
  return source.slice(start).split(/\n(?=function |type |const Root)/)[0];
}

describe("adult catalog admin contracts", () => {
  it.each(["AdminMovie", "AdminSeries"])("includes adult classification in %s", (name) => {
    expect(declaration(name)).toContain("adult: boolean;");
  });

  it.each(["MovieForm", "SeriesAdmin", "Categories", "Channels"])("%s creates with a role-protected adult field", (name) => {
    const form = declaration(name);
    expect(form).toContain("[adult, setAdult] = useState(false)");
    expect(form).toContain("<AdultContentField");
    expect(form).toContain('session.role === "SUPER_ADMIN" ? { adult');
  });

  it.each(["MovieEditDialog", "SeriesEditDialog", "CategoryEditDialog", "ChannelEditDialog"])("%s preserves classification and omits it for managers", (name) => {
    const form = declaration(name);
    expect(form).toContain("role: string;");
    expect(form).toContain("[adult, setAdult] = useState(item.adult)");
    expect(form).toContain("<AdultContentField");
    expect(form).toContain('role === "SUPER_ADMIN" ? { adult');
  });

  it("labels the checkbox, explains inheritance and disables manager classification", () => {
    const field = declaration("AdultContentField");
    expect(field).toContain('<label className="check-field">');
    expect(field).toContain("Contenido para adultos");
    expect(field).toContain("Solo perfiles adultos con PIN podrán verlo.");
    expect(field).toContain("Solo Super Admin puede clasificar contenido adulto");
    expect(field).toContain("Heredado de la categoría seleccionada.");
    expect(field).toContain('disabled={role !== "SUPER_ADMIN" || inherited}');
    expect(field).toContain("checked={adult || inherited}");
    expect(field).toContain("aria-describedby={hintId}");
  });

  it.each(["Channels", "ChannelEditDialog"])("%s inherits by category ID, including renamed categories", (name) => {
    const form = declaration(name);
    expect(form).toMatch(/categories\.find\(\([^)]*\) => [^.]+\.id === category\)\?\.adult/);
    expect(form).toContain("inherited={inheritedAdult}");
    expect(form).toContain("adult: adult || inheritedAdult");
    expect(form).not.toMatch(/\.name\s*===\s*["']Adultos/);
    expect(form).toContain('disabled={session.role !== "SUPER_ADMIN" && x.adult}'.replace("session.role", name === "Channels" ? "session.role" : "role"));
  });

  it.each(["Movies", "Categories", "Channels", "SeriesAdmin"])("%s shows an adult status pill", (name) => {
    expect(declaration(name)).toMatch(/<Status[^>]*label="Contenido adulto"/);
  });

  it.each(["MovieEditDialog", "SeriesEditDialog", "CategoryEditDialog", "ChannelEditDialog"])("%s prevents saving an existing adult resource as manager", (name) => {
    expect(declaration(name)).toContain('role !== "SUPER_ADMIN" &&');
    expect(declaration(name)).toMatch(/disabled=\{[^}]*readOnly/);
  });

  it.each(["Movies", "Categories", "Channels"])("%s disables known forbidden row mutations without removing previews", (name) => {
    const page = declaration(name);
    expect(page).toContain('const readOnly = session.role !== "SUPER_ADMIN" &&');
    expect(page).toMatch(/disabled=\{readOnly[^}]*\}/);
    expect(page).toContain("Solo Super Admin puede modificar contenido adulto.");
  });

  it("disables mutations inherited from the selected adult series", () => {
    const page = declaration("SeriesAdmin");
    expect(page).toContain('const readOnly = session.role !== "SUPER_ADMIN" && !!series.find((item) => item.id === seriesId)?.adult');
    expect(page).toContain("disabled={readOnly || !seriesId}");
    expect(page).toContain("disabled={readOnly || introActive || introRequesting}");
    expect(page).toContain("<ProcessingStatus readOnly={readOnly}");
    expect(page).toContain("<MarkerAnalysisStatus readOnly={readOnly}");
  });

  it.each(["ProcessingStatus", "MarkerAnalysisStatus"])("%s preserves status reads while disabling adult mutations", (name) => {
    const component = declaration(name);
    expect(component).toContain("readOnly = false");
    expect(component).toMatch(/disabled=\{readOnly/);
  });

  it("protects featured mutations using the classification returned by the API", () => {
    expect(declaration("FeaturedItem")).toContain("adult: boolean;");
    const page = declaration("Featured");
    expect(page).toContain('const readOnly = session.role !== "SUPER_ADMIN" && x.adult');
    expect(page.match(/disabled=\{readOnly\}/g)).toHaveLength(3);
  });

  it("keeps the movie adult checkbox in the existing horizontal check-field layout", () => {
    expect(styles).toMatch(/\.check-field,\s*\.movie-form \.check-field\s*\{\s*display: flex;/);
  });
});

describe("global profile template admin contracts", () => {
  it("restricts both navigation and page rendering to SUPER_ADMIN", () => {
    expect(declaration("Nav")).toMatch(/role === "SUPER_ADMIN"\s*\?\s*\[\["Perfiles predefinidos", "profile-templates"\]\]/);
    expect(declaration("App")).toContain('page === "profile-templates" && session.role === "SUPER_ADMIN"');
    expect(declaration("title")).toContain('"profile-templates": "Perfiles predefinidos"');
  });

  it("lists, creates and edits global template fields through the admin API", () => {
    const page = declaration("ProfileTemplates");
    expect(page).toContain('"/admin/profile-templates"');
    expect(page).toContain("`/admin/profile-templates/${editing.id}`");
    expect(page).toContain('method: editing ? "PATCH" : "POST"');
    for (const field of ["name", "profile_type", "maturity_level", "avatar_key", "display_order", "enabled"]) {
      expect(page).toContain(`draft.${field}`);
    }
    expect(page).toContain("slug: editing?.slug ??");
    expect(page).toContain("setEditing(item)");
  });

  it("removes level 18 and resets the value when switching to KIDS", () => {
    const page = declaration("ProfileTemplates");
    expect(page).toContain('draft.profile_type === "KIDS" ? [0, 7, 13, 16] : [0, 7, 13, 16, 18]');
    expect(page).toContain('profile_type === "KIDS" && draft.maturity_level === 18 ? 7 : draft.maturity_level');
  });

  it("keeps template management free of customer assignment, profile controls and PINs", () => {
    const page = declaration("ProfileTemplates");
    expect(page).not.toBe("");
    expect(page).not.toMatch(/\bPIN\b|pin_hash|pin_configured|customer_ref|customer_id|\/customers|\/profiles|Asignar|Restablecer/);
  });

  it("uses labeled native inputs, busy guards, visible errors and no new motion", () => {
    const page = declaration("ProfileTemplates");
    for (const label of ["Nombre", "Tipo de perfil", "Madurez permitida", "Avatar", "Orden"]) {
      expect(page).toContain(`<Field label="${label}"`);
    }
    expect(page).toContain("<form");
    expect(page).toContain('disabled={busy}');
    expect(page).toContain('className="error" role="alert"');
    expect(page).toContain("finally");
    expect(page).not.toMatch(/—|AnimatePresence|motion\./);
  });

  it("can create a template on a LAN HTTP origin without secure-context-only UUID APIs", () => {
    expect(declaration("ProfileTemplates")).not.toContain("crypto.randomUUID()");
  });
});

describe("series selection ownership contracts", () => {
  const page = declaration("SeriesAdmin");
  const block = (start: string, end: string) => {
    const index = page.indexOf(start);
    return index < 0 ? "" : page.slice(index, page.indexOf(end, index));
  };

  it("clears adult children synchronously when selecting an ordinary series", () => {
    const select = block("const selectSeries =", "const loadSeries =");
    expect(select).toContain("selection.current.seriesId = id");
    expect(select).toContain("selection.current.seasonsRequest += 1");
    expect(select).toContain("setSeriesId(id)");
    expect(select).toContain("setSeasons([])");
    expect(select).toContain('selectSeason("")');
    expect(select).toContain("setEditingSeries(null)");
    expect(page).toContain("onClick={() => selectSeries(x.id)}");
    expect(page).not.toContain("setSeriesId((current)");
    expect(page).not.toContain("setSeriesId(created.id)");
  });

  it("clears episodes and stale child dialogs before displaying a different season", () => {
    const select = block("const selectSeason =", "const selectSeries =");
    for (const required of [
      "selection.current.seasonId = id", "selection.current.episodesRequest += 1",
      "setSeasonId(id)", "setEpisodes([])", "setEditingSeason(null)",
      "setEditingEpisode(null)", "setPreview(null)", "setDeleting(null)",
      "setHardDeleting(null)", "setIntroActive(false)",
    ]) expect(select).toContain(required);
    expect(page).toContain("onClick={() => selectSeason(x.id)}");
    expect(page).not.toContain("setSeasonId((current)");
  });

  it.each([
    ["Seasons", "seriesId", "seasonsRequest", "setSeasons(x.items)", "const loadEpisodes ="],
    ["Episodes", "seasonId", "episodesRequest", "setEpisodes(x.items)", "useEffect(() =>"],
  ])("ignores obsolete and out-of-order %s responses and handles current load errors", (kind, owner, counter, write, end) => {
    const load = block(`const load${kind} =`, end);
    expect(load).toContain(`if (!id || id !== selection.current.${owner}) return;`);
    expect(load).toContain(`const requestId = ++selection.current.${counter}`);
    const guard = `if (id !== selection.current.${owner} || requestId !== selection.current.${counter}) return;`;
    expect(load).toContain(guard);
    expect(load.indexOf(guard)).toBeLessThan(load.indexOf(write));
    expect(load).toContain("catch (error)");
    expect(load.match(new RegExp(`requestId !== selection\\.current\\.${counter}`, "g"))).toHaveLength(2);
  });

  it("keeps current ordinary data editable without resetting an unchanged selection", () => {
    expect(block("const selectSeries =", "const loadSeries =")).toContain("if (selection.current.seriesId === id) return;");
    expect(block("const selectSeason =", "const selectSeries =")).toContain("if (selection.current.seasonId === id) return;");
    expect(page).toContain('const readOnly = session.role !== "SUPER_ADMIN" && !!series.find((item) => item.id === seriesId)?.adult');
    expect(page).toContain("disabled={readOnly || !seriesId}");
    expect(page).toContain("x.items.some((season) => season.id === selection.current.seasonId)");
  });

  it("does not install a season created for the previously selected series", () => {
    const create = block("const createSeason =", "const updateSeason =");
    expect(create).toContain("if (selection.current.seriesId !== seriesId) return;");
    expect(create.indexOf("if (selection.current.seriesId !== seriesId) return;")).toBeLessThan(create.indexOf("selectSeason(result.id)"));
  });
});
