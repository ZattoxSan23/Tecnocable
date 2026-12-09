import { describe, expect, it } from "vitest";
import { readFileSync } from "node:fs";
import { commitBannerReplacement, campaignScheduleStatus, campaignTiming, campaignDurationError, clearMaterialSchedule, hasMaterialScheduleLimits, formatDuration, limaDateTimeValue, normalizeActiveDays, preferredDurationUnit, secondsFromUnit, toLimaISOString } from "./advertising";

describe("campaign timing by placement", () => {
  const base = { placements: ["PLAYBACK"], display_seconds: 10, repeat_after_seconds: 60 };
  const policy = { interval_seconds: 7200, entry_grace_seconds: 45, enabled: true, version: 2 };

  it("uses the loaded two-hour policy for playback without promising a one-minute repeat", () => {
    expect(campaignTiming(base, policy)).toEqual(["Reproducción: visible 10 s; disponible después de 2 h acumuladas por perfil y 45 s de gracia al entrar. Requiere pedido activo y capacidad disponible. Las reducciones se aplican a ciclos sin anuncio pendiente; los aumentos, al siguiente ciclo."]);
  });

  it("keeps catalog repetition independent of playback policy", () => {
    expect(campaignTiming({ ...base, placements: ["CATALOG"] }, policy)).toEqual(["Catálogo: visible 10 s; repite 1 min después de ocultarse."]);
    expect(campaignTiming({ ...base, placements: ["CATALOG", "PLAYBACK"] }, policy)).toHaveLength(2);
  });

  it("explains failed policy loading and incompatible older playback durations", () => {
    expect(campaignTiming(base, null)[0]).toContain("No se pudo consultar la frecuencia");
    expect(campaignDurationError({ ...base, display_seconds: 31 }, true)).toContain("3 a 30 segundos");
    expect(campaignDurationError({ ...base, display_seconds: 31 }, false)).toBe("");
    expect(campaignDurationError({ ...base, placements: ["CATALOG"], display_seconds: 3600 }, true)).toBe("");
  });
});

describe("commercial campaign selection", () => {
  const commercial = readFileSync(new URL("./components/CommercialAds.tsx", import.meta.url), "utf8");
  const wizard = readFileSync(new URL("./components/AdSaleWizard.tsx", import.meta.url), "utf8");
  const settings = readFileSync(new URL("./components/AdSettings.tsx", import.meta.url), "utf8");
  it("keeps the image editor and sale mounted when switching sections", () => {
    expect(commercial).toContain('{openedMaterial && (');
    expect(commercial).toContain('hidden={tab !== "create" || !showMaterial}');
    expect(commercial).toContain('hidden={tab !== "create" || showMaterial}');
  });
  it("notifies the mounted editor after policy save", () => {
    expect(settings).toContain('window.dispatchEvent(new Event("tcgo-ad-policy-changed"))');
  });
  it("validates older playback materials against current server limits while allowing catalog", () => {
    expect(wizard).toContain('capabilities.playback.display_seconds.min');
    expect(wizard).toContain('capabilities.playback.display_seconds.max');
    expect(wizard).toContain('El tiempo visible debe ser de');
    expect(wizard).toContain('catalogOnly');
  });
});

describe("animated banner upload", () => {
  const editor = readFileSync(new URL("./main.tsx", import.meta.url), "utf8");

  it("offers GIF separately from the JPEG crop editor", () => {
    expect(editor).toContain('accept="image/png,image/jpeg,image/gif"');
    expect(editor).toContain("inspectGifBytes");
    expect(editor).toContain("uploadAnimatedBanner");
    expect(editor).toContain('body.append("banner", animatedFile');
  });
});

describe("campaign time helpers", () => {
  it("treats image dates and daily limits as optional", () => {
    const limited = { starts_at: "2026-09-29T16:00:00-05:00", ends_at: "2026-09-30T15:58:00-05:00", active_days: [2], daily_start_minute: 600, daily_end_minute: 1200 };
    expect(hasMaterialScheduleLimits(limited)).toBe(true);
    expect(clearMaterialSchedule(limited)).toEqual({ starts_at: undefined, ends_at: undefined, active_days: [], daily_start_minute: 0, daily_end_minute: 1440 });
    expect(hasMaterialScheduleLimits(clearMaterialSchedule(limited))).toBe(false);
  });
  it("stores minutes and hours as seconds", () => {
    expect(secondsFromUnit(5, "minutes")).toBe(300);
    expect(secondsFromUnit(1, "hours")).toBe(3600);
  });

  it("shows a human-readable duration", () => {
    expect(formatDuration(90)).toBe("1 min 30 s");
    expect(formatDuration(7200)).toBe("2 h");
  });

  it("opens durations in the easiest exact unit", () => {
    expect(preferredDurationUnit(10)).toBe("seconds");
    expect(preferredDurationUnit(300)).toBe("minutes");
    expect(preferredDurationUnit(3600)).toBe("hours");
    expect(preferredDurationUnit(90)).toBe("seconds");
  });

  it("serializes form time as Peru time instead of browser time", () => {
    expect(toLimaISOString("2026-09-22T18:30")).toBe("2026-09-22T18:30:00-05:00");
  });

  it("keeps optional dates empty and renders UTC dates in Lima time", () => {
    expect(limaDateTimeValue("0001-01-01T00:00:00Z")).toBe("");
    expect(limaDateTimeValue("2026-09-22T23:30:00Z")).toBe("2026-09-22T18:30");
  });

  it("normalizes an unrestricted schedule from a nullable API array", () => {
    expect(normalizeActiveDays(null)).toEqual([]);
    expect(normalizeActiveDays([1, 5])).toEqual([1, 5]);
  });
});

describe("campaign wizard contract", () => {
  const source = readFileSync(new URL("./main.tsx", import.meta.url), "utf8");

  it("loads real delivery policy for existing materials", () => {
    expect(source).toContain('request<DeliveryPolicy>("/admin/ads/delivery-policy", session)');
    expect(source).toContain('campaignTiming(item, policy)');
  });

  it("loads a season and its episodes only after the parent selection", () => {
    const picker=readFileSync(new URL("./components/AdSaleMaterialSettings.tsx", import.meta.url), "utf8");
    expect(picker).toContain('kind="seasons"');
    expect(picker).toContain('disabled={!seriesID}');
    expect(picker).toContain('filters={{ series_id: seriesID }}');
    expect(picker).toContain('kind="episodes"');
    expect(picker).toContain('disabled={!seasonID}');
    expect(picker).toContain('filters={{ season_id: seasonID }}');
  });

  it("keeps test campaigns server-gated and initially reviewed as drafts", () => {
    expect(source).toContain('"/admin/ads/demo"');
    expect(source).toContain("demoEnabled &&");
    expect(source).toContain("2 imágenes de prueba creadas como borradores");
    expect(source).toContain("Crear 2 campañas de prueba");
  });

  it("restores destination parents while editing a season or episode", () => {
    expect(source).toContain("series_id?: string");
    expect(source).toContain("season_id?: string");
    const picker=readFileSync(new URL("./components/AdSaleMaterialSettings.tsx", import.meta.url), "utf8");
    expect(picker).toContain("series_id: id");
    expect(picker).toContain("season_id: id");
  });

  it("refreshes visible campaign statuses while the admin page stays open", () => {
    expect(source.includes("setInterval(() => setNow(new Date()), 60_000)")).toBe(true);
    expect(source.includes("campaignScheduleStatus(item, now)")).toBe(true);
  });

  it("defaults new campaigns to the playback placement", () => {
    expect(source.includes('placements: ["PLAYBACK"]')).toBe(true);
  });

  it("keeps the previous asset until a replacement upload succeeds", () => {
    const original = { asset_id: "old", asset_url: "/assets/old.png", name: "Campaña" };
    expect(commitBannerReplacement(original, { asset_id: "new", url: "/assets/new.jpg" }))
      .toEqual({ asset_id: "new", asset_url: "/assets/new.jpg", name: "Campaña" });
    expect(original.asset_id).toBe("old");
    expect(source).not.toContain("setDraft((current) => beginBannerReplacement(current))");
    expect(source).toContain("commitBannerReplacement(current, result)");
    expect(source).toContain("height_fraction: heightFraction");
    expect(source).toContain("if (cropFile) return setMessage(");
  });

  it("allows retrying the same PNG after an upload error", () => {
    expect(source).toContain('event.target.value = ""');
  });

  it("offers permanent deletion only to a super admin with a confirmation", () => {
    expect(source).toContain('session.role === "SUPER_ADMIN" && <button');
    expect(source).toContain('session.role === "SUPER_ADMIN" && <div className="ad-material-delete"');
    expect(source).toContain('`/admin/ads/${deletingCampaign.id}/permanent`');
    expect(source).toContain('confirmLabel="Sí, eliminar material"');
  });
});

describe("campaign schedule status", () => {
  const now = new Date("2026-09-22T18:30:00-05:00");
  const base = { published: true, timezone: "America/Lima", active_days: [] as number[], daily_start_minute: 0, daily_end_minute: 1440 };

  it("distinguishes draft, upcoming and expired campaigns", () => {
    expect(campaignScheduleStatus({ ...base, published: false }, now)).toBe("Borrador");
    expect(campaignScheduleStatus({ ...base, starts_at: "2026-09-23T00:00:00-05:00" }, now)).toBe("Programada");
    expect(campaignScheduleStatus({ ...base, ends_at: "2026-09-22T18:30:00-05:00" }, now)).toBe("Vencida");
  });

  it("explains a campaign outside its local day or hour", () => {
    expect(campaignScheduleStatus({ ...base, active_days: [1] }, now)).toBe("Fuera de horario");
    expect(campaignScheduleStatus({ ...base, daily_start_minute: 1200, daily_end_minute: 1320 }, now)).toBe("Fuera de horario");
    expect(campaignScheduleStatus(base, now)).toBe("Publicada");
  });

  it("matches the backend's unrestricted legacy schedule", () => {
    expect(campaignScheduleStatus({ ...base, daily_end_minute: 0 }, now)).toBe("Publicada");
  });
});

describe("TV preview contract", () => {
  const page = readFileSync(new URL("./main.tsx", import.meta.url), "utf8");
  const styles = readFileSync(new URL("./styles.css", import.meta.url), "utf8");
  const preview = readFileSync(new URL("./components/AdPlayerPreview.tsx", import.meta.url), "utf8");
  it("reveals a newly selected image even if preview controls were previously visible", () => {
    const imageChange = preview.match(/useEffect\(\(\) => \{([^}]+)\}, \[imageUrl, placement\]\)/)?.[1];
    expect(imageChange).toContain("setControls(false)");
    expect(preview).toContain("animated && reducedMotion ? stillFrame : imageUrl");
  });
  it("keeps a 16:9 frame and fills the lower eighth without stretching the banner", () => {
    expect(styles).toMatch(/\.ad-player-preview__screen\s*\{[^}]*aspect-ratio:\s*16\s*\/\s*9/s);
    expect(styles).toMatch(/\.ad-player-preview__banner\s*\{[^}]*height:\s*12\.5%/s);
    expect(styles).toMatch(/\.ad-player-preview__banner img\s*\{[^}]*object-fit:\s*cover/s);
    expect(preview).toContain("imageStyle");
    expect(preview).toContain("bannerBackground");
    expect(page).toContain("<AdPlayerPreview");
    expect(styles).toContain("prefers-reduced-motion: reduce");
  });

  it("shows the whole image edge to edge and raises the banner gently", () => {
    expect(styles).toMatch(/\.ad-player-preview__banner\s*\{[^}]*right:\s*0;[^}]*left:\s*0;/s);
    expect(styles).toMatch(/\.ad-player-preview__banner img\s*\{[^}]*width:\s*100%;[^}]*object-fit:\s*cover/s);
    expect(styles).toMatch(/\.ad-player-preview__banner\.is-visible\s*\{[^}]*transform 280ms cubic-bezier\(/s);
    expect(styles).toMatch(/\.ad-player-preview__banner\s*\{[^}]*transform 160ms cubic-bezier\(/s);
    expect(preview).toContain("displaySeconds");
    expect(preview).toContain("repeatAfterSeconds");
  });

  it("previews catalog-only campaigns as catalog rather than playback", () => {
    expect(page.includes('placement={draft.placements.includes("PLAYBACK") ? "PLAYBACK" : "CATALOG"}')).toBe(true);
  });

  it("does not claim all nonstandard ratios leave side margins", () => {
    expect(page.includes("Puede dejar márgenes laterales en TV")).toBe(false);
  });
});
it('uses server display limits when validating a playback material',()=>{
 expect(campaignDurationError({placements:['PLAYBACK'],display_seconds:8,repeat_after_seconds:300},true,{min:10,max:20})).toContain('10 a 20');
});
