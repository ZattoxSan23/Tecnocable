import {AdMaterialLibrary} from "./components/AdMaterialLibrary";
import {allowDraftReplacement} from "./adDraftState";
import type {Capabilities} from "./commercial";
import { detectSourceType, vodSourceTypes, isPreparationPending, preparationMessage, safePreparationError, episodeFromURL, saveVodDraft } from "./vodSource";
import { useEffect, useId, useRef, useState } from "react";
import type { FormEvent, ReactNode } from "react";
import { createRoot } from "react-dom/client";
import "./styles.css";
import "./logo.css";
import { ConfirmDialog, PreviewDialog } from "./components/Dialogs";
import { MarkerTimelineEditorDialog } from "./components/MarkerTimelineEditorDialog";
import { AdPlayerPreview } from "./components/AdPlayerPreview";
import { AudiencePage, AudienceSummary } from "./components/AudiencePage";
import { AdvertisingWorkspace } from "./components/CommercialAds";
import { AdBannerCropEditor } from "./components/AdBannerCropEditor";
import type { BannerOutput } from "./components/AdBannerCropEditor";
import { BANNER_WIDTH, bannerHeightFraction, loadExistingBanner } from "./bannerCrop";
import { inspectGifBytes, validateGifBanner, type GifBannerInfo } from "./bannerGif";
import { ActionFeedbackViewport, actionRequestLabels, useActionMessage, publishFeedback } from "./feedback/ActionFeedback";
import type { PreviewSource } from "./components/Dialogs";
import { formatMarkerClock } from "./components/markerTimeline";
import { commitBannerReplacement, campaignScheduleStatus, campaignTiming, campaignDurationError, normalizeActiveDays, type DeliveryPolicy } from "./advertising";
import { limaTime } from "./analytics";

import {useAdminSearch, useSearchFilters, searchAdmin, searchText} from "./search";
import {SearchToolbar} from "./components/SearchToolbar";
import {ContentPicker, type PickedContent} from "./components/ContentPicker";
import {CatalogFilters} from "./components/CatalogFilters";
import {RatingPolicyEditor} from "./components/RatingPolicyEditor";
import {RatingReviewBatch} from "./components/RatingReviewBatch";
import {RatingReview, type RatingCandidate} from "./components/RatingReview";
import {TrailerEditor, parseTrailerLink, parsePreviewClip, type TrailerCandidate} from "./components/TrailerEditor";
import {adminFetch, expireAdminSession, loadAdminSession, logoutAdminSession, tokenExpiresAt} from "./operationsApi";
import {orderEpisodes, orderSeasons} from "./contentOrder";
import {playbackReadiness} from "./playbackReadiness";

type MetadataMovie = {
  rating_warning?: string;
  trailer_candidates?: TrailerCandidate[];
	 rating_candidates?: RatingCandidate[];
  provider: string;
  provider_id: string;
  imdb_id?: string;
  title: string;
  original_title?: string;
  description: string;
  year: number;
  runtime_minutes: number;
  age_rating?: string;
  genres: string[];
  cast?: string[];
  director?: string;
  poster_url?: string;
  backdrop_url?: string;
  provider_rating?: number;
  provider_vote_count?: number;
};
type Session = { token: string; username: string; role: string };

class AdminApiError extends Error {
  constructor(message: string, readonly code: string) { super(message); }
}

async function request<T>(
  path: string,
  session?: Session,
  init?: RequestInit,
): Promise<T> {
  const method = (init?.method ?? "GET").toUpperCase();
  const feedbackScope = `request:${path}`;
  const tracked = !!session && method !== "GET";
  const labels = actionRequestLabels(path, method);
  if (tracked) publishFeedback({ scope: feedbackScope, state: "pending", title: labels.pending });
  let response: Response;
  try { response = await adminFetch(path, session, init); } catch (cause) {
    if (tracked) publishFeedback({ scope: feedbackScope, state: "error", title: `No se pudo contactar al servidor. ${cause instanceof Error ? cause.message : "Revisa la conexión."}` });
    throw cause;
  }
  if (!response.ok) {
    const body = await response.json().catch(() => null);
    const error = new AdminApiError(body?.error?.message ?? "No se pudo completar la acción", body?.error?.code ?? "");
    if (tracked) publishFeedback({ scope: feedbackScope, state: "error", title: `No se completó la acción: ${error.message}` });
    throw error;
  }
  let result: T;
  try { result = response.status === 204 ? (undefined as T) : await response.json() as T; }
  catch {
    const error = new AdminApiError("El servidor devolvió una respuesta incompleta.", "INVALID_RESPONSE");
    if (tracked) publishFeedback({ scope: feedbackScope, state: "error", title: error.message });
    throw error;
  }
  if (tracked) publishFeedback({ scope: feedbackScope, state: "success", title: labels.success });
  return result;
}
function emulatorSourceUrl(value: string) {
  return value
    .replace("://localhost:8081/", "://10.0.2.2:8081/")
    .replace("://0.0.0.0:8081/", "://10.0.2.2:8081/");
}

function App() {
  const [session, setSession] = useState<Session | null>(loadAdminSession);
  const [page, setPageState] = useState("dashboard");
  const [exitReason, setExitReason] = useState<"expired" | null>(null);
  const setPage=(next:string)=>{if(next!==page&&page==="ads"&&!window.dispatchEvent(new Event("tcgo-ad-before-leave",{cancelable:true})))return;setPageState(next)};
  const [jump,setJump]=useState<{kind:string;id:string;nonce:number}|null>(null);
  const logout = () => {
    void logoutAdminSession();
    sessionStorage.removeItem("tcgo-admin");
    setExitReason(null);
    setSession(null);
  };
  useEffect(() => {
    const expired = () => {
      void logoutAdminSession();
      setExitReason("expired");
      setSession(null);
    };
    window.addEventListener("tcgo-admin-expired", expired);
    return () => {
      window.removeEventListener("tcgo-admin-expired", expired);
    };
  }, []);
  useEffect(() => {
    if (!session) return;
    const expiresAt = tokenExpiresAt(session.token);
    const checkExpiry = () => {
      if (!expiresAt || Date.now() >= expiresAt) expireAdminSession(session.token);
    };
    checkExpiry();
    const timer = window.setTimeout(checkExpiry, Math.max(0, (expiresAt ?? 0) - Date.now()));
    document.addEventListener("visibilitychange", checkExpiry);
    window.addEventListener("focus", checkExpiry);
    return () => {
      window.clearTimeout(timer);
      document.removeEventListener("visibilitychange", checkExpiry);
      window.removeEventListener("focus", checkExpiry);
    };
  }, [session]);
  if (!session)
    return (
      <Login
        reason={exitReason}
        onSession={(next) => {
          sessionStorage.setItem("tcgo-admin", JSON.stringify(next));
          setExitReason(null);
          setSession(next);
        }}
      />
    );
  return (
    <>
      <ActionFeedbackViewport />
      <a className="skip-link" href="#main-content">
        Ir al contenido principal
      </a>
      <div className="shell">
        <aside aria-label="Navegación administrativa">
          <div className="brand">
            <img
              src={`${import.meta.env.BASE_URL}tecnocable-logo.png`}
              alt="Tecnocable"
            />{" "}
            <span>
              TECNOCABLE <b>GO</b>
              <small>ADMIN</small>
            </span>
          </div>
          <Nav role={session.role} page={page} onPage={next=>{setJump(null);setPage(next)}} />
          <button className="logout" onClick={logout}>
            Cerrar sesión
          </button>
        </aside>
        <main id="main-content" className={page === "ads" ? "ads-active" : undefined}>
          <header>
            <div>
              <p className="eyebrow">{page === "customers" ? "GESTIÓN DE CLIENTES" : page === "administrators" ? "ADMINISTRACIÓN" : "OPERACIONES DE CONTENIDO"}</p>
              <h1>{title(page)}</h1>
            </div>
            <div className="identity">
              {session.username}
              <span>{session.role}</span>
            </div>
          </header>
          {session.role!=="SUPPORT"&&page!=="ads"&&page!=="customers"&&page!=="administrators"&&<div className="global-content-search"><ContentPicker session={session} kind="content" label="Contenido en el catálogo" value="" onChange={(id,item)=>{if(item?.kind){setJump({kind:item.kind,id,nonce:Date.now()});setPage(item.kind)}}}/></div>}
          {page === "dashboard" ? (
            <Dashboard
              session={session}
              onNewMovie={() => setPage("movies-new")}
              onMovies={() => setPage("movies")}
              onAudience={() => setPage("audience")}
            />
          ) : page === "audience" ? (
            <AudiencePage session={session} />
          ) : page === "movies-new" ? (
            <MovieForm session={session} onDone={() => setPage("movies")} />
          ) : page === "movies" ? (
            <Movies key={jump?.nonce??"movies"} openId={jump?.kind==="movies"?jump.id:undefined}
              session={session}
              onNewMovie={() => setPage("movies-new")}
            />
          ) : page === "series" ? (
            <SeriesAdmin key={jump?.nonce??"series"} openId={jump?.kind==="series"?jump.id:undefined} session={session} />
          ) : page === "channels" ? (
            <Channels key={jump?.nonce??"channels"} openId={jump?.kind==="channels"?jump.id:undefined} session={session} />
          ) : page === "ads" ? (
            <AdvertisingWorkspace session={session} onAudience={()=>setPage("audience")}>{(_openPolicy,createSale,openRequest,openOrders,onMaterialSaved,onMaterialBack,onMaterialDeleted,adCapabilities) => <Advertising session={session} onCreateSale={createSale} openRequest={openRequest} onOrdersClick={openOrders} onMaterialSaved={onMaterialSaved} onMaterialBack={onMaterialBack} onMaterialDeleted={onMaterialDeleted} capabilities={adCapabilities} />}</AdvertisingWorkspace>
          ) : page === "categories" ? (
            <Categories session={session} />
          ) : page === "featured" ? (
            <Featured session={session} />
          ) : page === "profile-templates" && session.role === "SUPER_ADMIN" ? (
            <ProfileTemplates session={session} />
          ) : page === "customers" && (session.role === "SUPER_ADMIN" || session.role === "SUPPORT") ? (
            <Customers session={session} />
          ) : page === "administrators" ? (
            <Administrators session={session} />
          ) : (
            <Placeholder page={page} onNewMovie={() => setPage("movies-new")} />
          )}
        </main>
      </div>
    </>
  );
}

function Login({ onSession, reason }: { onSession: (session: Session) => void; reason: "expired" | null }) {
  const [username, setUsername] = useState("admin"),
    [password, setPassword] = useState(""),
    [error, setError] = useState(""),
    [loading, setLoading] = useState(false);
  const submit = async (event: FormEvent) => {
    event.preventDefault();
    setLoading(true);
    setError("");
    try {
      const result = await request<{
        access_token: string;
        admin: { username: string; role: string };
      }>("/admin/auth/login", undefined, {
        method: "POST",
        body: JSON.stringify({ username, password }),
      });
      onSession({
        token: result.access_token,
        username: result.admin.username,
        role: result.admin.role,
      });
    } catch (cause) {
      setError(
        cause instanceof Error ? cause.message : "No se pudo iniciar sesión",
      );
    } finally {
      setLoading(false);
    }
  };
  return (
    <div className="login">
      <form onSubmit={submit}>
        <div className="brand">
          <img
            src={`${import.meta.env.BASE_URL}tecnocable-logo.png`}
            alt="Tecnocable"
          />{" "}
          <span>
            TECNOCABLE <b>GO</b>
            <small>ADMIN</small>
          </span>
        </div>
        <h1>Administración de contenido</h1>
        <p>Gestiona catálogo, señales y metadata desde un solo lugar.</p>
        {reason === "expired" && (
          <p className="error" role="alert">
            La sesión expiró. Vuelve a identificarte. Las ventas ya guardadas o programadas continúan disponibles.
          </p>
        )}
        <label>
          Usuario
          <input
            value={username}
            onChange={(e) => setUsername(e.target.value)}
            autoComplete="username"
          />
        </label>
        <label>
          Contraseña
          <input
            type="password"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            autoComplete="current-password"
          />
        </label>
        {error && <div className="error">{error}</div>}
        <button disabled={loading}>
          {loading ? "Ingresando…" : "Ingresar"}
        </button>
      </form>
    </div>
  );
}

function DeviceActivation() {
  const initialCode = new URLSearchParams(window.location.search)
    .get("code")
    ?.toUpperCase() ?? "";
  const [code, setCode] = useState(initialCode);
  const [dni, setDni] = useState("");
  const [password, setPassword] = useState("");
  const [status, setStatus] = useState<"idle" | "loading" | "approved">("idle");
  const [error, setError] = useState("");

  const submit = async (event: FormEvent) => {
    event.preventDefault();
    setError("");
    setStatus("loading");
    try {
      await request<void>(
        `/auth/device/authorizations/${encodeURIComponent(code.trim().toUpperCase())}/approve`,
        undefined,
        { method: "POST", body: JSON.stringify({ dni, password }) },
      );
      setStatus("approved");
    } catch (cause) {
      setStatus("idle");
      setError(cause instanceof Error ? cause.message : "No se pudo vincular el televisor");
    }
  };

  return (
    <main className="activation-page">
      <section className="activation-card" aria-labelledby="activation-title">
        <div className="activation-brand">
          <img src={`${import.meta.env.BASE_URL}tecnocable-logo.png`} alt="Tecnocable GO" />
        </div>
        {status === "approved" ? (
          <div className="activation-success" role="status">
            <span aria-hidden="true">✓</span>
            <h1 id="activation-title">Televisor vinculado</h1>
            <p>Regresa a tu TV. Tecnocable GO iniciará automáticamente.</p>
          </div>
        ) : (
          <>
            <p className="eyebrow">ACTIVAR TELEVISOR</p>
            <h1 id="activation-title">Inicia sesión desde tu celular</h1>
            <p className="activation-help">Confirma el código de vinculación que aparece en tu TV e ingresa los datos de tu cuenta.</p>
            <form onSubmit={submit}>
              <label>
                Código de vinculación del televisor
                <input
                  value={code}
                  onChange={(event) => setCode(event.target.value.toUpperCase())}
                  placeholder="ABCD-EFGH"
                  autoComplete="one-time-code"
                  maxLength={9}
                  required
                />
              </label>
              <label>
                DNI
                <input
                  value={dni}
                  onChange={(event) => setDni(event.target.value.replace(/\D/g, ""))}
                  inputMode="numeric"
                  autoComplete="username"
                  minLength={8}
                  maxLength={12}
                  required
                />
              </label>
              <label>
                Contraseña
                <input
                  type="password"
                  value={password}
                  onChange={(event) => setPassword(event.target.value)}
                  autoComplete="current-password"
                  required
                />
              </label>
              {error && <div className="activation-error" role="alert">{error}</div>}
              <button disabled={status === "loading"}>
                {status === "loading" ? "Vinculando…" : "Vincular televisor"}
              </button>
            </form>
            <small>El código vence y se usa una sola vez; no es tu PIN parental.</small>
          </>
        )}
      </section>
    </main>
  );
}

function Nav({
  role,
  page,
  onPage,
}: {
  role: string;
  page: string;
  onPage: (page: string) => void;
}) {
  const catalog = [
    ["Películas", "movies"],
    ["Series", "series"],
    ["Canales", "channels"],
    ["Categorías", "categories"],
    ["Destacados", "featured"],
    ["Anuncios", "ads"],
  ];
  const items = [
    ["Dashboard", "dashboard"],
    ["Audiencia y consumo", "audience"],
    ...(role === "SUPPORT" ? [] : catalog),
    ...(role === "SUPER_ADMIN" ? [["Perfiles predefinidos", "profile-templates"]] : []),
    ...(role === "SUPER_ADMIN" || role === "SUPPORT"
      ? [["Clientes", "customers"]]
      : []),
    ...(role === "SUPER_ADMIN" ? [["Administración", "administrators"]] : []),
  ];
  return (
    <nav aria-label="Secciones">
      {items.map(([label, key]) => (
        <button
          key={key}
          aria-current={page === key ? "page" : undefined}
          className={page === key ? "active" : ""}
          onClick={() => onPage(key)}
        >
          {label}
        </button>
      ))}
    </nav>
  );
}
function Dashboard({
  session,
  onNewMovie,
  onMovies,
  onAudience,
}: {
  session: Session;
  onNewMovie: () => void;
  onMovies: () => void;
  onAudience: () => void;
}) {
  const [metrics, setMetrics] = useState<{
    movies: number;
    channels: number;
    categories: number;
  } | null>(null);
  const [error, setError] = useState("");
  useEffect(() => {
    request<{movies:number;channels:number;categories:number}>("/admin/catalog-summary",session)
      .then(setMetrics)
      .catch((cause) =>
        setError(
          cause instanceof Error
            ? cause.message
            : "No se pudieron cargar las métricas",
        ),
      );
  }, [session]);
  return (
    <section className="dashboard">
      <AudienceSummary session={session} onOpen={onAudience} />
      <Metric
        label="Películas publicadas"
        value={metrics ? String(metrics.movies) : "…"}
      />
      <Metric
        label="Canales activos"
        value={metrics ? String(metrics.channels) : "…"}
      />
      <Metric
        label="Categorías visibles"
        value={metrics ? String(metrics.categories) : "…"}
      />
      <article className="notice">
        <h2>Gestiona contenido desde aquí</h2>
        <p>
          Películas, canales y categorías se guardan en PostgreSQL y alimentan
          la misma API de las TVs.
        </p>
        {error && <p className="error">{error}</p>}
        <div className="actions">
          <button className="secondary" onClick={onMovies}>
            Ver películas
          </button>
          <button onClick={onNewMovie}>+ Nueva película</button>
        </div>
      </article>
    </section>
  );
}
function Metric({ label, value }: { label: string; value: string }) {
  return (
    <article className="metric">
      <span>{label}</span>
      <strong>{value}</strong>
    </article>
  );
}
function Status({ active, label }: { active: boolean; label: string }) {
  return <span className={`status ${active ? "active" : ""}`}>{label}</span>;
}
function sourceStatusLabel(status: string) {
  if (status === "VALID") return "Fuente vigente lista";
  if (status === "INVALID") return "Fuente inválida";
  if (status === "UNSUPPORTED") return "Formato no compatible";
  if (status === "MISSING") return "Sin enlace";
  return "Fuente por validar";
}
function EmptyState({
  title,
  copy,
  action,
  onAction,
}: {
  title: string;
  copy: string;
  action?: string;
  onAction?: () => void;
}) {
  return (
    <div className="empty-state">
      <h3>{title}</h3>
      <p>{copy}</p>
      {action && onAction && (
        <button className="button primary" onClick={onAction}>
          {action}
        </button>
      )}
    </div>
  );
}
function Field({
  label,
  hint,
  wide,
  children,
}: {
  label: string;
  hint?: string;
  wide?: boolean;
  children: ReactNode;
}) {
  return (
    <label className={wide ? "field wide" : "field"}>
      <span>{label}</span>
      {children}
      {hint && <small>{hint}</small>}
    </label>
  );
}
const ageRatingChoices = ["UNRATED", "ATP", "7+", "13+", "16+", "18+"] as const;
function AgeRatingSelect({ value, onChange }: { value: string; onChange: (value: string) => void }) {
  return <select value={value} onChange={event => onChange(event.target.value)}>
    {!ageRatingChoices.some(choice => choice === value) && <option value={value}>Clasificación actual: {value}</option>}
    <option value="UNRATED">Sin clasificar</option>
    <option value="ATP">Todo público (ATP)</option>
    <option value="7+">7+</option>
    <option value="13+">13+</option>
    <option value="16+">16+</option>
    <option value="18+">18+</option>
  </select>;
}
function AdultContentField({
  role,
  adult,
  onChange,
  inherited = false,
}: {
  role: string;
  adult: boolean;
  onChange: (value: boolean) => void;
  inherited?: boolean;
}) {
  const hintId = useId();
  return (
    <div className="field wide">
      <label className="check-field">
        <input
          type="checkbox"
          checked={adult || inherited}
          disabled={role !== "SUPER_ADMIN" || inherited}
          onChange={(event) => onChange(event.target.checked)}
          aria-describedby={hintId}
        />
        <span>Contenido para adultos</span>
      </label>
      <small id={hintId}>
        Solo perfiles adultos con PIN podrán verlo.
        {inherited && " Heredado de la categoría seleccionada."}
        {role !== "SUPER_ADMIN" && " Solo Super Admin puede clasificar contenido adulto"}
      </small>
    </div>
  );
}
type AdminMovie = {
  rating_conflict?: {reason:string;detected_at:string};
  id: string;
	metadata_provider_id?: string;
	age_rating_country?: string;
	rating_review?: {country?:string;raw_rating?:string;system?:string;reference?:string;reviewed_by?:string;verified_at?:string};
  title: string;
  description?: string;
  year: number;
  runtime_minutes?: number;
  age_rating?: string;
  age_rating_source: string;
  genres?: string[];
  poster_url?: string;
  backdrop_url?: string;
  trailer_url?: string;
  trailer_preview_url?: string;
  published: boolean;
  featured: boolean;
  priority: number;
  artwork_url?: string;
  provider_rating?: number;
  imdb_rating?: number;
  source_status: string;
  adult: boolean;
};
type ProcessingJob = {
  id: string;
  job_type: "ARTWORK_CAPTURE" | "SCRUB_PREVIEW" | "VOD_PREPARE";
  source_revision?: string;
  input_format?: string;
  playback_format?: string;
  preparation_status?: string;
  status: "PENDING" | "RUNNING" | "COMPLETED" | "FAILED";
  progress_percent: number;
  stage: string;
  error?: string;
  updated_at?: string;
  units_completed?: number;
  units_total?: number;
  processed_seconds?: number;
  total_seconds?: number;
};
type IntroDetectionProgress = {
  status: "IDLE" | "PENDING" | "RUNNING" | "COMPLETED" | "FAILED";
  stage: string;
  progress_percent: number;
  episodes_total: number;
  episodes_completed: number;
  eligible_episode_count: number;
	  run_id?: string;
	  current_episode_id?: string;
	  windows_total?: number;
	  windows_completed?: number;
	  updated_at?: string;
  result_code?: string;
  result_message?: string;
};
type MarkerAnalysisProgress = {
  id?: string;
  status: "IDLE" | "PENDING" | "RUNNING" | "COMPLETED" | "FAILED";
  stage: string;
  progress_percent: number;
  run_id?: string;
  message?: string;
  safe_error?: string;
  updated_at?: string;
};
type MarkerCertificationAudit = {
  kind: "INTRO" | "CREDITS" | "POST_CREDITS";
  status: "AUTO_CERTIFIED" | "AUTO_REVIEW" | "HUMAN_CERTIFIED" | "MANUAL" | "REJECTED" | "FAILED";
  locked: boolean;
  predicted_start_millis: number;
  predicted_end_millis: number;
  published_start_millis: number;
  published_end_millis: number;
  existence_confidence: number;
  boundary_confidence: number;
  reason: string;
};
type PreparationResult = {
  queued_job_types: ProcessingJob["job_type"][];
  artwork_preserved: boolean;
};
type SourceValidationResult = {
  status: string;
  preparation_status?: string;
  source_revision?: number;
  http_status?: number;
  latency_ms?: number;
  code?: string;
  preparation?: PreparationResult;
};

function hasQueuedPreparation(result: SourceValidationResult | PreparationResult | undefined) {
  if (!result) return false;
  if ("status" in result && isPreparationPending(result)) return true;
  return ("queued_job_types" in result
    ? result.queued_job_types
    : result.preparation?.queued_job_types ?? []).length > 0;
}

function sourcePreparationMessage(
  result: SourceValidationResult,
  validPrefix: string,
  invalidPrefix: string,
) {
  const vodMessage = preparationMessage(result);
  if (vodMessage) return vodMessage;
  if (result.status !== "VALID") {
    if (result.code === "RANGE_UNSUPPORTED") return "La fuente no permite adelantar por bytes. Usa el servidor de medios con Range antes de preparar para TV.";
    return invalidPrefix;
  }
  if (!hasQueuedPreparation(result)) return `${validPrefix}. No hay procesamiento pendiente.`;
  return result.preparation?.artwork_preserved
    ? `${validPrefix}. Portada existente conservada; se generan fotogramas.`
    : `${validPrefix}. Se generan portada y fotogramas.`;
}

function sourceValidationFailureMessage(result: SourceValidationResult) {
  const vodMessage = preparationMessage(result);
  if (vodMessage) return vodMessage;
  const http = result.http_status ? ` (HTTP ${result.http_status})` : "";
  if (result.code === "SOURCE_HTTP_ERROR") {
    if (result.http_status && result.http_status >= 300 && result.http_status < 400) {
      return `La señal redirige${http}. El destino debe seguir en HTTPS y en el mismo dominio para que la API lo valide de forma segura. Para Google DAI, reconstruye y reinicia la API y vuelve a validar.`;
    }
    return `El servidor respondió${http}. No entregó un manifiesto HLS utilizable.`;
  }
  if (result.code === "SOURCE_UNREACHABLE") {
    return "El backend no pudo conectarse a la señal. Comprueba que la URL sea pública y accesible desde el contenedor API.";
  }
  if (result.code === "INVALID_HLS_MANIFEST") {
    return `La respuesta${http} no contiene un manifiesto HLS válido (#EXTM3U).`;
  }
  if (result.code === "UNSUPPORTED_SOURCE_TYPE") {
    return "La fuente no está marcada como HLS.";
  }
  return http
    ? `La señal no pudo validarse${http}. Revisa la URL y prueba de nuevo.`
    : "La señal no pudo validarse. Revisa que el backend pueda acceder a la URL.";
}

async function streamIntroDetectionProgress(
  seasonId: string,
  session: Session,
  signal: AbortSignal,
  onProgress: (progress: IntroDetectionProgress) => void,
) {
  const response = await adminFetch(`/admin/seasons/${seasonId}/intro-detection/events`, session, {
    headers: {
      Accept: "text/event-stream",
    },
    signal,
  });
  if (!response.ok || !response.body) {
    throw new Error("No se pudo abrir la actualización en tiempo real");
  }
  const reader = response.body.getReader();
  const decoder = new TextDecoder();
  let buffer = "";
  while (!signal.aborted) {
    const next = await reader.read();
    if (next.done) return;
    buffer += decoder.decode(next.value, { stream: true }).replaceAll("\r\n", "\n");
    let boundary = buffer.indexOf("\n\n");
    while (boundary >= 0) {
      const block = buffer.slice(0, boundary);
      buffer = buffer.slice(boundary + 2);
      const event = block.match(/^event:\s*(.+)$/m)?.[1];
      const payload = block
        .split("\n")
        .filter((line) => line.startsWith("data:"))
        .map((line) => line.slice(5).trimStart())
        .join("\n");
      if (event === "intro-detection-progress" && payload) {
        onProgress(JSON.parse(payload) as IntroDetectionProgress);
      }
      boundary = buffer.indexOf("\n\n");
    }
  }
}

async function streamMarkerAnalysisProgress(
  entityType: "movies" | "episodes",
  entityId: string,
  session: Session,
  signal: AbortSignal,
  onProgress: (progress: MarkerAnalysisProgress) => void,
) {
  const response = await adminFetch(`/admin/${entityType}/${entityId}/marker-analysis/events`, session, {
    headers: { Accept: "text/event-stream" },
    signal,
  });
  if (!response.ok || !response.body) throw new Error("No se pudo abrir la actualización V5 en tiempo real");
  const reader = response.body.getReader();
  const decoder = new TextDecoder();
  let buffer = "";
  while (!signal.aborted) {
    const next = await reader.read();
    if (next.done) return;
    buffer += decoder.decode(next.value, { stream: true }).replaceAll("\r\n", "\n");
    let boundary = buffer.indexOf("\n\n");
    while (boundary >= 0) {
      const block = buffer.slice(0, boundary);
      buffer = buffer.slice(boundary + 2);
      const event = block.match(/^event:\s*(.+)$/m)?.[1];
      const payload = block.split("\n").filter((line) => line.startsWith("data:")).map((line) => line.slice(5).trimStart()).join("\n");
      if (event === "marker-analysis-progress" && payload) onProgress(JSON.parse(payload) as MarkerAnalysisProgress);
      boundary = buffer.indexOf("\n\n");
    }
  }
}

function VodSourceType({ value, onChange }: { value: string; onChange: (value: string) => void }) {
  return <label>Formato para enlaces sin extensión<select value={value} onChange={event => onChange(event.target.value)}>{vodSourceTypes.map(type => <option key={type}>{type}</option>)}</select><small>La extensión se detecta automáticamente; el servidor comprueba el contenido.</small></label>;
}

function ProcessingStatus({
  sourceStatus,
  onReady,
  session,
  entityType,
  entityId,
  onMessage,
  kick = 0,
  readOnly = false,
}: {
  session: Session;
  entityType: "movies" | "episodes";
  entityId: string;
  onMessage: (message: string) => void;
  kick?: number;
  readOnly?: boolean;
  sourceStatus?: string;
  onReady?: () => void;
}) {
  const progressLabelPrefix = useId();
  const readyRevision = useRef<string | undefined>(undefined);
  const [jobs, setJobs] = useState<ProcessingJob[]>([]);
  const [watching, setWatching] = useState(false);
  const [loadError, setLoadError] = useState<string | null>(null);
  const [lastUpdated, setLastUpdated] = useState<Date | null>(null);
  const load = async () => {
    try {
      const result = await request<{ jobs: ProcessingJob[] }>(
        `/admin/${entityType}/${entityId}/processing`,
        session,
      );
      const nextJobs = result.jobs?.length ? result.jobs : [];
      setJobs(nextJobs);
      const ready = nextJobs.find(job => job.job_type === "VOD_PREPARE" && job.preparation_status === "READY");
      if (ready && readyRevision.current !== ready.source_revision) {
        readyRevision.current = ready.source_revision;
        onReady?.();
      }
      setWatching(nextJobs.some((job) => job.status === "PENDING" || job.status === "RUNNING"));
      setLoadError(null);
      setLastUpdated(new Date());
    } catch (cause) {
      setLoadError("No se pudo consultar la preparación. Reintenta actualizar el estado.");
    }
  };
  useEffect(() => {
    void load();
  }, [entityId, session.token]);
  useEffect(() => {
    if (!kick) return;
    void load();
  }, [kick]);
  useEffect(() => {
    if (!watching) return;
    const timer = window.setInterval(() => void load(), 2_000);
    return () => window.clearInterval(timer);
  }, [watching, jobs, entityId, session.token]);
  const stageText = (stage: string, jobType: string) => {
    const isArtwork = jobType === "ARTWORK_CAPTURE";
    if (stage === "DOWNLOADING") return "Descargando video…";
    if (stage === "PROBING") return "Comprobando formato y codecs…";
    if (stage === "CONVERTING") return "Convirtiendo para TV…";
    if (stage === "VERIFYING") return "Verificando reproducción…";
    if (stage === "READY") return "Fuente preparada";
    if (stage === "QUEUED") return "En cola...";
    if (stage === "PREPARING") return "Conectando con el video...";
    if (stage === "CAPTURING_FRAME") return isArtwork ? "Capturando portada (5s)..." : "Extrayendo fotogramas cada 10s...";
    if (stage === "UPLOADING_ARTWORK") return "Guardando portada en servidor...";
    if (stage === "GENERATING_PREVIEWS") return "Generando fotogramas (esto puede tomar 30-90 segundos)...";
    if (stage === "COMPOSING_SPRITES") return "Armando tira de imágenes (sprite)...";
    if (stage === "UPLOADING_SPRITES") return "Subiendo fotogramas al servidor...";
    if (stage === "UPLOADING_MANIFEST") return "Creando archivo VTT para la app...";
    if (stage === "SAVING") return "Guardando en base de datos...";
    if (stage === "ARTWORK_PRESERVED") return "Portada existente conservada.";
    if (stage === "COMPLETED") return "✅ Listo";
    if (stage === "FAILED") return "Preparación detenida";
    return stage;
  };
  const retry = async () => {
    try {
      const result = await request<PreparationResult>(`/admin/${entityType}/${entityId}/processing/retry`, session, { method: "POST" });
      onMessage(result.queued_job_types?.includes("VOD_PREPARE") ? "Preparación del video programada." : result.artwork_preserved
        ? "Portada existente conservada. Generando fotogramas para adelantar."
        : "Generando portada y fotogramas para adelantar.");
      await load();
    } catch (cause) {
      onMessage(cause instanceof Error ? cause.message : "No se pudo reintentar");
    }
  };
  if (jobs.length === 0 && !loadError) return null;
  const progressDetail = (job: ProcessingJob) => {
    if (job.total_seconds && job.processed_seconds != null) return `${Math.floor(job.processed_seconds / 60)}:${String(job.processed_seconds % 60).padStart(2, "0")} / ${Math.floor(job.total_seconds / 60)}:${String(job.total_seconds % 60).padStart(2, "0")}`;
    if (job.units_total && job.units_completed != null) return `${job.units_completed}/${job.units_total} fotogramas`;
    return job.progress_percent > 0 ? `${job.progress_percent}%` : "";
  };
  return (
    <div className="processing-status" aria-label="Preparación para TV en tiempo real">
      <div className="processing-heading"><strong>Reproducción en TV</strong><span>Android TV · LG · Samsung</span></div>
      <ul className="playback-readiness" aria-label="Estado del video y sus imágenes">
        {playbackReadiness(jobs, sourceStatus).map(item => <li key={item.key} data-state={loadError ? "unknown" : item.status}><span>{item.label}</span><strong>{loadError ? "Sin actualizar" : item.text}</strong></li>)}
      </ul>
      {jobs.some(job => job.job_type === "VOD_PREPARE" && job.preparation_status !== "READY") && sourceStatus === "VALID" && <p>La fuente vigente sigue disponible. El reemplazo se prepara por separado y se aplicará cuando esté listo.</p>}
      <div className={`processing-connection${loadError ? " processing-connection-error" : ""}`}>
        {loadError ? `No se pudo actualizar: ${loadError}` : watching ? "● Preparación activa · sincronizado" : lastUpdated ? `✓ Estado actualizado ${lastUpdated.toLocaleTimeString()}` : "Consultando preparación..."}
      </div>
      {loadError && <button type="button" onClick={() => void load()}>Actualizar estado de preparación</button>}
      {jobs.map((job) => (
        <div className="processing-job" key={job.id}>
          <div>
            <span id={`${progressLabelPrefix}-${job.id}`}>{job.job_type === "VOD_PREPARE" ? "Preparación de fuente candidata" : job.job_type === "ARTWORK_CAPTURE" ? "Portada automática" : "Fotogramas al adelantar"}</span>
            <strong aria-live="polite" aria-atomic="true">{stageText(job.stage || job.status, job.job_type)}</strong>
            <span>{progressDetail(job)}</span>
            {job.job_type === "VOD_PREPARE" && <span>Revisión {job.source_revision || "—"} · Entrada: {job.input_format || "por comprobar"} · Reproducción: {job.playback_format || "pendiente"} · {job.preparation_status || job.status}{jobs.some(other => other.job_type === "VOD_PREPARE" && Number(other.source_revision) > Number(job.source_revision)) ? " · Revisión anterior" : ""}</span>}
          </div>
          <progress aria-labelledby={`${progressLabelPrefix}-${job.id}`} max="100" value={job.progress_percent || 0} style={{width:"100%"}} />
          {job.status === "FAILED" && <p className="error">{safePreparationError(job.error)}{["MEDIA_PROBE_FAILED", "UNKNOWN_MEDIA_FORMAT"].includes(job.error || "") && " Usa un archivo o manifiesto de video. Los enlaces de páginas como YouTube van en Tráiler."}</p>}
        </div>
      ))}
      {jobs.some((job) => job.status === "FAILED") && (
        <>
          <button className="processing-retry" disabled={readOnly} onClick={() => void retry()}>Reintentar preparación</button>
        </>
      )}
    </div>
  );
}

function markerAnalysisStageText(progress: MarkerAnalysisProgress) {
  if (progress.message) return progress.message;
  switch (progress.stage) {
    case "QUEUED": return "En cola: esperando al analizador V5.";
    case "PROBING": return "Comprobando la fuente antes de analizarla.";
    case "EXTRACTING_FEATURES": return "Extrayendo señales de audio, imagen y texto.";
    case "DETECTING": return "Generando candidatos de intro y créditos.";
    case "VERIFYING": return "Verificando señales independientes.";
    case "REFINING": return "Ajustando el segundo exacto.";
    case "POST_CREDITS_SCAN": return "Buscando escenas post-créditos.";
    case "CERTIFYING": return "Aplicando el gate de seguridad para TV.";
    case "COMPLETED": return "Análisis V5 terminado.";
    case "FAILED": return "El análisis V5 no pudo completarse.";
    default: return "Consultando el análisis V5.";
  }
}

function MarkerAnalysisStatus({
  session,
  entityType,
  entityId,
  kick = 0,
  readOnly = false,
}: {
  session: Session;
  entityType: "movies" | "episodes";
  entityId: string;
  kick?: number;
  readOnly?: boolean;
}) {
  const [progress, setProgress] = useState<MarkerAnalysisProgress | null>(null);
  const [certifications, setCertifications] = useState<MarkerCertificationAudit[]>([]);
  const [loadError, setLoadError] = useState<string | null>(null);
  const [auditError, setAuditError] = useState<string | null>(null);
  const [reviewing, setReviewing] = useState<string | null>(null);
  const [editing, setEditing] = useState<{ item: MarkerCertificationAudit; source: PreviewSource } | null>(null);
  const [openingEditor, setOpeningEditor] = useState<string | null>(null);
  const [streamState, setStreamState] = useState<"idle" | "connecting" | "live" | "reconnecting">("idle");
  const load = async () => {
    try {
      const next = await request<MarkerAnalysisProgress>(`/admin/${entityType}/${entityId}/marker-analysis`, session);
      setProgress(next);
      setLoadError(null);
    } catch (cause) {
      setLoadError(cause instanceof Error ? cause.message : "No se pudo consultar el análisis V5");
    }
  };
  useEffect(() => { setProgress(null); void load(); }, [entityType, entityId, session.token]);
  useEffect(() => { if (kick) void load(); }, [kick]);
  const active = progress?.status === "PENDING" || progress?.status === "RUNNING";
  const loadCertifications = async () => {
    try {
      const response = await request<{ items: MarkerCertificationAudit[] }>(`/admin/${entityType}/${entityId}/marker-certifications`, session);
      setCertifications(response.items ?? []);
      setAuditError(null);
    } catch (cause) {
      setAuditError(cause instanceof Error ? cause.message : "No se pudo cargar la auditoría V5");
    }
  };
  useEffect(() => {
    if (!progress || progress.status === "IDLE" || active) return;
    void loadCertifications();
  }, [progress?.run_id, progress?.status, active, entityType, entityId, session.token]);
  useEffect(() => {
    if (!active) return;
    const timer = window.setInterval(() => void load(), 2_000);
    return () => window.clearInterval(timer);
  }, [active, entityType, entityId, session.token]);
  useEffect(() => {
    if (!active) { setStreamState("idle"); return; }
    const controller = new AbortController();
    let retryTimer: number | undefined;
    const connect = async () => {
      while (!controller.signal.aborted) {
        try {
          setStreamState((state) => state === "live" ? "reconnecting" : "connecting");
          await streamMarkerAnalysisProgress(entityType, entityId, session, controller.signal, (next) => {
            setProgress(next);
            setLoadError(null);
            setStreamState("live");
          });
        } catch {
          if (controller.signal.aborted) return;
        }
        if (controller.signal.aborted) return;
        setStreamState("reconnecting");
        await new Promise<void>((resolve) => { retryTimer = window.setTimeout(resolve, 1_000); });
      }
    };
    void connect();
    return () => { controller.abort(); if (retryTimer) window.clearTimeout(retryTimer); };
  }, [active, entityType, entityId, session.token]);
  if (!progress || progress.status === "IDLE") return null;
  const connection = loadError
    ? `No se pudo actualizar: ${loadError}`
    : active
      ? streamState === "live" ? "● Análisis V5 activo · sincronizado" : "◌ Conectando al análisis V5…"
      : "✓ Análisis V5 actualizado";

  const openTimelineEditor = async (item: MarkerCertificationAudit) => {
    setOpeningEditor(item.kind);
    try {
      const source = await request<PreviewSource>(`/admin/${entityType}/${entityId}/preview`, session, { method: "POST" });
      setEditing({ item, source });
      setAuditError(null);
    } catch (cause) {
      setAuditError(cause instanceof Error ? cause.message : "No se pudo abrir la fuente para revisar el marcador");
    } finally {
      setOpeningEditor(null);
    }
  };

  const saveTimelineDraft = async (item: MarkerCertificationAudit, draft: { startMillis: number; endMillis: number }) => {
    setReviewing(item.kind);
    try {
      await request(`/admin/${entityType}/${entityId}/marker-certifications/review`, session, {
        method: "POST",
        body: JSON.stringify({
          kind: item.kind,
          action: "CORRECT",
          start_millis: draft.startMillis,
          end_millis: draft.endMillis,
        }),
      });
      await loadCertifications();
      setAuditError(null);
    } catch (cause) {
      const message = cause instanceof Error ? cause.message : "No se pudo guardar la corrección";
      setAuditError(message);
      throw new Error(message);
    } finally {
      setReviewing(null);
    }
  };

  return (
    <div className={`processing-status marker-analysis-status${progress.status === "FAILED" ? " processing-failed" : ""}`} aria-live="polite">
      <div className={`processing-connection${loadError ? " processing-connection-error" : ""}`}>{connection}</div>
      <div className="processing-job">
        <div>
          <span>Detección inteligente V5</span>
          <strong>{markerAnalysisStageText(progress)}</strong>
          <span>{progress.progress_percent || 0}%{progress.run_id ? ` · ejecución ${progress.run_id.slice(0, 8)}` : ""}</span>
        </div>
        <progress max="100" value={Math.max(0, Math.min(progress.progress_percent || 0, 100))} style={{width:"100%"}} />
      </div>
      {certifications.length > 0 && (
        <div className="marker-audit" aria-label="Auditoría de marcadores V5">
          {certifications.map((item) => (
            <div className="marker-audit-row" key={item.kind}>
              <div>
                <strong>{markerKindLabel(item.kind)} · {markerStatusLabel(item.status)}</strong>
                <span>{formatMarkerClock(item.predicted_start_millis)}{item.predicted_end_millis > 0 ? ` a ${formatMarkerClock(item.predicted_end_millis)}` : ""} · evidencia {Math.round(item.existence_confidence * 10_000) / 100}% · límite {Math.round(item.boundary_confidence * 10_000) / 100}%</span>
                <small>{item.locked ? "Bloqueado por auditoría humana." : markerReasonLabel(item.reason)}</small>
              </div>
              <div className="marker-audit-actions">
                <button
                  disabled={readOnly || openingEditor === item.kind || reviewing === item.kind}
                  onClick={() => void openTimelineEditor(item)}
                >
                  {openingEditor === item.kind ? "Abriendo..." : "Ver y ajustar"}
                </button>
                {!item.locked && item.status !== "REJECTED" && (
                  <>
                    <button disabled={readOnly || reviewing === item.kind} onClick={() => void reviewMarkerCertification(session, entityType, entityId, item, "CONFIRM", loadCertifications, setReviewing, setAuditError)}>Confirmar y bloquear</button>
                    <button className="danger-action" disabled={readOnly || reviewing === item.kind} onClick={() => void reviewMarkerCertification(session, entityType, entityId, item, "REJECT", loadCertifications, setReviewing, setAuditError)}>Rechazar</button>
                  </>
                )}
              </div>
            </div>
          ))}
          {auditError && <div className="error">{auditError}</div>}
        </div>
      )}
      {progress.status === "FAILED" && <div className="error" style={{marginTop:8,fontSize:13}}>El análisis se detuvo. Revalida la fuente y vuelve a preparar para TV.</div>}
      {editing && (
        <MarkerTimelineEditorDialog
          title={`${markerKindLabel(editing.item.kind)}: revisar punto`}
          source={editing.source}
          marker={{
            kind: editing.item.kind,
            predictedStartMillis: editing.item.predicted_start_millis,
            predictedEndMillis: editing.item.predicted_end_millis,
            locked: editing.item.locked,
          }}
          onClose={() => setEditing(null)}
          onSave={async (draft) => {
            await saveTimelineDraft(editing.item, draft);
            setEditing(null);
          }}
        />
      )}
    </div>
  );
}
function markerKindLabel(kind: MarkerCertificationAudit["kind"]) {
  return kind === "INTRO" ? "Intro" : kind === "CREDITS" ? "Créditos" : "Post-créditos";
}
function markerStatusLabel(status: MarkerCertificationAudit["status"]) {
  if (status === "AUTO_CERTIFIED") return "certificado automáticamente";
  if (status === "AUTO_REVIEW") return "requiere auditoría";
  if (status === "HUMAN_CERTIFIED") return "certificado por persona";
  if (status === "MANUAL") return "manual";
  if (status === "REJECTED") return "rechazado";
  return "fallido";
}
function markerReasonLabel(reason: string) {
  const labels: Record<string, string> = {
    BOUNDARY_CONFIDENCE: "El punto exacto no alcanzó el umbral de seguridad.",
    EXISTENCE_CONFIDENCE: "No hay suficiente evidencia de que el segmento exista.",
    INSUFFICIENT_SIGNALS: "Faltan señales independientes.",
    INDEPENDENT_VERIFICATION: "La verificación independiente no confirmó el resultado.",
    CROSS_EPISODE: "No hay consenso suficiente entre episodios.",
    CONTRADICTION: "Las señales detectaron una contradicción.",
  };
  return labels[reason] ?? "Resultado disponible para auditoría.";
}
async function reviewMarkerCertification(
  session: Session,
  entityType: "movies" | "episodes",
  entityId: string,
  item: MarkerCertificationAudit,
  action: "CONFIRM" | "CORRECT" | "REJECT",
  reload: () => Promise<void>,
  setReviewing: (kind: string | null) => void,
  setError: (value: string | null) => void,
  startMillis?: number,
  endMillis?: number,
) {
  setReviewing(item.kind);
  try {
    await request(`/admin/${entityType}/${entityId}/marker-certifications/review`, session, {
      method: "POST",
      body: JSON.stringify({ kind: item.kind, action, start_millis: startMillis, end_millis: endMillis }),
    });
    await reload();
    setError(null);
  } catch (cause) {
    setError(cause instanceof Error ? cause.message : "No se pudo guardar la decisión de auditoría");
  } finally {
    setReviewing(null);
  }
}

function introDetectionStageText(progress: IntroDetectionProgress) {
	if (progress.status === "RUNNING" && progress.result_message) return progress.result_message;
	switch (progress.stage) {
    case "QUEUED":
      return "En cola: esperando al analizador.";
    case "PROBING_SOURCES":
      return "Comprobando episodios con fuente válida.";
    case "ANALYZING_AUDIO":
      return progress.episodes_total
        ? `Comparando audio: episodio ${progress.episodes_completed} de ${progress.episodes_total}.`
        : "Preparando el análisis de audio.";
    case "MAPPING_AUDIO":
      return progress.episodes_total
        ? `Creando mapa de audio: episodio ${progress.episodes_completed} de ${progress.episodes_total}.`
        : "Creando mapas temporales de audio.";
    case "INDEXING":
      return "Buscando patrones repetidos en toda la temporada.";
	case "INDIVIDUAL_DECISION":
	  return "Guardando los candidatos individuales de cada episodio.";
	case "GROUP_CONSENSUS":
	  return "Comparando coincidencias de audio e imagen entre episodios.";
    case "VERIFYING_IMAGES":
      return "Verificando con imágenes los patrones encontrados.";
    case "COMPLETED":
      return progress.result_message || "Análisis terminado.";
    case "FAILED":
      return progress.result_message || "El análisis no pudo completarse.";
    default:
      return "Consultando estado del análisis.";
  }
}

function IntroDetectionStatus({
  session,
  seasonId,
  kick = 0,
  onFinished,
  onActiveChange,
}: {
  session: Session;
  seasonId: string;
  kick?: number;
  onFinished: () => void;
  onActiveChange: (active: boolean) => void;
}) {
  const [progress, setProgress] = useState<IntroDetectionProgress | null>(null);
  const [loadError, setLoadError] = useState<string | null>(null);
	const [streamError, setStreamError] = useState<string | null>(null);
  const [lastUpdated, setLastUpdated] = useState<Date | null>(null);
	const [streamState, setStreamState] = useState<"idle" | "connecting" | "live" | "reconnecting">("idle");
  const completedSeason = useRef("");
  const load = async () => {
    try {
      const next = await request<IntroDetectionProgress>(
        `/admin/seasons/${seasonId}/intro-detection`,
        session,
      );
          setProgress(next);
          setLoadError(null);
	        setStreamError(null);
          setLastUpdated(next.updated_at ? new Date(next.updated_at) : new Date());
    } catch (cause) {
      setLoadError(cause instanceof Error ? cause.message : "No se pudo consultar el análisis");
    }
  };
  useEffect(() => {
    completedSeason.current = "";
    setProgress(null);
    void load();
  }, [seasonId, session.token]);
  useEffect(() => {
    if (!kick) return;
    void load();
  }, [kick]);
  const active = progress?.status === "PENDING" || progress?.status === "RUNNING";
  useEffect(() => {
    onActiveChange(active);
  }, [active, onActiveChange]);
  useEffect(() => {
    if (!active) return;
    const timer = window.setInterval(() => void load(), 2_000);
    return () => window.clearInterval(timer);
  }, [active, seasonId, session.token]);
	useEffect(() => {
	  if (!active) {
	    setStreamState("idle");
	    return;
	  }
	  const controller = new AbortController();
	  let retryTimer: number | undefined;
	  const connect = async () => {
	    while (!controller.signal.aborted) {
	      try {
	        setStreamState((state) => state === "live" ? "reconnecting" : "connecting");
	        await streamIntroDetectionProgress(seasonId, session, controller.signal, (next) => {
	          setProgress(next);
	          setLoadError(null);
	          setLastUpdated(next.updated_at ? new Date(next.updated_at) : new Date());
	          setStreamState("live");
	        });
	      } catch (cause) {
	        if (controller.signal.aborted) return;
	        setStreamError(cause instanceof Error ? cause.message : "La conexión en tiempo real se interrumpió");
	      }
	      if (controller.signal.aborted) return;
	      setStreamState("reconnecting");
	      await new Promise<void>((resolve) => {
	        retryTimer = window.setTimeout(resolve, 1_000);
	      });
	    }
	  };
	  void connect();
	  return () => {
	    controller.abort();
	    if (retryTimer) window.clearTimeout(retryTimer);
	  };
	}, [active, seasonId, session.token]);
  useEffect(() => {
    if (!progress || (progress.status !== "COMPLETED" && progress.status !== "FAILED")) return;
	const key = `${seasonId}:${progress.run_id || ""}:${progress.status}:${progress.result_code || ""}`;
    if (completedSeason.current === key) return;
    completedSeason.current = key;
    onFinished();
  }, [progress, seasonId, onFinished]);
  if (!progress || progress.status === "IDLE") return null;
  const sourceSummary = progress.eligible_episode_count
    ? `${progress.eligible_episode_count} episodio${progress.eligible_episode_count === 1 ? "" : "s"} válido${progress.eligible_episode_count === 1 ? "" : "s"}`
    : progress.stage === "QUEUED"
      ? "Fuentes aún por comprobar"
      : "No hay episodios con fuente válida";
	const windowSummary = progress.windows_total
	  ? `Muestra ${progress.windows_completed || 0}/${progress.windows_total}`
	  : "Esperando muestras";
	const liveLabel = streamState === "live"
	  ? "● En tiempo real"
	  : streamState === "connecting" || streamState === "reconnecting"
	    ? "◌ Reconectando…"
	    : "✓ Estado final";
  return (
    <div className={`intro-detection-status${progress.status === "FAILED" ? " intro-detection-failed" : ""}`} aria-live="polite">
      <div className="intro-detection-heading">
        <strong>Análisis de intros y créditos</strong>
	      <span>{active ? liveLabel : "✓ Estado final"}</span>
      </div>
      <div className="intro-detection-copy">{loadError || introDetectionStageText(progress)}</div>
      <progress max="100" value={Math.max(0, Math.min(progress.progress_percent || 0, 100))} />
      <div className="intro-detection-detail">
        <span>{progress.episodes_total ? `${progress.episodes_completed}/${progress.episodes_total} analizados` : sourceSummary}</span>
	      <span>{progress.episodes_total ? windowSummary : `${progress.progress_percent || 0}%`}</span>
      </div>
      {loadError && <div className="intro-detection-error">Se volverá a intentar al actualizar la pantalla.</div>}
	  {!loadError && streamError && active && <div className="intro-detection-note">Actualización en directo reconectando; la barra sigue consultando el estado.</div>}
      {!loadError && !active && progress.result_code === "NO_PATTERN" && (
        <div className="intro-detection-note">No se modificó ningún episodio: los tiempos actuales se conservaron.</div>
      )}
      {lastUpdated && <div className="intro-detection-updated">Actualizado {lastUpdated.toLocaleTimeString()}</div>}
    </div>
  );
}

function Movies({
  session,
  openId,
  onNewMovie,
}: {
  session: Session;
  openId?: string;
  onNewMovie: () => void;
}) {
  const [filters,setFilters]=useSearchFilters(session,"movies");
  const search=useAdminSearch<AdminMovie>("movies",session,filters,"movies");
  const items=search.data.items;
  const
    [message, setMessage] = useActionMessage("movies"),
    [editing, setEditing] = useState<AdminMovie | null>(null),
    [preview, setPreview] = useState<{
      item: AdminMovie;
      source: PreviewSource;
    } | null>(null),
    [deleting, setDeleting] = useState<AdminMovie | null>(null),
    [hardDeleting, setHardDeleting] = useState<AdminMovie | null>(null),
    [prepKick, setPrepKick] = useState<Record<string, number>>({});
  useEffect(()=>{if(!openId)return;const controller=new AbortController();searchAdmin<AdminMovie>("movies",{id:openId,limit:1},session,controller.signal).then(p=>{if(controller.signal.aborted)return;const item=p.items[0];if(item){setEditing(item);}else setMessage("El contenido ya no está disponible")}).catch(e=>{if(!controller.signal.aborted)setMessage(e.message)});return()=>controller.abort()},[openId,session.token]);
  const load = async () => { search.reload(); };
  const update = async (item: AdminMovie, changes: Record<string, unknown>) => {
    try {
      await request(`/admin/movies/${item.id}`, session, {
        method: "PATCH",
        body: JSON.stringify(changes),
      });
      if (typeof changes.playback_url === "string" && changes.playback_url) {
        const validation = await request<SourceValidationResult>(`/admin/movies/${item.id}/validate-source`, session, { method: "POST" });
        if (hasQueuedPreparation(validation)) setPrepKick(current => ({...current, [item.id]: (current[item.id] || 0) + 1}));
        await load();
        setMessage(sourcePreparationMessage(validation, "Fuente validada", sourceValidationFailureMessage(validation)));
        return;
      }
      await load();
      setMessage("age_rating" in changes ? "Clasificación guardada. Ya puedes publicar." : "Cambios guardados.");
    } catch (cause) {
      setMessage(
        cause instanceof Error ? cause.message : "No se pudo actualizar",
      );
    }
  };
  const validate = async (item: AdminMovie) => {
    setMessage(
      `Validando la fuente de ${item.title}. Puede tardar unos segundos...`,
    );
    try {
      const result = await request<SourceValidationResult>(`/admin/movies/${item.id}/validate-source`, session, {
        method: "POST",
      });
      await load();
      if (hasQueuedPreparation(result)) {
        setPrepKick((current) => ({ ...current, [item.id]: (current[item.id] || 0) + 1 }));
      }
      setMessage(sourcePreparationMessage(result, "Fuente validada", sourceValidationFailureMessage(result)));
    } catch (cause) {
      setMessage(cause instanceof Error ? cause.message : "No se pudo validar");
    }
  };
  const capture = async (item: AdminMovie) => {
    setMessage("Preparando para TV… la barra aparece ahora.");
    try {
      const result = await request<PreparationResult>(`/admin/movies/${item.id}/processing/retry`, session, {
        method: "POST",
      });
      setPrepKick((current) => ({ ...current, [item.id]: (current[item.id] || 0) + 1 }));
      setMessage(result.queued_job_types?.includes("VOD_PREPARE") ? "Preparación del video programada. Sigue el avance abajo." : result.artwork_preserved
        ? "Portada existente conservada. Sigue la generación de fotogramas abajo."
        : "Generando portada y fotogramas. Sigue el avance abajo.");
    } catch (cause) {
      setMessage(
        cause instanceof Error
          ? cause.message
          : "No se pudo iniciar la preparación",
      );
    }
  };
  const openPreview = async (item: AdminMovie) => {
    try {
      const source = await request<PreviewSource>(
        `/admin/movies/${item.id}/preview`,
        session,
        { method: "POST" },
      );
      setPreview({ item, source });
    } catch (cause) {
      setMessage(
        cause instanceof Error
          ? cause.message
          : "Valida la fuente antes de verla",
      );
    }
  };
  const archive = async (item: AdminMovie) => {
    await request(`/admin/movies/${item.id}`, session, { method: "DELETE" });
    await load();
    setMessage("Película archivada.");
  };
  const remove = async (item: AdminMovie) => {
    await request(`/admin/movies/${item.id}/permanent`, session, {
      method: "DELETE",
    });
    await load();
    setMessage("Película eliminada definitivamente.");
  };
  return (
    <section className="content-page">
      <SearchToolbar search={search} label="Buscar película"><CatalogFilters kind="movies" value={filters} onChange={setFilters}/></SearchToolbar>
      {session.role === "SUPER_ADMIN" && <RatingPolicyEditor session={session} />}
      <RatingReviewBatch items={items} onReview={setEditing} canReviewAdult={session.role === "SUPER_ADMIN"} />
      <div className="page-intro">
        <div>
          <h2>Biblioteca de películas</h2>
          <p>
            Crea, revisa y publica películas para todas las aplicaciones de
            Tecnocable GO.
          </p>
        </div>
        <button className="button primary" onClick={onNewMovie}>
          Crear película
        </button>
      </div>
      <div className="list-summary">
        <strong>{search.data.total_matching}</strong> películas registradas
      </div>
      {items.length === 0 && !message && !search.loading && !search.error ? (
        <EmptyState
          title={search.q?"Sin películas para esta búsqueda":"Aún no hay películas"}
          copy="Crea la primera película y agrega su fuente de video."
          action="Crear película"
          onAction={onNewMovie}
        />
      ) : (
        <div className="content-list">
          {items.map((item) => {
            const readOnly = session.role !== "SUPER_ADMIN" && item.adult;
            return (
            <article className="content-row" key={item.id}>
              {item.artwork_url || item.poster_url ? (
                <img
                  className="thumb"
                  src={item.artwork_url || item.poster_url}
                  alt=""
                />
              ) : (
                <div className="thumb placeholder" aria-hidden="true">
                  TG
                </div>
              )}
              <div className="row-main">
                <strong>{item.title}</strong>
                <span>
                  {item.year || "Año pendiente"} · Rating{" "}
                  {item.provider_rating ?? item.imdb_rating ?? "pendiente"} ·
                  Orden {item.priority}
                </span>
                <div className="status-line">
                  <Status
                    active={item.published}
                    label={item.published ? "Publicada" : "Borrador"}
                  />
                  <Status
                    active={item.source_status === "VALID"}
                    label={sourceStatusLabel(item.source_status)}
                  />
                  {item.age_rating_source === "UNVERIFIED" && (
                    <Status active={false} label="Clasificación pendiente" />
                  )}
                  {item.featured && <Status active label="Destacada" />}
                  {item.adult && <Status active label="Contenido adulto" />}
                </div>
                {readOnly && <small>Solo Super Admin puede modificar contenido adulto.</small>}
                <ProcessingStatus readOnly={readOnly} session={session} entityType="movies" entityId={item.id} sourceStatus={item.source_status} onReady={() => void load()} onMessage={setMessage} kick={prepKick[item.id] || 0} />
				<MarkerAnalysisStatus readOnly={readOnly} session={session} entityType="movies" entityId={item.id} kick={prepKick[item.id] || 0} />
              </div>
              <div className="row-actions">
                <button disabled={readOnly} onClick={() => setEditing(item)}>Editar</button>
                <button
                  disabled={item.source_status !== "VALID"}
                  title={
                    item.source_status === "VALID"
                      ? "Abrir reproductor"
                      : "Primero valida la fuente"
                  }
                  onClick={() => void openPreview(item)}
                >
                  Vista previa
                </button>
                <button disabled={readOnly} onClick={() => void validate(item)}>
                  Validar fuente
                </button>
                <button
                  disabled={readOnly || item.source_status !== "VALID"}
                  title={
                    item.source_status === "VALID"
                      ? "Generar portada y fotogramas para adelantar"
                      : "Primero valida la fuente"
                  }
                  onClick={() => void capture(item)}
                >
                  Preparar para TV
                </button>
                <button
                  disabled={readOnly}
                  onClick={() =>
                    void update(item, { featured: !item.featured })
                  }
                >
                  {item.featured ? "Quitar destacado" : "Destacar"}
                </button>
                <button
                  className="primary-action"
                  disabled={readOnly || (!item.published && item.source_status !== "VALID")}
                  title={!item.published && item.source_status !== "VALID" ? "Espera a que la fuente esté lista antes de publicar" : undefined}
                  onClick={() => {
                    if (!item.published && (item.age_rating_source === "UNVERIFIED" || item.rating_conflict)) {
                      setMessage("Revisa y guarda la clasificación por edades antes de publicar.");
                      setEditing(item);
                      return;
                    }
                    void update(item, { published: !item.published });
                  }}
                >
                  {item.published
                    ? "Despublicar"
                    : item.age_rating_source === "UNVERIFIED"
                      ? "Revisar clasificación"
                      : "Publicar"}
                </button>
                <button
                  className="danger-action"
                  disabled={readOnly}
                  onClick={() => setDeleting(item)}
                >
                  Archivar
                </button>
                {session.role === "SUPER_ADMIN" && (
                  <button
                    className="danger-action"
                    onClick={() => setHardDeleting(item)}
                  >
                    Eliminar
                  </button>
                )}
              </div>
            </article>
            );
          })}
        </div>
      )}
      {editing && (
        <MovieEditDialog
          item={editing}
          session={session}
          role={session.role}
          onClose={() => setEditing(null)}
          onSave={async (changes) => {
            await update(editing, changes);
            setEditing(null);
          }}
        />
      )}
      {preview && (
        <PreviewDialog
          title={preview.item.title}
          source={preview.source}
          onClose={() => setPreview(null)}
        />
      )}{" "}
      {deleting && (
        <ConfirmDialog
          title={`Archivar ${deleting.title}`}
          message="La película dejará de aparecer en el Admin y en las aplicaciones TV. La operación conserva los datos en la base."
          onClose={() => setDeleting(null)}
          onConfirm={() => archive(deleting)}
        />
      )}
      {hardDeleting && (
        <ConfirmDialog
          title={`Eliminar ${hardDeleting.title}`}
          message="Esta acción es definitiva. Se eliminarán la película, su fuente de reproducción y el progreso o favoritos relacionados."
          confirmLabel="Eliminar definitivamente"
          onClose={() => setHardDeleting(null)}
          onConfirm={() => remove(hardDeleting)}
        />
      )}
    </section>
  );
}

function MovieEditDialog({
  item,
  session,
  role,
  onSave,
  onClose,
}: {
  item: AdminMovie;
  session: Session;
  role: string;
  onSave: (changes: Record<string, unknown>) => Promise<void>;
  onClose: () => void;
}) {
  const dialog = useRef<HTMLDialogElement>(null),
    [title, setTitle] = useState(item.title),
    [description, setDescription] = useState(item.description ?? ""),
    [year, setYear] = useState(item.year || 0),
    [runtime, setRuntime] = useState(item.runtime_minutes || 0),
    [age, setAge] = useState(item.age_rating || "ATP"),
	[ratingCandidates, setRatingCandidates] = useState<RatingCandidate[]>([]),
	[ratingCandidate, setRatingCandidate] = useState<RatingCandidate | null>(null),
	[ratingReason, setRatingReason] = useState(""),
	[ratingLoading, setRatingLoading] = useState(false),
	[ratingError, setRatingError] = useState(""),
    [adult, setAdult] = useState(item.adult),
    [genres, setGenres] = useState((item.genres ?? []).join(", ")),
    [poster, setPoster] = useState(item.poster_url ?? ""),
    [backdrop, setBackdrop] = useState(item.backdrop_url ?? ""),
    [trailer, setTrailer] = useState(item.trailer_url ?? ""),
    [trailerPreview, setTrailerPreview] = useState(item.trailer_preview_url ?? ""),
    [trailerCandidates, setTrailerCandidates] = useState<TrailerCandidate[]>([]),
    [source, setSource] = useState(""),
    [sourceHint, setSourceHint] = useState("MP4"),
    [busy, setBusy] = useState(false);
  const readOnly = role !== "SUPER_ADMIN" && item.adult;
  useEffect(() => {
    dialog.current?.showModal();
    return () => dialog.current?.close();
  }, []);
  const save = async () => {
    if (readOnly) return;
    if (trailer && !parseTrailerLink(trailer)) { setRatingError("Enlace de tráiler inválido."); return; }
    if (trailerPreview && !parsePreviewClip(trailerPreview)) { setRatingError("El clip para miniatura debe ser MP4 o HLS directo por HTTPS."); return; }
	if ((ratingCandidate || (age !== item.age_rating && age !== "UNRATED")) && (!ratingReason.trim() || age === "UNRATED")) { setRatingError("Elige una edad y escribe el motivo editorial."); return; }
    setBusy(true);
    try {
      const changes: Record<string, unknown> = {
        title,
        description,
        year,
        runtime_minutes: runtime,
		...(age !== item.age_rating || ratingCandidate || ratingReason.trim() ? {age_rating: age} : {}),
		...(ratingCandidate ? {rating_candidate:ratingCandidate} : {}),
		...(ratingCandidate || age !== item.age_rating || ratingReason.trim() ? {rating_review_reason:ratingReason.trim()} : {}),
        ...(role === "SUPER_ADMIN" ? { adult } : {}),
        genres: genres
          .split(",")
          .map((x) => x.trim())
          .filter(Boolean),
        poster_url: poster,
        backdrop_url: backdrop,
        trailer_url: trailer,
        trailer_preview_url: trailerPreview,
      };
      if (source) {
        changes.playback_url = emulatorSourceUrl(source);
        changes.source_type = detectSourceType(source, sourceHint);
      }
      await onSave(changes);
    } finally {
      setBusy(false);
    }
  };
	const refreshRatings = async () => {
	  if (!item.metadata_provider_id) return;
	  setRatingLoading(true); setRatingError(""); setRatingCandidate(null);
	  try {
	    const detail = await request<MetadataMovie>(`/admin/metadata/movies/${encodeURIComponent(item.metadata_provider_id)}`, session);
	    setRatingCandidates(detail.rating_candidates || []); setTrailerCandidates(detail.trailer_candidates || []); setRatingError(detail.rating_warning || "");
	  } catch (error) { setRatingError(error instanceof Error ? error.message : "No se pudo consultar el proveedor"); }
	  finally { setRatingLoading(false); }
	};
  return (
    <dialog
      ref={dialog}
      className="modal edit-modal"
      onClose={onClose}
      aria-labelledby="edit-movie-title"
    >
      <div className="modal-head">
        <div>
          <p className="section-label">Editar película</p>
          <h2 id="edit-movie-title">{item.title}</h2>
        </div>
        <button className="icon-action" onClick={onClose}>
          Cerrar
        </button>
      </div>
      <div className="form-grid">
        <Field label="Título">
          <input value={title} onChange={(e) => setTitle(e.target.value)} />
        </Field>
        <Field label="Año">
          <input
            type="number"
            value={year || ""}
            onChange={(e) => setYear(Number(e.target.value))}
          />
        </Field>
        <Field label="Duración en minutos">
          <input
            type="number"
            min="0"
            value={runtime || ""}
            onChange={(e) => setRuntime(Number(e.target.value))}
          />
        </Field>
        <Field label="Clasificación por edades" hint="18+ indica la edad recomendada; la casilla de contenido adulto controla el PIN.">
          <AgeRatingSelect value={age} onChange={setAge} />
        </Field>
        <AdultContentField role={role} adult={adult} onChange={setAdult} />
        <Field label="Sinopsis" wide>
          <textarea
            rows={4}
            value={description}
            onChange={(e) => setDescription(e.target.value)}
          />
        </Field>
        <Field label="Géneros, separados por coma" wide>
          <input value={genres} onChange={(e) => setGenres(e.target.value)} />
        </Field>
        <Field label="Poster URL" wide>
          <input
            type="url"
            value={poster}
            onChange={(e) => setPoster(e.target.value)}
          />
        </Field>
        <Field label="Backdrop URL" wide>
          <input
            type="url"
            value={backdrop}
            onChange={(e) => setBackdrop(e.target.value)}
          />
        </Field>
<Field label="Tráiler" wide><TrailerEditor value={trailer} onChange={setTrailer} previewValue={trailerPreview} onPreviewChange={setTrailerPreview} candidates={trailerCandidates} /></Field>
        <Field
          label="Reemplazar fuente (opcional)"
          hint="Déjalo vacío para conservar la fuente protegida actual."
          wide
        >
          <input
            type="url"
            value={source}
            onChange={(e) => setSource(e.target.value)}
            placeholder="https://servidor/video.mp4"
          />
        </Field>
        <VodSourceType value={sourceHint} onChange={setSourceHint} />
      </div>
	  {item.rating_conflict && <p role="alert">Revisión reabierta: la evidencia del proveedor cambió. La edad publicada se conserva. Confirma una decisión con motivo para cerrar el conflicto.</p>}
	  {item.rating_review && <p className="form-help">Clasificación vigente: {item.rating_review.country || "sin país"} · {item.rating_review.raw_rating || "decisión editorial"} · {item.rating_review.reviewed_by || "proveedor"}. Se conserva al editar otros campos.</p>}
	  {item.metadata_provider_id && <button type="button" className="button secondary" disabled={ratingLoading || readOnly} onClick={() => void refreshRatings()}>Reconsultar certificaciones</button>}
	  {(ratingLoading || ratingError || ratingCandidates.length > 0) && <RatingReview currentAge={item.age_rating} candidates={ratingCandidates} loading={ratingLoading} error={ratingError} selected={ratingCandidate} reason={ratingReason} onReasonChange={setRatingReason} onSelect={candidate => { setRatingCandidate(candidate); if (candidate?.suggested_level) setAge(candidate.suggested_level); }} />}
	  {!ratingCandidate && (age !== item.age_rating || item.age_rating_source === "UNVERIFIED" || item.rating_conflict) && age !== "UNRATED" && <label>Motivo de clasificación editorial<textarea value={ratingReason} onChange={event => setRatingReason(event.target.value)} required rows={2} /></label>}
      <div className="modal-actions">
        <button className="button secondary" onClick={onClose}>
          Cancelar
        </button>
        <button
          className="button primary"
          disabled={readOnly || busy || !title.trim()}
          onClick={() => void save()}
        >
          {busy ? "Guardando..." : "Guardar cambios"}
        </button>
      </div>
    </dialog>
  );
}
type Category = {
  id: string;
  name: string;
  published: boolean;
  adult: boolean;
  order: number;
};
function Categories({ session }: { session: Session }) {
  const [filters,setFilters]=useSearchFilters(session,"categories");
  const search=useAdminSearch<Category>("categories",session,filters,"categories");
  const items=search.data.items;
  const
    [name, setName] = useState(""),
    [adult, setAdult] = useState(false),
    [order, setOrder] = useState(0),
    [creating, setCreating] = useState(false),
    [message, setMessage] = useActionMessage("categories"),
    [editing, setEditing] = useState<Category | null>(null),
    [deleting, setDeleting] = useState<Category | null>(null),
    [hardDeleting, setHardDeleting] = useState<Category | null>(null);
  const load = async () => { search.reload(); };
  const save = async () => {
    if (!name.trim()) return setMessage("Escribe un nombre para la categoría.");
    try {
      await request("/admin/categories", session, {
        method: "POST",
        body: JSON.stringify({ name, publish: true, order, ...(session.role === "SUPER_ADMIN" ? { adult } : {}) }),
      });
      setName("");
      setAdult(false);
      setOrder(0);
      setCreating(false);
      await load();
      setMessage("Categoría creada.");
    } catch (e) {
      setMessage(e instanceof Error ? e.message : "No se pudo crear");
    }
  };
  const update = async (x: Category, changes: Partial<Category>) => {
    try {
      await request(`/admin/categories/${x.id}`, session, {
        method: "PATCH",
        body: JSON.stringify(changes),
      });
      await load();
      setMessage("Categoría actualizada.");
    } catch (error) {
      setMessage(
        error instanceof Error
          ? error.message
          : "No se pudo actualizar la categoría",
      );
    }
  };
  const archive = async (x: Category) => {
    try {
      await request(`/admin/categories/${x.id}`, session, { method: "DELETE" });
      await load();
      setMessage("Categoría archivada.");
    } catch (error) {
      setMessage(
        error instanceof Error
          ? error.message
          : "No se pudo archivar la categoría",
      );
    }
  };
  const remove = async (x: Category) => {
    try {
      await request(`/admin/categories/${x.id}/permanent`, session, {
        method: "DELETE",
      });
      setHardDeleting(null);
      await load();
      setMessage("Categoría eliminada definitivamente.");
    } catch (error) {
      setMessage(
        error instanceof Error
          ? error.message
          : "No se pudo eliminar la categoría",
      );
    }
  };
  return (
    <section className="content-page">
      <SearchToolbar search={search} label="Buscar categoría"><CatalogFilters kind="categories" value={filters} onChange={setFilters}/></SearchToolbar>
      <div className="page-intro">
        <div>
          <h2>Categorías</h2>
          <p>
            Organiza canales y contenido. Las categorías ocultas no aparecen en
            las TVs.
          </p>
        </div>
        <button className="button primary" onClick={() => setCreating(true)}>
          Crear categoría
        </button>
      </div>
      {creating && <article className="form-panel">
        <h3>Crear categoría</h3>
        <div className="form-grid compact">
          <Field label="Nombre">
            <input
              value={name}
              onChange={(e) => setName(e.target.value)}
              placeholder="Ej. Nacionales"
            />
          </Field>
          <Field label="Orden">
            <input
              type="number"
              value={order}
              onChange={(e) => setOrder(Number(e.target.value))}
            />
          </Field>
          <AdultContentField role={session.role} adult={adult} onChange={setAdult} />
        </div>
        <button className="button primary" onClick={() => void save()}>
          Crear categoría
        </button>
        <button className="button secondary" onClick={() => setCreating(false)}>
          Cancelar
        </button>
      </article>}
      {items.length === 0 && (
        <EmptyState
          title="Aún no hay categorías"
          copy="Crea una categoría antes de registrar canales."
          action="Crear categoría"
          onAction={() => setCreating(true)}
        />
      )}
      <div className="content-list">
        {items.map((x) => {
          const readOnly = session.role !== "SUPER_ADMIN" && x.adult;
          return (
          <article className="content-row" key={x.id}>
            <div className="row-main">
              <strong>{x.name}</strong>
              <span>
                Orden {x.order}
              </span>
              <Status
                active={x.published}
                label={x.published ? "Visible" : "Oculta"}
              />
              {x.adult && <Status active label="Contenido adulto" />}
              {readOnly && <small>Solo Super Admin puede modificar contenido adulto.</small>}
            </div>
            <div className="row-actions">
              <button disabled={readOnly} onClick={() => setEditing(x)}>Editar</button>
              <button
                className="primary-action"
                disabled={readOnly}
                onClick={() => void update(x, { published: !x.published })}
              >
                {x.published ? "Ocultar" : "Publicar"}
              </button>
              <button className="danger-action" disabled={readOnly} onClick={() => setDeleting(x)}>
                Archivar
              </button>
              {session.role === "SUPER_ADMIN" && (
                <button className="danger-action" onClick={() => setHardDeleting(x)}>
                  Eliminar
                </button>
              )}
            </div>
          </article>
          );
        })}
      </div>
      {editing && (
        <CategoryEditDialog
          item={editing}
          role={session.role}
          onClose={() => setEditing(null)}
          onSave={async (changes) => {
            await update(editing, changes);
            setEditing(null);
          }}
        />
      )}
      {deleting && (
        <ConfirmDialog
          title={`Archivar ${deleting.name}`}
          message="La categoría dejará de mostrarse. Sus canales se conservan, pero quedarán ocultos en las aplicaciones TV."
          onClose={() => setDeleting(null)}
          onConfirm={() => archive(deleting)}
        />
      )}
      {hardDeleting && (
        <ConfirmDialog
          title={`Eliminar ${hardDeleting.name}`}
          message="Solo puede eliminarse si no contiene canales. Esta acción es definitiva."
          confirmLabel="Eliminar definitivamente"
          onClose={() => setHardDeleting(null)}
          onConfirm={() => remove(hardDeleting)}
        />
      )}
    </section>
  );
}
function CategoryEditDialog({
  item,
  role,
  onSave,
  onClose,
}: {
  item: Category;
  role: string;
  onSave: (changes: Partial<Category>) => Promise<void>;
  onClose: () => void;
}) {
  const dialog = useRef<HTMLDialogElement>(null),
    [name, setName] = useState(item.name),
    [order, setOrder] = useState(item.order),
    [adult, setAdult] = useState(item.adult);
  const readOnly = role !== "SUPER_ADMIN" && item.adult;
  useEffect(() => {
    dialog.current?.showModal();
    return () => dialog.current?.close();
  }, []);
  return (
    <dialog ref={dialog} className="modal" onClose={onClose}>
      <div className="modal-head">
        <h2>Editar categoría</h2>
        <button className="icon-action" onClick={onClose}>
          Cerrar
        </button>
      </div>
      <div className="form-grid">
        <Field label="Nombre" wide>
          <input value={name} onChange={(e) => setName(e.target.value)} />
        </Field>
        <Field label="Orden">
          <input
            type="number"
            value={order}
            onChange={(e) => setOrder(Number(e.target.value))}
          />
        </Field>
        <AdultContentField role={role} adult={adult} onChange={setAdult} />
      </div>
      <div className="modal-actions">
        <button className="button secondary" onClick={onClose}>
          Cancelar
        </button>
        <button
          className="button primary"
          disabled={readOnly}
          onClick={() => void onSave({ name, order, ...(role === "SUPER_ADMIN" ? { adult } : {}) })}
        >
          Guardar cambios
        </button>
      </div>
    </dialog>
  );
}

type AdminChannel = {
  id: string;
  category_id: string;
 category_name?: string; category_adult?: boolean;
  name: string;
  age_rating: string;
  adult: boolean;
  published: boolean;
  active: boolean;
  featured: boolean;
  priority: number;
  artwork_url?: string;
  logo_url?: string;
  source_status: string;
  thumbnail_interval_minutes: number;
};
function Channels({ session,openId }: { session: Session;openId?:string }) {
  const [filters,setFilters]=useSearchFilters(session,"channels");
  const search=useAdminSearch<AdminChannel>("channels",session,filters,"channels");
  const items=search.data.items;
  const
    [categoryAdult, setCategoryAdult] = useState(false),
    [name, setName] = useState(""),
    [category, setCategory] = useState(""),
    [adult, setAdult] = useState(false),
    [url, setURL] = useState(""),
    [logo, setLogo] = useState(""),
    [thumbnailInterval, setThumbnailInterval] = useState(30),
    [creating, setCreating] = useState(false),
    [message, setMessage] = useActionMessage("channels"),
    [editing, setEditing] = useState<AdminChannel | null>(null),
    [preview, setPreview] = useState<{
      item: AdminChannel;
      source: PreviewSource;
    } | null>(null),
    [deleting, setDeleting] = useState<AdminChannel | null>(null),
    [hardDeleting, setHardDeleting] = useState<AdminChannel | null>(null);
  const inheritedAdult = categoryAdult;
  useEffect(()=>{if(!openId)return;const controller=new AbortController();searchAdmin<AdminChannel>("channels",{id:openId,limit:1},session,controller.signal).then(p=>{if(controller.signal.aborted)return;const item=p.items[0];if(item){setEditing(item);}else setMessage("El contenido ya no está disponible")}).catch(e=>{if(!controller.signal.aborted)setMessage(e.message)});return()=>controller.abort()},[openId,session.token]);
  const load = async () => { search.reload(); };
  const save = async () => {
    if (!name.trim() || !category || !url.trim())
      return setMessage("Completa nombre, categoría y URL HLS.");
    if (session.role !== "SUPER_ADMIN" && inheritedAdult)
      return setMessage("Solo Super Admin puede clasificar contenido adulto");
    try {
	  const created = await request<AdminChannel>("/admin/channels", session, {
        method: "POST",
        body: JSON.stringify({
          category_id: category,
          ...(session.role === "SUPER_ADMIN" ? { adult: adult || inheritedAdult } : {}),
          name,
          logo_url: logo,
          playback_url: url,
          thumbnail_interval_minutes: thumbnailInterval,
          publish: false,
        }),
      });
	  const validation = await request<SourceValidationResult>(`/admin/channels/${created.id}/validate-source`, session, { method: "POST" });
      setName("");
      setURL("");
      setLogo("");
      setAdult(false);
      setCreating(false);
      await load();
	  setMessage(validation.status === "VALID" ? "Canal guardado y señal validada. Ya puedes publicarlo." : `Canal guardado como borrador. ${sourceValidationFailureMessage(validation)}`);
    } catch (e) {
      setMessage(e instanceof Error ? e.message : "No se pudo crear el canal");
    }
  };
  const update = async (x: AdminChannel, changes: Record<string, unknown>) => {
    try {
      await request(`/admin/channels/${x.id}`, session, {
        method: "PATCH",
        body: JSON.stringify(changes),
      });
      await load();
      setMessage("Canal actualizado.");
    } catch (error) {
      setMessage(
        error instanceof Error
          ? error.message
          : "No se pudo actualizar el canal",
      );
    }
  };
  const validate = async (x: AdminChannel) => {
    setMessage(
      `Validando la señal de ${x.name}. Puede tardar unos segundos...`,
    );
    try {
      const result = await request<SourceValidationResult>(`/admin/channels/${x.id}/validate-source`, session, {
        method: "POST",
      });
      await load();
      setMessage(
        result.status === "VALID"
          ? `Fuente validada. HTTP ${result.http_status ?? "sin dato"}, ${result.latency_ms ?? 0} ms.`
          : sourceValidationFailureMessage(result),
      );
    } catch (e) {
      setMessage(e instanceof Error ? e.message : "No se pudo validar");
    }
  };
  const capture = async (x: AdminChannel) => {
    try {
      await request(`/admin/channels/${x.id}/recapture-thumbnail`, session, {
        method: "POST",
      });
      await load();
      setMessage("Imagen capturada desde la señal.");
    } catch (e) {
      setMessage(
        e instanceof Error ? e.message : "Valida la fuente antes de capturar",
      );
    }
  };
  const openPreview = async (x: AdminChannel) => {
    try {
      const source = await request<PreviewSource>(
        `/admin/channels/${x.id}/preview`,
        session,
        { method: "POST" },
      );
      setPreview({ item: x, source });
    } catch (e) {
      setMessage(
        e instanceof Error ? e.message : "Valida la señal antes de verla",
      );
    }
  };
  const archive = async (x: AdminChannel) => {
    await request(`/admin/channels/${x.id}`, session, { method: "DELETE" });
    await load();
    setMessage("Canal archivado.");
  };
  const remove = async (x: AdminChannel) => {
    await request(`/admin/channels/${x.id}/permanent`, session, {
      method: "DELETE",
    });
    await load();
    setMessage("Canal eliminado definitivamente.");
  };
  return (
    <section className="content-page"><SearchToolbar search={search} label="Buscar canal"><CatalogFilters kind="channels" value={filters} onChange={setFilters}/><ContentPicker session={session} kind="categories" label="Categoría" value={String(filters.category_id??"")} onChange={id=>setFilters({...filters,category_id:id})}/></SearchToolbar>
      <div className="page-intro">
        <div>
          <h2>Canales en vivo</h2>
          <p>
            Configura cada señal HLS y comprueba que funciona antes de
            publicarla.
          </p>
        </div>
        <button className="button primary" onClick={() => setCreating(true)}>
          Crear canal
        </button>
      </div>
      {creating && <article className="form-panel">
        <h3>Crear canal</h3>
		<p className="form-help">Solo necesitas nombre, categoría y señal HLS. Al guardar comprobaremos la transmisión automáticamente.</p>
		<ol className="guided-steps compact-steps"><li className={name ? "done" : "active"}><b>1</b><span>Identificar<small>Nombre y categoría</small></span></li><li className={url ? "done" : ""}><b>2</b><span>Agregar señal<small>Enlace .m3u8</small></span></li><li><b>3</b><span>Validar y publicar<small>Comprobación automática</small></span></li></ol>
        <div className="form-grid">
          <Field label="Nombre del canal">
            <input
              value={name}
              onChange={(e) => setName(e.target.value)}
              placeholder="Ej. América TV"
            />
          </Field>
          <ContentPicker session={session} kind="categories" label="Categoría" value={category} onChange={(id,item)=>{setCategory(id);setCategoryAdult(!!item?.adult)}} disabledReason={item=>session.role!=="SUPER_ADMIN"&&item.adult?"Solo Super Admin":""}/>
          <AdultContentField role={session.role} adult={adult} onChange={setAdult} inherited={inheritedAdult} />
          <Field label="URL HLS" hint="Debe terminar en .m3u8" wide>
            <input
              type="url"
              value={url}
              onChange={(e) => setURL(e.target.value)}
              placeholder="https://servidor/canal/master.m3u8"
            />
          </Field>
          <Field label="Logo URL (opcional)" wide>
            <input
              type="url"
              value={logo}
              onChange={(e) => setLogo(e.target.value)}
            />
          </Field>
          <Field label="Actualizar miniatura cada">
            <select value={thumbnailInterval} onChange={(e) => setThumbnailInterval(Number(e.target.value))}>
              <option value={15}>15 minutos</option>
              <option value={30}>30 minutos</option>
              <option value={60}>60 minutos</option>
            </select>
          </Field>
        </div>
        <button className="button primary" disabled={session.role !== "SUPER_ADMIN" && inheritedAdult} onClick={() => void save()}>
		  Guardar y validar
        </button>
        <button className="button secondary" onClick={() => setCreating(false)}>
          Cancelar
        </button>
      </article>}
      {items.length === 0 && (
        <EmptyState
          title="Aún no hay canales"
          copy="Crea el primer canal, valida su señal HLS y publícalo para mostrarlo en TV."
          action="Crear canal"
          onAction={() => setCreating(true)}
        />
      )}
      <div className="content-list">
        {items.map((x) => {
          const readOnly = session.role !== "SUPER_ADMIN" && (x.adult || !!x.category_adult);
          return (
          <article className="content-row" key={x.id}>
            {x.artwork_url || x.logo_url ? (
              <img className="thumb" src={x.artwork_url || x.logo_url} alt="" />
            ) : (
              <div className="thumb placeholder" aria-hidden="true">
                TV
              </div>
            )}
            <div className="row-main">
              <strong>{x.name}</strong>
              <span>
                {x.category_name ??
                  "Sin categoría"}{" "}
                · Orden {x.priority} · Miniatura cada {x.thumbnail_interval_minutes} min
              </span>
              <div className="status-line">
                <Status
                  active={x.published}
                  label={x.published ? "Publicado" : "Borrador"}
                />
                <Status
                  active={x.active}
                  label={x.active ? "Activo" : "Inactivo"}
                />
                  <Status active={x.source_status === "VALID"} label={sourceStatusLabel(x.source_status)} />
                {(x.adult || x.category_adult) && <Status active label="Contenido adulto" />}
              </div>
              {readOnly && <small>Solo Super Admin puede modificar contenido adulto.</small>}
            </div>
            <div className="row-actions">
              <button disabled={readOnly} onClick={() => setEditing(x)}>Editar</button>
              <button onClick={() => void openPreview(x)}>Vista previa</button>
              <button disabled={readOnly} onClick={() => void validate(x)}>Validar fuente</button>
              <button disabled={readOnly} onClick={() => void capture(x)}>Capturar imagen</button>
              <button disabled={readOnly} onClick={() => void update(x, { featured: !x.featured })}>
                {x.featured ? "Quitar destacado" : "Destacar"}
              </button>
              <button
                className="primary-action"
                disabled={readOnly}
                onClick={() => void update(x, { published: !x.published })}
              >
                {x.published ? "Despublicar" : "Publicar"}
              </button>
              <button disabled={readOnly} onClick={() => void update(x, { active: !x.active })}>
                {x.active ? "Desactivar" : "Activar"}
              </button>
              <button className="danger-action" disabled={readOnly} onClick={() => setDeleting(x)}>
                Archivar
              </button>
              {session.role === "SUPER_ADMIN" && (
                <button className="danger-action" onClick={() => setHardDeleting(x)}>
                  Eliminar
                </button>
              )}
            </div>
          </article>
          );
        })}
      </div>
      {editing && (
        <ChannelEditDialog
          item={editing}
          role={session.role}
          session={session}
          onClose={() => setEditing(null)}
          onSave={async (changes) => {
            await update(editing, changes);
            setEditing(null);
          }}
        />
      )}
      {preview && (
        <PreviewDialog
          title={preview.item.name}
          source={preview.source}
          onClose={() => setPreview(null)}
        />
      )}{" "}
      {deleting && (
        <ConfirmDialog
          title={`Archivar ${deleting.name}`}
          message="El canal dejará de aparecer en el Admin y en las aplicaciones TV."
          onClose={() => setDeleting(null)}
          onConfirm={() => archive(deleting)}
        />
      )}
      {hardDeleting && (
        <ConfirmDialog
          title={`Eliminar ${hardDeleting.name}`}
          message="Esta acción es definitiva. Se eliminarán el canal, su fuente y favoritos relacionados."
          confirmLabel="Eliminar definitivamente"
          onClose={() => setHardDeleting(null)}
          onConfirm={() => remove(hardDeleting)}
        />
      )}
    </section>
  );
}
function ChannelEditDialog({
  item,
  role,
  session,
  onSave,
  onClose,
}: {
  item: AdminChannel;
  role: string;
  session: Session;
  onSave: (changes: Record<string, unknown>) => Promise<void>;
  onClose: () => void;
}) {
  const dialog = useRef<HTMLDialogElement>(null),
    [name, setName] = useState(item.name),
    [category, setCategory] = useState(item.category_id),
    [categoryAdult,setCategoryAdult] = useState(!!item.category_adult),
    [age, setAge] = useState(item.age_rating),
    [adult, setAdult] = useState(item.adult),
    [logo, setLogo] = useState(item.logo_url ?? ""),
    [priority, setPriority] = useState(item.priority),
    [thumbnailInterval, setThumbnailInterval] = useState(item.thumbnail_interval_minutes || 30),
    [source, setSource] = useState("");
  const inheritedAdult = categoryAdult;
  const readOnly = role !== "SUPER_ADMIN" && (item.adult || inheritedAdult || !!item.category_adult);
  useEffect(() => {
    dialog.current?.showModal();
    return () => dialog.current?.close();
  }, []);
  const save = () => {
    if (readOnly) return;
    const changes: Record<string, unknown> = {
      name,
      category_id: category,
      age_rating: age,
      ...(role === "SUPER_ADMIN" ? { adult: adult || inheritedAdult } : {}),
      logo_url: logo,
      priority,
      thumbnail_interval_minutes: thumbnailInterval,
    };
    if (source) changes.playback_url = source;
    return onSave(changes);
  };
  return (
    <dialog ref={dialog} className="modal edit-modal" onClose={onClose}>
      <div className="modal-head">
        <h2>Editar canal</h2>
        <button className="icon-action" onClick={onClose}>
          Cerrar
        </button>
      </div>
      <div className="form-grid">
        <Field label="Nombre">
          <input value={name} onChange={(e) => setName(e.target.value)} />
        </Field>
        <ContentPicker session={session} kind="categories" label="Categoría" value={category} onChange={(id,selected)=>{setCategory(id);setCategoryAdult(!!selected?.adult)}} disabled={readOnly} disabledReason={selected=>role!=="SUPER_ADMIN"&&selected.adult?"Solo Super Admin":""}/>
        <Field label="Clasificación por edades" hint="18+ indica la edad recomendada; la casilla de contenido adulto controla el PIN.">
          <AgeRatingSelect value={age} onChange={setAge} />
        </Field>
        <Field label="Orden">
          <input
            type="number"
            value={priority}
            onChange={(e) => setPriority(Number(e.target.value))}
          />
        </Field>
        <Field label="Actualizar miniatura cada">
          <select value={thumbnailInterval} onChange={(e) => setThumbnailInterval(Number(e.target.value))}>
            <option value={15}>15 minutos</option>
            <option value={30}>30 minutos</option>
            <option value={60}>60 minutos</option>
          </select>
        </Field>
        <Field label="Logo URL" wide>
          <input
            type="url"
            value={logo}
            onChange={(e) => setLogo(e.target.value)}
          />
        </Field>
        <Field
          label="Reemplazar URL HLS (opcional)"
          hint="Al cambiarla, el canal vuelve a borrador hasta validarla."
          wide
        >
          <input
            type="url"
            value={source}
            onChange={(e) => setSource(e.target.value)}
          />
        </Field>
        <AdultContentField role={role} adult={adult} onChange={setAdult} inherited={inheritedAdult} />
      </div>
      <div className="modal-actions">
        <button className="button secondary" onClick={onClose}>
          Cancelar
        </button>
        <button className="button primary" disabled={readOnly} onClick={() => void save()}>
          Guardar cambios
        </button>
      </div>
    </dialog>
  );
}

type AdminSeries = {
  rating_conflict?: {reason:string;detected_at:string};
  id: string;
  age_rating_source?: string;
	age_rating_country?: string;
	rating_review?: {country?:string;raw_rating?:string;system?:string;reference?:string;reviewed_by?:string;verified_at?:string};
  title: string;
  description: string;
  year: number;
  age_rating: string;
  adult: boolean;
  trailer_url?: string;
  trailer_preview_url?: string;
  poster_url?: string;
  backdrop_url?: string;
  published: boolean;
  featured: boolean;
  priority: number;
  metadata_provider_id?: string;
  genres?: string[];
  cast?: string[];
  director?: string;
  provider_rating?: number;
  provider_vote_count?: number;
};
type MetadataSeries = MetadataMovie & {
  seasons?: Array<{
    season_number: number;
    title: string;
    episodes: Array<{
      episode_number: number;
      title: string;
      description: string;
      thumbnail_url?: string;
      runtime_minutes?: number;
    }>;
  }>;
};
type AdminSeason = {
  id: string;
  series_id: string;
  season_number: number;
  title: string;
  order: number;
};
type AdminEpisode = {
  id: string;
  season_id: string;
  episode_number: number;
  title: string;
  description: string;
  runtime_minutes: number;
  thumbnail_url?: string;
  artwork_url?: string;
  published: boolean;
  intro_start_seconds: number;
  intro_end_seconds: number;
  credits_start_seconds: number;
  order: number;
  source_status: string;
  intro_detection_method: "NONE" | "AUTOMATIC" | "MANUAL";
  intro_detection_status:
    | "NOT_ANALYZED"
    | "PENDING"
    | "DETECTED"
    | "REVIEW"
    | "NOT_FOUND"
    | "FAILED"
    | "CONFIRMED";
  intro_detection_confidence?: number;
  intro_suggested_start_seconds?: number;
  intro_suggested_end_seconds?: number;
  credits_detection_method: "NONE" | "AUTOMATIC" | "MANUAL";
  credits_detection_status:
    | "NOT_ANALYZED"
    | "PENDING"
    | "DETECTED"
    | "REVIEW"
    | "NOT_FOUND"
    | "FAILED"
    | "CONFIRMED";
  credits_detection_confidence?: number;
  credits_suggested_start_seconds?: number;
	  detection_evidence?: Array<{
	    kind: "INTRO" | "CREDITS" | "POST_CREDITS";
	    scope: "INDIVIDUAL" | "SEASON_CONSENSUS" | "FINAL_DECISION";
	    start_seconds: number;
	    end_seconds: number;
	    raw_start_seconds: number;
	    raw_end_seconds: number;
	    confidence: number;
	    audio_score: number;
	    visual_score: number;
	    support_count: number;
	    compared_count: number;
	    class: string;
	  }>;
};
function introDetectionLabel(episode: AdminEpisode) {
  switch (episode.intro_detection_status) {
    case "PENDING":
      return "Intro: análisis pendiente";
    case "DETECTED":
      return "Intro: detectada automáticamente";
    case "CONFIRMED":
      return "Intro: confirmada manualmente";
    case "REVIEW":
      return "Intro: sugerencia para revisar";
    case "NOT_FOUND":
      return "Intro: no se encontró un patrón común";
    case "FAILED":
      return "Intro: el análisis falló; puedes reintentarlo";
    default:
      return "Intro: aún no analizada";
  }
}
function creditsDetectionLabel(episode: AdminEpisode) {
  switch (episode.credits_detection_status) {
    case "PENDING": return "Créditos: análisis pendiente";
    case "DETECTED": return "Créditos: detectados automáticamente";
    case "CONFIRMED": return "Créditos: confirmados manualmente";
    case "REVIEW": return "Créditos: sugerencia para revisar";
    case "NOT_FOUND": return "Créditos: no se encontró un patrón común";
    case "FAILED": return "Créditos: el análisis falló; puedes reintentarlo";
    default: return "Créditos: aún no analizados";
  }
}
function isConfirmedSegment(method: string, status: string) {
  return (method === "MANUAL" && status === "CONFIRMED") || (method === "AUTOMATIC" && status === "DETECTED");
}
function visibleCreditsStart(episode: AdminEpisode) {
  return isConfirmedSegment(episode.credits_detection_method, episode.credits_detection_status) && episode.credits_start_seconds > 0
    ? `${episode.credits_start_seconds}s`
    : "pendiente";
}

function detectionEvidenceLabel(episode: AdminEpisode, kind: "INTRO" | "CREDITS" | "POST_CREDITS") {
	const evidence = (episode.detection_evidence ?? []).filter((item) => item.kind === kind);
	if (!evidence.length) return null;
	return evidence.map((item) => {
	  const scope = item.scope === "INDIVIDUAL" ? "Individual" : item.scope === "SEASON_CONSENSUS" ? "Consenso" : "Decisión";
	  const range = kind === "CREDITS" ? `desde ${item.start_seconds}s` : `${item.start_seconds}s–${item.end_seconds}s`;
	  return `${scope}: ${range} · ${Math.round(item.confidence * 100)}% · ${item.support_count}/${item.compared_count}`;
	}).join(" · ");
}
function SeriesAdmin({ session,openId }: { session: Session;openId?:string }) {
  const [series, setSeries] = useState<AdminSeries[]>([]),
    [seriesId, setSeriesId] = useState(""),
    [seasons, setSeasons] = useState<AdminSeason[]>([]),
    [seasonId, setSeasonId] = useState(""),
    [episodes, setEpisodes] = useState<AdminEpisode[]>([]),
    [seriesTitle, setSeriesTitle] = useState(""),
    [adult, setAdult] = useState(false),
    [seriesDescription, setSeriesDescription] = useState(""),
    [seriesMetadataQuery, setSeriesMetadataQuery] = useState(""),
    [seriesMetadataResults, setSeriesMetadataResults] = useState<MetadataSeries[]>([]),
    [selectedSeriesMetadata, setSelectedSeriesMetadata] = useState<MetadataSeries | null>(null),
    [seriesYear, setSeriesYear] = useState(0),
    [seriesAgeRating, setSeriesAgeRating] = useState("UNRATED"),
	[seriesRatingCandidate, setSeriesRatingCandidate] = useState<RatingCandidate | null>(null),
	[seriesRatingReason, setSeriesRatingReason] = useState(""),
	[seriesRatingLoading, setSeriesRatingLoading] = useState(false),
	[seriesRatingError, setSeriesRatingError] = useState(""),
    [seriesGenres, setSeriesGenres] = useState(""),
    [seriesCast, setSeriesCast] = useState(""),
    [seriesDirector, setSeriesDirector] = useState(""),
    [seriesPoster, setSeriesPoster] = useState(""),
    [seriesBackdrop, setSeriesBackdrop] = useState(""),
    [seriesTrailer, setSeriesTrailer] = useState(""),
    [seriesTrailerPreview, setSeriesTrailerPreview] = useState(""),
    [creatingSeries, setCreatingSeries] = useState(false),
    [seasonNumber, setSeasonNumber] = useState(1),
    [episodeNumber, setEpisodeNumber] = useState(1),
    [episodeTitle, setEpisodeTitle] = useState(""),
    [source, setSource] = useState(""),
    [sourceHint, setSourceHint] = useState("MP4"),
    [introStart, setIntroStart] = useState(0),
    [introEnd, setIntroEnd] = useState(0),
    [credits, setCredits] = useState(0),
    [bulkSources, setBulkSources] = useState(""),
    [bulkBusy, setBulkBusy] = useState(false),
    [episodeSaving, setEpisodeSaving] = useState(false),
    [savedValidationPending, setSavedValidationPending] = useState<AdminEpisode[]>([]),
    [retryingSavedId, setRetryingSavedId] = useState(""),
    [message, setMessage] = useActionMessage("series"),
    [editingSeries, setEditingSeries] = useState<AdminSeries | null>(null),
    [editingSeason, setEditingSeason] = useState<AdminSeason | null>(null),
    [editingEpisode, setEditingEpisode] = useState<AdminEpisode | null>(null),
    [prepKick, setPrepKick] = useState<Record<string, number>>({}),
    [introKick, setIntroKick] = useState(0),
    [introActive, setIntroActive] = useState(false),
    [introRequesting, setIntroRequesting] = useState(false),
    [preview, setPreview] = useState<{
      item: AdminEpisode;
      source: PreviewSource;
    } | null>(null),
    [deleting, setDeleting] = useState<{
      kind: "series" | "seasons" | "episodes";
      id: string;
      title: string;
    } | null>(null),
    [hardDeleting, setHardDeleting] = useState<{
      kind: "series" | "seasons" | "episodes";
      id: string;
      title: string;
    } | null>(null);
  const [seriesFilters,setSeriesFilters]=useSearchFilters(session,"series");
  const seriesSearch=useAdminSearch<AdminSeries>("series",session,seriesFilters,"series");
  const seasonsSearch=useAdminSearch<AdminSeason>("seasons",session,{series_id:seriesId||"00000000-0000-0000-0000-000000000000"});
  const episodesSearch=useAdminSearch<AdminEpisode>("episodes",session,{season_id:seasonId||"00000000-0000-0000-0000-000000000000"});
  const selection = useRef({ seriesId: "", seasonId: "", seasonsRequest: 0, episodesRequest: 0 });
  const selectSeason = (id: string, created?:AdminSeason) => {
    if (id && ![...(created?[created]:[]),...seasonsSearch.data.items,...seasons].some(item=>item.id===id && item.series_id===selection.current.seriesId)) return;
    if (selection.current.seasonId === id) return;
    selection.current.seasonId = id;
    selection.current.episodesRequest += 1;
    setSeasonId(id);
    setEpisodes([]);
    setEditingSeason(null);
    setEditingEpisode(null);
    setPreview(null);
    setDeleting(null);
    setHardDeleting(null);
    setIntroActive(false);
  };
  const selectSeries = (id: string) => {
    if (selection.current.seriesId === id) return;
    selection.current.seriesId = id;
    selection.current.seasonsRequest += 1;
    setSeriesId(id);
    setSeasons([]);
    selectSeason("");
    setEditingSeries(null);
    setDeleting(null);
    setHardDeleting(null);
  };
  useEffect(()=>{if(!openId)return;const controller=new AbortController();searchAdmin<AdminSeries>("series",{id:openId,limit:1},session,controller.signal).then(p=>{if(controller.signal.aborted)return;const item=p.items[0];if(item){setEditingSeries(item);setSeries(current=>[item,...current.filter(v=>v.id!==item.id)]);selectSeries(item.id);setEditingSeries(item);}else setMessage("El contenido ya no está disponible")}).catch(e=>{if(!controller.signal.aborted)setMessage(e.message)});return()=>controller.abort()},[openId,session.token]);
  const loadSeries = async () => { seriesSearch.reload(); };
  useEffect(()=>{if(seriesSearch.loading)return;const page=seriesSearch.data.items;setSeries(previous=>{const selected=previous.find(v=>v.id===selection.current.seriesId);return selected&&!page.some(v=>v.id===selected.id)?[selected,...page]:page});if(!selection.current.seriesId&&page.length)selectSeries(page[0].id)},[seriesSearch.data,seriesSearch.loading]);
  useEffect(()=>{if(!seriesId)return;const controller=new AbortController();searchAdmin<AdminSeries>("series",{id:seriesId,limit:1},session,controller.signal).then(page=>{if(controller.signal.aborted||selection.current.seriesId!==seriesId)return;const selected=page.items[0];if(!selected){selectSeries("");return}setSeries(current=>[selected,...current.filter(item=>item.id!==selected.id)])}).catch(e=>{if(!controller.signal.aborted)setMessage(e.message)});return()=>controller.abort()},[seriesId,seriesSearch.data,session.token]);
  useEffect(()=>{if(!seasonId)return;const controller=new AbortController();searchAdmin<AdminSeason>("seasons",{id:seasonId,series_id:seriesId,limit:1},session,controller.signal).then(page=>{if(controller.signal.aborted||selection.current.seasonId!==seasonId)return;const selected=page.items[0];if(!selected){selectSeason("");return}setSeasons(current=>[selected,...current.filter(item=>item.id!==selected.id)])}).catch(e=>{if(!controller.signal.aborted)setMessage(e.message)});return()=>controller.abort()},[seasonId,seriesId,seasonsSearch.data,session.token]);
  const readOnly = session.role !== "SUPER_ADMIN" && !!series.find((item) => item.id === seriesId)?.adult;
  const loadSeasons = async (id:string) => {if(id===selection.current.seriesId)seasonsSearch.reload();};
  const loadEpisodes = async (id:string) => {if(id===selection.current.seasonId)episodesSearch.reload();};
  useEffect(()=>{if(seasonsSearch.loading)return;const page=orderSeasons(seasonsSearch.data.items);setSeasons(previous=>{const selected=previous.find(v=>v.id===selection.current.seasonId);return orderSeasons(selected&&!page.some(v=>v.id===selected.id)?[selected,...page]:page)});if(!selection.current.seasonId&&page.length)selectSeason(page[0].id)},[seasonsSearch.data,seasonsSearch.loading]);
  useEffect(()=>{if(!episodesSearch.loading)setEpisodes(orderEpisodes(episodesSearch.data.items))},[episodesSearch.data,episodesSearch.loading]);
  useEffect(() => {
    if (!seasonId || !episodes.some((episode) => episode.intro_detection_status === "PENDING"))
      return;
    const timer = window.setInterval(() => void loadEpisodes(seasonId), 5000);
    return () => window.clearInterval(timer);
  }, [seasonId, episodes]);
  const searchSeriesMetadata = async () => {
    if (!seriesMetadataQuery.trim()) {
      setMessage("Escribe el nombre de la serie para buscar su ficha.");
      return;
    }
    setMessage("Buscando ficha de la serie…");
    try {
      const result = await request<{ items: MetadataSeries[] }>(`/admin/metadata/series?q=${encodeURIComponent(seriesMetadataQuery)}`, session);
      setSeriesMetadataResults(result.items);
      setMessage(result.items.length ? "Elige la ficha correcta." : "No encontramos esa serie. Puedes llenar los datos manualmente.");
    } catch (error) {
      setMessage(error instanceof Error ? error.message : "No se pudo buscar metadata");
    }
  };
  const chooseSeriesMetadata = async (item: MetadataSeries) => {
    setSelectedSeriesMetadata(item);
	setSeriesRatingCandidate(null);
	setSeriesRatingReason("");
	setSeriesRatingError("");
	setSeriesRatingLoading(true);
    try {
      const detail = await request<MetadataSeries>(`/admin/metadata/series/${encodeURIComponent(item.provider_id)}`, session);
      setSelectedSeriesMetadata(detail);
      setSeriesTitle(detail.title);
      setSeriesDescription(detail.description || "");
      setSeriesYear(detail.year || 0);
      setSeriesAgeRating(detail.age_rating || "UNRATED");
      setSeriesGenres(detail.genres.join(", "));
      setSeriesCast(detail.cast?.join(", ") || "");
      setSeriesDirector(detail.director || "");
      setSeriesPoster(detail.poster_url || "");
      setSeriesBackdrop(detail.backdrop_url || "");
      const episodeCount = (detail.seasons || []).reduce((total, season) => total + season.episodes.length, 0);
      setMessage(
        episodeCount
          ? `Ficha cargada: ${detail.seasons?.length} temporadas y ${episodeCount} episodios. Al crear la serie se armará el catálogo; luego solo pegas los enlaces.`
          : "Ficha cargada. Revísala antes de crear la serie.",
      );
    } catch (error) {
	  setSelectedSeriesMetadata(null);
	  setSeriesRatingError(error instanceof Error ? error.message : "No se pudo cargar la ficha");
      setMessage(error instanceof Error ? error.message : "No se pudo cargar la ficha");
	} finally {
	  setSeriesRatingLoading(false);
    }
  };
  const createSeries = async () => {
    if (!seriesTitle.trim())
      return setMessage("Escribe el título de la serie.");
    if (seriesTrailer && !parseTrailerLink(seriesTrailer)) return setMessage("Enlace de tráiler inválido.");
    if (seriesTrailerPreview && !parsePreviewClip(seriesTrailerPreview)) return setMessage("El clip para miniatura debe ser MP4 o HLS directo por HTTPS.");
	if (seriesRatingCandidate && (!seriesRatingReason.trim() || seriesAgeRating === "UNRATED")) return setMessage("Confirma la edad y explica el motivo de la clasificación elegida.");
	const manualReview = !seriesRatingCandidate && seriesAgeRating !== "UNRATED" && (!selectedSeriesMetadata || seriesAgeRating !== (selectedSeriesMetadata.age_rating || "UNRATED"));
	if (manualReview && !seriesRatingReason.trim()) return setMessage("Explica el motivo de la clasificación editorial antes de guardar.");
    try {
      const created = await request<AdminSeries>("/admin/series", session, {
        method: "POST",
        body: JSON.stringify({
          metadata_id: selectedSeriesMetadata?.provider_id,
          title: seriesTitle,
          ...(session.role === "SUPER_ADMIN" ? { adult } : {}),
          description: seriesDescription,
          year: seriesYear,
          ...(!selectedSeriesMetadata || seriesRatingCandidate || seriesAgeRating !== (selectedSeriesMetadata.age_rating || "UNRATED")
            ? { age_rating: seriesAgeRating }
            : {}),
		  ...(seriesRatingCandidate ? {rating_candidate:seriesRatingCandidate} : {}),
		  ...(seriesRatingCandidate || manualReview ? {rating_review_reason:seriesRatingReason.trim()} : {}),
          genres: seriesGenres.split(",").map((value) => value.trim()).filter(Boolean),
          cast: seriesCast.split(",").map((value) => value.trim()).filter(Boolean),
          director: seriesDirector,
          poster_url: seriesPoster,
          backdrop_url: seriesBackdrop,
          trailer_url: seriesTrailer,
          trailer_preview_url: seriesTrailerPreview,
          publish: false,
        }),
      });
      const catalog = selectedSeriesMetadata?.seasons || [];
      let episodeCount = 0;
      for (const season of catalog) {
        const savedSeason = await request<AdminSeason>(`/admin/series/${created.id}/seasons`, session, {
          method: "POST",
          body: JSON.stringify({
            season_number: season.season_number,
            title: season.title || `Temporada ${season.season_number}`,
            order: season.season_number,
          }),
        });
        for (const episode of season.episodes) {
          await request(`/admin/seasons/${savedSeason.id}/episodes`, session, {
            method: "POST",
            body: JSON.stringify({
              episode_number: episode.episode_number,
              title: episode.title,
              description: episode.description || "",
              thumbnail_url: episode.thumbnail_url || "",
              runtime_minutes: episode.runtime_minutes || 0,
              order: episode.episode_number,
              publish: false,
            }),
          });
          episodeCount += 1;
        }
      }
      setSeriesTitle("");
      setAdult(false);
      setSeriesDescription("");
      setSelectedSeriesMetadata(null);
      setSeriesMetadataResults([]);
      setCreatingSeries(false);
      await loadSeries();
      selectSeries(created.id);
      setMessage(
        episodeCount
          ? `Serie creada con ${catalog.length} temporadas y ${episodeCount} episodios. Abre una temporada y pega los enlaces.`
          : "Serie creada como borrador.",
      );
    } catch (e) {
      setMessage(e instanceof Error ? e.message : "No se pudo crear");
    }
  };
  const updateSeries = async (
    x: AdminSeries,
    changes: Record<string, unknown>,
  ) => {
    try {
      await request(`/admin/series/${x.id}`, session, {
        method: "PATCH",
        body: JSON.stringify(changes),
      });
      await loadSeries();
      setMessage("Serie actualizada.");
    } catch (error) {
      setMessage(
        error instanceof Error
          ? error.message
          : "No se pudo actualizar la serie",
      );
      throw error;
    }
  };
  const createSeason = async () => {
    if (!seriesId) return;
    try {
      const result = await request<AdminSeason>(`/admin/series/${seriesId}/seasons`, session, {
        method: "POST",
        body: JSON.stringify({
          season_number: seasonNumber,
          title: `Temporada ${seasonNumber}`,
          order: seasonNumber,
        }),
      });
      await loadSeasons(seriesId);
      if (selection.current.seriesId !== seriesId) return;
      if(result.series_id!==seriesId)return;
      setSeasons(current=>[result,...current.filter(item=>item.id!==result.id)]);
      selectSeason(result.id,result); // The create response is bound to the current series.
      setMessage(`Temporada ${seasonNumber} creada. Ahora agrega episodios.`);
    } catch (e) {
      setMessage(
        e instanceof Error ? e.message : "No se pudo crear la temporada",
      );
    }
  };
  const updateSeason = async (
    item: AdminSeason,
    changes: Record<string, unknown>,
  ) => {
    try {
      await request(`/admin/seasons/${item.id}`, session, {
        method: "PATCH",
        body: JSON.stringify(changes),
      });
      await loadSeasons(seriesId);
      setMessage("Temporada actualizada.");
    } catch (error) {
      setMessage(
        error instanceof Error
          ? error.message
          : "No se pudo actualizar la temporada",
      );
      throw error;
    }
  };
  const selectedSeasonValid = !!seasonId && seasons.some(item=>item.id===seasonId && item.series_id===seriesId);
  const createEpisode = async () => {
    if (readOnly || episodeSaving) return;
    if (!selectedSeasonValid || !episodeTitle.trim() || !source.trim())
      return setMessage("Completa temporada, título y URL del episodio.");
    setEpisodeSaving(true);
    try {
      const playback = emulatorSourceUrl(source);
      const { created, validation } = await saveVodDraft({
        onSaved: created => {
          setEpisodeTitle("");
          setSource("");
          setSavedValidationPending(current => [...current, created]);
        },
        create: () => request<AdminEpisode>(`/admin/seasons/${seasonId}/episodes`, session, {
        method: "POST",
        body: JSON.stringify({
          episode_number: episodeNumber,
          title: episodeTitle,
          playback_url: playback,
          source_type: detectSourceType(playback, sourceHint),
          intro_start_seconds: introStart,
          intro_end_seconds: introEnd,
          credits_start_seconds: credits,
          order: episodeNumber,
          publish: false,
        }),
        }),
        validate: created => request<SourceValidationResult>(`/admin/episodes/${created.id}/validate-source`, session, { method: "POST" }),
      });
      if (validation) setSavedValidationPending(current => current.filter(item => item.id !== created.id));
      await loadEpisodes(seasonId);
      if (hasQueuedPreparation(validation)) {
        setPrepKick((current) => ({ ...current, [created.id]: (current[created.id] || 0) + 1 }));
      }
      setMessage(validation ? sourcePreparationMessage(
        validation,
        "Episodio guardado y fuente validada",
        "Episodio guardado, pero la fuente no se pudo validar. Corrige el enlace antes de publicarlo.",
      ) : `Episodio ${created.episode_number} (${created.id}) guardado; no se pudo confirmar la programación. Reintenta la validación de este mismo episodio.`);
    } catch (e) {
      setMessage(
        e instanceof Error ? e.message : "No se pudo crear el episodio",
      );
    } finally { setEpisodeSaving(false); }
  };
  const createEpisodesBulk = async () => {
    if (!selectedSeasonValid) return;
    const urls = bulkSources.split(/\r?\n/).map((value) => value.trim()).filter(Boolean);
    if (!urls.length) return setMessage("Pega al menos una URL, una por línea.");
    setBulkBusy(true);
    setMessage(`Preparando ${urls.length} episodios…`);
    let createdCount = 0;
    let failedCount = 0;
    let invalidCount = 0;
    let queuedCount = 0;
    let validationFailedCount = 0;
    const failures: string[] = [];
    try {
      for (let start = 0; start < urls.length; start += 3) {
        const batch = urls.slice(start, start + 3);
        const results = await Promise.allSettled(batch.map(async (url, offset) => {
          const playback = emulatorSourceUrl(url);
          const inferred = episodeFromURL(playback, start + offset + 1);
          return saveVodDraft({
            onSaved: created => {
              createdCount++;
              setSavedValidationPending(current => [...current.filter(item => item.id !== created.id), created]);
            },
            create: () => request<AdminEpisode>(`/admin/seasons/${seasonId}/episodes`, session, {
            method: "POST",
            body: JSON.stringify({ episode_number: inferred.number, title: inferred.title, playback_url: playback, source_type: detectSourceType(playback, sourceHint), publish: false, order: inferred.number }),
          }), validate: created => request<SourceValidationResult>(`/admin/episodes/${created.id}/validate-source`, session, { method: "POST" }) });
        }));
        failedCount += results.filter((result) => result.status === "rejected").length;
        results.forEach((result, offset) => {
          if (result.status !== "fulfilled") { failures.push(`Línea ${start + offset + 1}: no se pudo guardar`); return; }
          if (!result.value.validation) {
            validationFailedCount++;
            const saved = result.value.created;
            setSavedValidationPending(current => [...current.filter(item => item.id !== saved.id), saved]);
            failures.push(`Episodio ${saved.episode_number} (${saved.id}): guardado; no se pudo confirmar la programación. Usa Reintentar validación`);
            return;
          }
          setSavedValidationPending(current => current.filter(item => item.id !== result.value.created.id));
          if (result.value.validation.status === "INVALID") failures.push(`Episodio ${result.value.created.episode_number}: ${preparationMessage(result.value.validation) || safePreparationError(result.value.validation.code)}`);
          if (result.value.validation.status !== "VALID" && !isPreparationPending(result.value.validation)) invalidCount++;
          if (hasQueuedPreparation(result.value.validation)) queuedCount++;
        });
        setMessage(`Procesados ${Math.min(start + batch.length, urls.length)} de ${urls.length}…`);
      }
      setBulkSources("");
      await loadEpisodes(seasonId);
      setMessage(
        `${createdCount} episodios agregados` +
          `${queuedCount ? `; ${queuedCount} enviados a preparación` : ""}` +
          `${validationFailedCount ? `; ${validationFailedCount} guardados pendientes de reintentar validación` : ""}` +
          `${invalidCount || failedCount ? `; ${invalidCount + failedCount} necesitan revisión` : ""}. ${failures.join("; ")}`,
      );
    } finally {
      setBulkBusy(false);
    }
  };
  const retrySavedEpisodeValidation = async (episode: AdminEpisode) => {
    if (readOnly || retryingSavedId || bulkBusy || episodeSaving || episode.season_id !== seasonId) return;
    setRetryingSavedId(episode.id);
    try {
      const validation = await request<SourceValidationResult>(`/admin/episodes/${episode.id}/validate-source`, session, { method: "POST" });
      setSavedValidationPending(current => current.filter(item => item.id !== episode.id));
      setPrepKick(current => ({...current, [episode.id]: (current[episode.id] || 0) + 1}));
      setMessage(sourcePreparationMessage(validation, `Episodio ${episode.episode_number} guardado y fuente lista`, sourceValidationFailureMessage(validation)));
      await loadEpisodes(seasonId);
    } catch {
      setMessage(`Episodio ${episode.episode_number} (${episode.id}) guardado; no se pudo confirmar la programación. Puedes reintentar sobre este mismo episodio.`);
    } finally { setRetryingSavedId(""); }
  };
  const detectSeasonIntros = async () => {
    if (!selectedSeasonValid) return;
    setIntroRequesting(true);
    setMessage("Solicitud recibida. Consultando el avance real del análisis…");
    try {
      await request(`/admin/seasons/${seasonId}/detect-intros`, session, {
        method: "POST",
      });
      setIntroKick((current) => current + 1);
      await loadEpisodes(seasonId);
    } catch (error) {
      setMessage(
        error instanceof Error ? error.message : "No se pudo iniciar el análisis",
      );
    } finally {
      setIntroRequesting(false);
    }
  };
  const updateEpisode = async (
    x: AdminEpisode,
    changes: Record<string, unknown>,
  ) => {
    try {
      await request(`/admin/episodes/${x.id}`, session, {
        method: "PATCH",
        body: JSON.stringify(changes),
      });
      if (typeof changes.playback_url === "string" && changes.playback_url) {
        const validation = await request<SourceValidationResult>(`/admin/episodes/${x.id}/validate-source`, session, { method: "POST" });
        if (hasQueuedPreparation(validation)) {
          setPrepKick((current) => ({ ...current, [x.id]: (current[x.id] || 0) + 1 }));
        }
        setMessage(sourcePreparationMessage(
          validation,
          "Enlace guardado y fuente validada",
          "Enlace guardado, pero la fuente no se pudo validar. Corrígelo antes de publicarlo.",
        ));
        await loadEpisodes(seasonId);
        return validation;
      }
      await loadEpisodes(seasonId);
      if (!(typeof changes.playback_url === "string" && changes.playback_url)) setMessage("Episodio actualizado.");
      return undefined;
    } catch (error) {
      setMessage(
        error instanceof Error
          ? error.message
          : "No se pudo actualizar el episodio",
      );
      throw error;
    }
  };
  const validateEpisode = async (x: AdminEpisode) => {
    setMessage(
      `Validando la fuente de ${x.title}. Puede tardar unos segundos...`,
    );
    try {
      const result = await request<SourceValidationResult>(
        `/admin/episodes/${x.id}/validate-source`,
        session,
        { method: "POST" },
      );
      await loadEpisodes(seasonId);
      if (hasQueuedPreparation(result)) {
        setPrepKick((current) => ({ ...current, [x.id]: (current[x.id] || 0) + 1 }));
      }
      setMessage(sourcePreparationMessage(result, "Fuente del episodio validada", sourceValidationFailureMessage(result)));
    } catch (e) {
      setMessage(e instanceof Error ? e.message : "No se pudo validar");
    }
  };
  const captureEpisode = async (x: AdminEpisode) => {
    setMessage("Preparando para TV… la barra aparece ahora.");
    try {
      const result = await request<PreparationResult>(`/admin/episodes/${x.id}/processing/retry`, session, {
        method: "POST",
      });
      if (hasQueuedPreparation(result)) {
        setPrepKick((current) => ({ ...current, [x.id]: (current[x.id] || 0) + 1 }));
      }
      setMessage(
        hasQueuedPreparation(result)
          ? result.queued_job_types?.includes("VOD_PREPARE") ? "Preparación del video programada. Sigue el avance debajo del episodio." : result.artwork_preserved
            ? "Portada existente conservada. Sigue los fotogramas debajo del episodio."
            : "Generando portada y fotogramas. Sigue el avance debajo del episodio."
          : "No hay procesamiento pendiente para este episodio.",
      );
    } catch (e) {
      setMessage(e instanceof Error ? e.message : "No se pudo capturar");
    }
  };
  const openPreview = async (x: AdminEpisode) => {
    try {
      const src = await request<PreviewSource>(
        `/admin/episodes/${x.id}/preview`,
        session,
        { method: "POST" },
      );
      setPreview({ item: x, source: src });
    } catch (e) {
      setMessage(
        e instanceof Error ? e.message : "Valida la fuente antes de verla",
      );
    }
  };
  const archive = async (x: { kind: string; id: string }) => {
    try {
      await request(`/admin/${x.kind}/${x.id}`, session, { method: "DELETE" });
      await loadSeries();
      await loadSeasons(seriesId);
      await loadEpisodes(seasonId);
      setMessage("Contenido archivado.");
    } catch (error) {
      setMessage(
        error instanceof Error
          ? error.message
          : "No se pudo archivar el contenido",
      );
      throw error;
    }
  };
  const remove = async (x: {
    kind: "series" | "seasons" | "episodes";
    id: string;
  }) => {
    try {
      await request(`/admin/${x.kind}/${x.id}/permanent`, session, {
        method: "DELETE",
      });
      setHardDeleting(null);
      if (x.kind === "series") {
        selectSeries("");
        await loadSeries();
      } else if (x.kind === "seasons") {
        selectSeason("");
        await loadSeasons(seriesId);
      } else {
        await loadEpisodes(seasonId);
      }
      setMessage("Contenido eliminado definitivamente.");
    } catch (error) {
      setMessage(
        error instanceof Error
          ? error.message
          : "No se pudo eliminar el contenido",
      );
    }
  };
  return (
    <section className="content-page">
      <div className="page-intro">
        <div>
          <h2>Series y episodios</h2>
          <p>
            Administra la serie, sus temporadas y cada episodio desde un solo
            lugar.
          </p>
        </div>
        <button className="button primary" onClick={() => setCreatingSeries(true)}>
          Crear serie
        </button>
      </div>
      {creatingSeries && <article className="form-panel">
        <h3>Crear serie</h3>
        <p className="form-help">Busca el nombre para cargar descripción, valoración, reparto e imágenes. Todo puede corregirse antes de guardar.</p>
        <div className="search">
          <Field label="Buscar ficha de la serie">
            <input value={seriesMetadataQuery} onChange={(event) => setSeriesMetadataQuery(event.target.value)} placeholder="Ejemplo: Dark" />
          </Field>
          <button onClick={() => void searchSeriesMetadata()}>Buscar</button>
        </div>
        {seriesMetadataResults.length > 0 && (
          <div className="metadata-search-results">
            {seriesMetadataResults.map((item) => (
              <button key={item.provider_id} className={selectedSeriesMetadata?.provider_id === item.provider_id ? "selected" : ""} onClick={() => void chooseSeriesMetadata(item)}>
                {item.poster_url ? <img src={item.poster_url} alt="" /> : <span className="result-poster">TV</span>}
                <span><strong>{item.title}</strong><small>{item.year || "Año pendiente"} · {item.provider_rating ?? "sin valoración"}</small></span>
              </button>
            ))}
          </div>
        )}
        <div className="form-grid">
          <Field label="Título">
            <input
              value={seriesTitle}
              onChange={(e) => setSeriesTitle(e.target.value)}
            />
          </Field>
          <Field label="Descripción" wide>
            <textarea
              rows={3}
              value={seriesDescription}
              onChange={(e) => setSeriesDescription(e.target.value)}
            />
          </Field>
          <Field label="Año">
            <input type="number" min="1888" value={seriesYear || ""} onChange={(event) => setSeriesYear(Number(event.target.value))} />
          </Field>
          <Field label="Clasificación por edades" hint="Si figura sin clasificar, revísala antes de publicar; no equivale al PIN 18+.">
            <select value={seriesAgeRating} onChange={(event) => setSeriesAgeRating(event.target.value)}>
              <option value="UNRATED">Sin clasificar</option>
              <option value="ATP">Todo público (ATP)</option>
              <option value="7+">7+</option>
              <option value="13+">13+</option>
              <option value="16+">16+</option>
              <option value="18+">18+</option>
            </select>
          </Field>
		  {(selectedSeriesMetadata || seriesRatingLoading || seriesRatingError) && <RatingReview candidates={selectedSeriesMetadata?.rating_candidates || []} loading={seriesRatingLoading} error={seriesRatingError || selectedSeriesMetadata?.rating_warning} selected={seriesRatingCandidate} reason={seriesRatingReason} onReasonChange={setSeriesRatingReason} onSelect={candidate => { setSeriesRatingCandidate(candidate); if (candidate?.suggested_level) setSeriesAgeRating(candidate.suggested_level); }} />}
		  {!seriesRatingCandidate && seriesAgeRating !== "UNRATED" && (!selectedSeriesMetadata || seriesAgeRating !== (selectedSeriesMetadata.age_rating || "UNRATED")) && <Field label="Motivo de clasificación editorial" wide><textarea value={seriesRatingReason} onChange={event => setSeriesRatingReason(event.target.value)} required rows={2} /></Field>}
          <Field label="Creadores / dirección">
            <input value={seriesDirector} onChange={(event) => setSeriesDirector(event.target.value)} />
          </Field>
          <Field label="Géneros" hint="Sepáralos con comas">
            <input value={seriesGenres} onChange={(event) => setSeriesGenres(event.target.value)} />
          </Field>
          <Field label="Reparto" hint="Nombres separados por comas">
            <input value={seriesCast} onChange={(event) => setSeriesCast(event.target.value)} />
          </Field>
          <Field label="Poster URL">
            <input type="url" value={seriesPoster} onChange={(event) => setSeriesPoster(event.target.value)} />
          </Field>
          <Field label="Backdrop URL">
            <input type="url" value={seriesBackdrop} onChange={(event) => setSeriesBackdrop(event.target.value)} />
          </Field>
          <TrailerEditor value={seriesTrailer} onChange={setSeriesTrailer} previewValue={seriesTrailerPreview} onPreviewChange={setSeriesTrailerPreview} candidates={selectedSeriesMetadata?.trailer_candidates || []} />
          <AdultContentField role={session.role} adult={adult} onChange={setAdult} />
        </div>
        {selectedSeriesMetadata && <div className="metadata-inline-summary"><strong>{selectedSeriesMetadata.provider_rating ?? "—"}</strong><span>valoración · {selectedSeriesMetadata.provider_vote_count?.toLocaleString() ?? "sin"} votos</span></div>}
        <button className="button primary" onClick={() => void createSeries()}>
          Crear serie
        </button>
        <button className="button secondary" onClick={() => setCreatingSeries(false)}>
          Cancelar
        </button>
      </article>}
      <div className="workspace-grid">
        <section className="workspace-panel">
          <h3>1. Elige una serie</h3><SearchToolbar search={seriesSearch} label="Buscar serie"><CatalogFilters kind="series" value={seriesFilters} onChange={setSeriesFilters}/></SearchToolbar>
          <RatingReviewBatch items={seriesSearch.data.items} onReview={setEditingSeries} canReviewAdult={session.role === "SUPER_ADMIN"} />
          {series.length === 0 && (
            <EmptyState
              title="Aún no hay series"
              copy="Crea una serie para añadir temporadas y episodios."
              action="Crear serie"
              onAction={() => setCreatingSeries(true)}
            />
          )}
          <div className="selection-list">
            {seriesSearch.data.items.map((x) => (
              <button
                className={`series-choice ${seriesId === x.id ? "selected" : ""}`}
                onClick={() => selectSeries(x.id)}
                key={x.id}
              >
                {x.poster_url ? <img src={x.poster_url} alt="" /> : <span className="series-choice-placeholder">TV</span>}
                <span><strong>{x.title}</strong><small>{x.year || "Año pendiente"} · {x.provider_rating ?? "sin valoración"}</small>{x.adult && <Status active label="Contenido adulto" />}</span>
                <Status
                  active={x.published}
                  label={x.published ? "Publicada" : "Borrador"}
                />
              </button>
            ))}
          </div>
          {seriesId && (() => {
            const selectedItem = series.find((item) => item.id === seriesId);
            if (!selectedItem) return null;
            return <div className="selected-series-summary">
              <p>{selectedItem.description || "Sin sinopsis todavía."}</p>
              <span>{selectedItem.genres?.join(" · ") || "Géneros pendientes"}</span>
              <small>{selectedItem.cast?.slice(0, 4).join(", ") || "Reparto pendiente"}</small>
            </div>;
          })()}
          {seriesId && (
            <div className="panel-actions">
              <button
                disabled={readOnly}
                onClick={() =>
                  setEditingSeries(
                    series.find((x) => x.id === seriesId) ?? null,
                  )
                }
              >
                Editar serie
              </button>
              <button
                disabled={readOnly}
                onClick={() => {
                  const x = series.find((s) => s.id === seriesId);
                  if (x) void updateSeries(x, { published: !x.published });
                }}
              >
                {series.find((x) => x.id === seriesId)?.published
                  ? "Despublicar"
                  : "Publicar serie"}
              </button>
              <button
                className="danger-action"
                disabled={readOnly}
                onClick={() => {
                  const x = series.find((s) => s.id === seriesId);
                  if (x)
                    setDeleting({ kind: "series", id: x.id, title: x.title });
                }}
              >
                Archivar
              </button>
              {session.role === "SUPER_ADMIN" && (
                <button
                  className="danger-action"
                  onClick={() => {
                    const x = series.find((s) => s.id === seriesId);
                    if (x)
                      setHardDeleting({ kind: "series", id: x.id, title: x.title });
                  }}
                >
                  Eliminar
                </button>
              )}
            </div>
          )}
          {readOnly && <p className="form-help">Solo Super Admin puede modificar contenido adulto.</p>}
        </section>
        <section className="workspace-panel">
          <h3>2. Temporadas</h3><SearchToolbar search={seasonsSearch} label="Buscar temporada"/>
          <div className="inline-create">
            <Field label="Número">
              <input
                type="number"
                min="0"
                value={seasonNumber}
                onChange={(e) => setSeasonNumber(Number(e.target.value))}
              />
            </Field>
            <button
              className="button secondary"
              disabled={readOnly || !seriesId}
              onClick={() => void createSeason()}
            >
              Añadir temporada
            </button>
          </div>
          <div className="selection-list">
            {seasonsSearch.data.items.map((x) => (
              <button
                className={seasonId === x.id ? "selected" : ""}
                onClick={() => selectSeason(x.id)}
                key={x.id}
              >
                <span>{x.title || `Temporada ${x.season_number}`}</span>
                <small>{seasonId===x.id?episodesSearch.data.total_matching:"—"} episodios</small>
              </button>
            ))}
          </div>
          {seasonId && (
            <div className="panel-actions">
              <button
                disabled={readOnly}
                onClick={() =>
                  setEditingSeason(
                    seasons.find((season) => season.id === seasonId) ?? null,
                  )
                }
              >
                Editar temporada
              </button>
              <button disabled={readOnly || introActive || introRequesting} onClick={() => void detectSeasonIntros()}>
                {introRequesting ? "Iniciando análisis…" : introActive ? "Analizando intros…" : "Detectar intros automáticamente"}
              </button>
              <button
                className="danger-action"
                disabled={readOnly}
                onClick={() => {
                  const x = seasons.find((s) => s.id === seasonId);
                  if (x)
                    setDeleting({
                      kind: "seasons",
                      id: x.id,
                      title: x.title || `Temporada ${x.season_number}`,
                    });
                }}
              >
                Archivar temporada
              </button>
              {session.role === "SUPER_ADMIN" && (
                <button
                  className="danger-action"
                  onClick={() => {
                    const x = seasons.find((s) => s.id === seasonId);
                    if (x)
                      setHardDeleting({
                        kind: "seasons",
                        id: x.id,
                        title: x.title || `Temporada ${x.season_number}`,
                      });
                  }}
                >
                  Eliminar temporada
                </button>
              )}
            </div>
          )}
          {seasonId && <div className="form-grid">
            <label>Título del episodio<input value={episodeTitle} onChange={event => setEpisodeTitle(event.target.value)} /></label>
            <label>Número<input type="number" min="1" value={episodeNumber} onChange={event => setEpisodeNumber(Number(event.target.value))} /></label>
            <label>URL del video<input type="url" value={source} onChange={event => setSource(event.target.value)} /></label>
            <VodSourceType value={sourceHint} onChange={setSourceHint} />
            <button disabled={readOnly || episodeSaving} onClick={() => void createEpisode()}>{episodeSaving ? "Guardando…" : "Guardar episodio y preparar"}</button>
            <label>Añadir lote: una URL por línea<textarea value={bulkSources} onChange={event => setBulkSources(event.target.value)} /></label>
            <button disabled={readOnly || bulkBusy} onClick={() => void createEpisodesBulk()}>{bulkBusy ? "Programando…" : "Guardar lote y preparar"}</button>
          </div>}
          {savedValidationPending.some(episode => episode.season_id === seasonId) && <div role="status"><p>Episodios guardados pendientes de programar:</p>{savedValidationPending.filter(episode => episode.season_id === seasonId).map(episode => <div key={episode.id}><span>Episodio {episode.episode_number} · {episode.id}</span><button disabled={readOnly || !!retryingSavedId || bulkBusy || episodeSaving} onClick={() => void retrySavedEpisodeValidation(episode)}>Reintentar validación del episodio {episode.episode_number}</button></div>)}</div>}
          {seasonId && (
            <IntroDetectionStatus
              session={session}
              seasonId={seasonId}
              kick={introKick}
              onFinished={() => void loadEpisodes(seasonId)}
              onActiveChange={setIntroActive}
            />
          )}
        </section>
      </div>
      {seasonId && (
        <div className="content-list">
        <SearchToolbar search={episodesSearch} label="Buscar episodio por título o número"/>
          {episodes.map((x) => (
              <article className="content-row" key={x.id}>
                <div className="episode-still">
                  {x.thumbnail_url || x.artwork_url ? (
                    <img src={x.thumbnail_url || x.artwork_url} alt="" />
                  ) : (
                    <div className="episode-still-placeholder" />
                  )}
                  <strong>{x.episode_number}. {x.title}</strong>
                </div>
                <div className="row-main">
                  <strong>
                    {x.episode_number}. {x.title}
                  </strong>
                  <span>
                    Intro: {x.intro_start_seconds}s a {x.intro_end_seconds}s ·
                    Créditos: {visibleCreditsStart(x)}
                  </span>
                  <span>
                    {introDetectionLabel(x)}
                    {x.intro_detection_confidence !== undefined
                      ? ` · ${Math.round(x.intro_detection_confidence * 100)}% confianza`
                      : ""}
                    {x.intro_detection_status === "REVIEW" &&
                    x.intro_suggested_start_seconds !== undefined
                      ? ` · sugerencia ${x.intro_suggested_start_seconds}s–${x.intro_suggested_end_seconds}s`
                      : ""}
                  </span>
                  <span>
                    {creditsDetectionLabel(x)}
                    {x.credits_detection_confidence !== undefined
                      ? ` · ${Math.round(x.credits_detection_confidence * 100)}% confianza`
                      : ""}
                    {x.credits_detection_status === "REVIEW" &&
                    x.credits_suggested_start_seconds !== undefined
                      ? ` · sugerencia desde ${x.credits_suggested_start_seconds}s`
                      : ""}
                  </span>
			  {detectionEvidenceLabel(x, "INTRO") && <span>Intro V4: {detectionEvidenceLabel(x, "INTRO")}</span>}
			  {detectionEvidenceLabel(x, "CREDITS") && <span>Créditos V4: {detectionEvidenceLabel(x, "CREDITS")}</span>}
			  {detectionEvidenceLabel(x, "POST_CREDITS") && <span>Post-créditos V4: {detectionEvidenceLabel(x, "POST_CREDITS")}</span>}
                  <div className="status-line">
                    <Status
                      active={x.published}
                      label={x.published ? "Publicado" : "Borrador"}
                    />
                    <Status active={x.source_status === "VALID"} label={sourceStatusLabel(x.source_status)} />
                  </div>
                  <ProcessingStatus readOnly={readOnly} session={session} entityType="episodes" entityId={x.id} sourceStatus={x.source_status} onReady={() => void loadEpisodes(seasonId)} onMessage={setMessage} kick={prepKick[x.id] || 0} />
				  <MarkerAnalysisStatus readOnly={readOnly} session={session} entityType="episodes" entityId={x.id} kick={prepKick[x.id] || 0} />
                </div>
                <div className="row-actions">
                  <button disabled={readOnly} onClick={() => setEditingEpisode(x)}>Editar</button>
                  <button onClick={() => void openPreview(x)}>
                    Vista previa
                  </button>
                  <button disabled={readOnly} onClick={() => void validateEpisode(x)}>
                    Validar fuente
                  </button>
                  <button disabled={readOnly} onClick={() => void captureEpisode(x)}>
                    Preparar para TV
                  </button>
                  <button
                    className="primary-action"
                    disabled={readOnly || (!x.published && x.source_status !== "VALID")}
                    title={!x.published && x.source_status !== "VALID" ? "Espera a que la fuente esté lista antes de publicar" : undefined}
                    onClick={() =>
                      void updateEpisode(x, { published: !x.published })
                    }
                  >
                    {x.published ? "Despublicar" : "Publicar"}
                  </button>
                  <button
                    className="danger-action"
                    disabled={readOnly}
                    onClick={() =>
                      setDeleting({
                        kind: "episodes",
                        id: x.id,
                        title: x.title,
                      })
                    }
                  >
                    Archivar
                  </button>
                  {session.role === "SUPER_ADMIN" && (
                    <button
                      className="danger-action"
                      onClick={() =>
                        setHardDeleting({
                          kind: "episodes",
                          id: x.id,
                          title: x.title,
                        })
                      }
                    >
                      Eliminar
                    </button>
                  )}
                </div>
              </article>
            ))}
          </div>
      )}
      {editingSeries && (
        <SeriesEditDialog
          item={editingSeries}
          session={session}
          role={session.role}
          onClose={() => setEditingSeries(null)}
          onSave={async (changes) => {
            await updateSeries(editingSeries, changes);
            setEditingSeries(null);
          }}
        />
      )}
      {editingSeason && (
        <SeasonEditDialog
          item={editingSeason}
          session={session}
          episodes={episodes}
          onClose={() => setEditingSeason(null)}
          onSave={async (changes) => {
            await updateSeason(editingSeason, changes);
            setEditingSeason(null);
          }}
          onEpisodeSave={async (episode, changes) => {
            return updateEpisode(episode, changes);
          }}
          onMessage={setMessage}
          onEditEpisode={setEditingEpisode}
        />
      )}
      {editingEpisode && (
        <EpisodeEditDialog
          item={editingEpisode}
          onClose={() => setEditingEpisode(null)}
          onSave={async (changes) => {
            await updateEpisode(editingEpisode, changes);
            setEditingEpisode(null);
          }}
        />
      )}
      {preview && (
        <PreviewDialog
          title={preview.item.title}
          source={preview.source}
          onClose={() => setPreview(null)}
        />
      )}{" "}
      {deleting && (
        <ConfirmDialog
          title={`Archivar ${deleting.title}`}
          message="El contenido dejará de aparecer en el Admin y en las aplicaciones TV."
          onClose={() => setDeleting(null)}
          onConfirm={() => archive(deleting)}
        />
      )}
      {hardDeleting && (
        <ConfirmDialog
          title={`Eliminar ${hardDeleting.title}`}
          message="Esta acción es definitiva. También se eliminarán episodios, fuentes y progreso relacionados cuando corresponda."
          confirmLabel="Eliminar definitivamente"
          onClose={() => setHardDeleting(null)}
          onConfirm={() => remove(hardDeleting)}
        />
      )}
    </section>
  );
}
function SeasonEditDialog({
  item,
  session,
  episodes: initialEpisodes,
  onSave,
  onEpisodeSave,
  onMessage,
  onEditEpisode,
  onClose,
}: {
  item: AdminSeason;
  session: Session;
  episodes: AdminEpisode[];
  onSave: (x: Record<string, unknown>) => Promise<void>;
  onEpisodeSave: (episode: AdminEpisode, changes: Record<string, unknown>) => Promise<SourceValidationResult | undefined>;
  onMessage: (msg: string) => void;
  onEditEpisode: (episode: AdminEpisode) => void;
  onClose: () => void;
}) {
  const dialog = useRef<HTMLDialogElement>(null),
    [number, setNumber] = useState(item.season_number),
    [title, setTitle] = useState(item.title),
    [order, setOrder] = useState(item.order),
    [episodes, setEpisodes] = useState(() => orderEpisodes(initialEpisodes)),
    [newEpisodeNumber, setNewEpisodeNumber] = useState(() => Math.max(0, ...initialEpisodes.map((episode) => episode.episode_number)) + 1 || 1),
    [newEpisodeTitle, setNewEpisodeTitle] = useState(""),
    [newEpisodeUrl, setNewEpisodeUrl] = useState(""),
    [sourceHint, setSourceHint] = useState("MP4"),
    [prepKick, setPrepKick] = useState<Record<string, number>>({});
  const episodeSearch=useAdminSearch<AdminEpisode>("episodes",session,{season_id:item.id});
  useEffect(()=>{if(!episodeSearch.loading)setEpisodes(orderEpisodes(episodeSearch.data.items))},[episodeSearch.data,episodeSearch.loading]);
  useEffect(() => {
    dialog.current?.showModal();
    return () => dialog.current?.close();
  }, []);
  const addEpisodeInDialog = async () => {
    const playback = newEpisodeUrl.trim() ? emulatorSourceUrl(newEpisodeUrl) : "";
    let existing: AdminEpisode | undefined;
    try { existing=(await searchAdmin<AdminEpisode>("episodes",{season_id:item.id,episode_number:newEpisodeNumber,limit:1},session)).items[0]; } catch(e) { onMessage(e instanceof Error?e.message:"No se pudo comprobar el número de episodio"); return; }
    if (existing) {
      if (!playback) {
        onMessage("Ese número ya existe. Pega el enlace de video para rellenarlo.");
        return;
      }
      try {
        const validation = await onEpisodeSave(existing, {
          playback_url: playback,
          source_type: detectSourceType(playback, sourceHint),
        });
        if (hasQueuedPreparation(validation)) {
          setPrepKick((current) => ({ ...current, [existing.id]: (current[existing.id] || 0) + 1 }));
        }
        setNewEpisodeUrl("");
      } catch (e) {
        onMessage(e instanceof Error ? e.message : "No se pudo guardar el enlace");
      }
      return;
    }
    if (!newEpisodeTitle.trim()) return;
    try {
      const { created, validation } = await saveVodDraft({
        onSaved: () => {
          setNewEpisodeTitle("");
          setNewEpisodeUrl("");
          setNewEpisodeNumber(newEpisodeNumber + 1);
          episodeSearch.reload();
        },
        create: () => request<AdminEpisode>(`/admin/seasons/${item.id}/episodes`, session, {
        method: "POST",
        body: JSON.stringify({
          episode_number: newEpisodeNumber,
          title: newEpisodeTitle,
          playback_url: playback,
          source_type: playback ? (detectSourceType(playback, sourceHint)) : "",
          publish: false,
        }),
        }),
        validate: created => playback
          ? request<SourceValidationResult>(`/admin/episodes/${created.id}/validate-source`, session, { method: "POST" })
          : Promise.resolve<SourceValidationResult>({status: "MISSING"}),
      });
      if (hasQueuedPreparation(validation)) setPrepKick(current => ({...current, [created.id]: (current[created.id] || 0) + 1}));
      onMessage(
        playback && validation
          ? sourcePreparationMessage(
              validation,
              "Episodio añadido y fuente validada",
              "Episodio añadido, pero la fuente no se pudo validar. Corrige el enlace antes de publicarlo.",
            )
          : playback ? `Episodio ${created.episode_number} (${created.id}) guardado; no se pudo confirmar la programación. Usa Validar fuente en su fila.` : "Episodio añadido sin enlace.",
      );
    } catch (e) {
      onMessage(e instanceof Error ? e.message : "No se pudo añadir el episodio");
    }
  };
  const validateSavedEpisode = async (episode: AdminEpisode) => {
    try {
      const validation = await request<SourceValidationResult>(`/admin/episodes/${episode.id}/validate-source`, session, {method: "POST"});
      setPrepKick(current => ({...current, [episode.id]: (current[episode.id] || 0) + 1}));
      onMessage(sourcePreparationMessage(validation, "Fuente validada", sourceValidationFailureMessage(validation)));
      episodeSearch.reload();
    } catch {
      onMessage(`Episodio ${episode.episode_number} (${episode.id}) guardado; no se pudo confirmar la programación. Reintenta Validar fuente.`);
    }
  };
  const saveEpisodeNumber = async (episode: AdminEpisode, value: number) => {
    if (!Number.isFinite(value) || value < 0 || value === episode.episode_number) return;
    await onEpisodeSave(episode, { episode_number: value, order: value });
    setEpisodes((current) => orderEpisodes(
      current.map((item) => (item.id === episode.id ? { ...item, episode_number: value, order: value } : item)),
    ));
  };
  return (
    <dialog ref={dialog} className="modal" onClose={onClose} style={{maxWidth:"960px", width:"94%"}}>
      <div className="modal-head">
        <h2>Editar Temporada {item.season_number}</h2>
        <button className="icon-action" onClick={onClose}>
          Cerrar
        </button>
      </div>
      <div className="form-grid" style={{marginBottom:24}}>
        <Field label="Número">
          <input
            type="number"
            min="0"
            value={number}
            onChange={(event) => setNumber(Number(event.target.value))}
          />
        </Field>
        <Field label="Orden">
          <input
            type="number"
            min="0"
            value={order}
            onChange={(event) => setOrder(Number(event.target.value))}
          />
        </Field>
        <Field label="Título" wide>
          <input
            value={title}
            onChange={(event) => setTitle(event.target.value)}
          />
        </Field>
      </div>
      <h3>Episodios de esta temporada ({episodeSearch.data.total_matching})</h3><SearchToolbar search={episodeSearch} label="Buscar episodio"/>
      <table style={{width:"100%", borderCollapse:"collapse", marginBottom:24}}>
        <thead>
          <tr style={{background:"var(--night-900)"}}>
            <th style={{textAlign:"left",padding:"10px 8px"}}>Nº</th>
            <th style={{textAlign:"left",padding:"10px 8px"}}>Título</th>
            <th style={{textAlign:"left",padding:"10px 8px"}}>Enlace</th>
            <th style={{textAlign:"left",padding:"10px 8px"}}>Intro</th>
            <th style={{textAlign:"left",padding:"10px 8px"}}>Créditos</th>
            <th></th>
          </tr>
        </thead>
        <tbody>
          {episodes.map(ep => (
            <tr key={ep.id} style={{borderTop:"1px solid var(--border)"}}>
              <td style={{padding:"10px 8px"}}>
                <input
                  type="number"
                  min="0"
                  value={ep.episode_number}
                  onChange={(event) => {
                    const value = Number(event.target.value);
                    setEpisodes((current) => current.map((item) => item.id === ep.id ? { ...item, episode_number: value } : item));
                  }}
                  onBlur={(event) => void saveEpisodeNumber(ep, Number(event.target.value))}
                  style={{width:64}}
                />
              </td>
              <td style={{padding:"10px 8px"}}>
                <div className="episode-still">
                  {ep.thumbnail_url || ep.artwork_url ? (
                    <img src={ep.thumbnail_url || ep.artwork_url} alt="" />
                  ) : (
                    <div className="episode-still-placeholder" />
                  )}
                  <strong>{ep.title}</strong>
                </div>
                <ProcessingStatus session={session} entityType="episodes" entityId={ep.id} sourceStatus={ep.source_status} onReady={() => episodeSearch.reload()} onMessage={onMessage} kick={prepKick[ep.id] || 0} />
              </td>
              <td style={{padding:"10px 8px",fontSize:"13px",color:"var(--muted)"}}>{ep.source_status === "MISSING" ? "Sin enlace" : "Enlace configurado (protegido)"}</td>
              <td style={{padding:"10px 8px",fontSize:"13px"}}>{ep.intro_start_seconds || 0}s – {ep.intro_end_seconds || 0}s</td>
              <td style={{padding:"10px 8px",fontSize:"13px"}}>{ep.credits_start_seconds || "pendiente"}</td>
              <td style={{padding:"10px 8px"}}>
                <button disabled={ep.source_status === "MISSING"} onClick={() => void validateSavedEpisode(ep)} className="button secondary">Validar fuente</button>
                <button onClick={() => onEditEpisode(ep)} className="button secondary" style={{fontSize:"12px",padding:"6px 12px"}}>Editar</button>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
      <h4>Añadir episodio a esta temporada</h4>
      <div className="form-grid" style={{marginBottom:16}}>
        <Field label="Número">
          <input type="number" value={newEpisodeNumber} onChange={e => setNewEpisodeNumber(Number(e.target.value))} />
        </Field>
        <Field label="Título">
          <input value={newEpisodeTitle} onChange={e => setNewEpisodeTitle(e.target.value)} placeholder="Episodio 1" />
        </Field>
        <Field label="URL de video (opcional)" wide>
          <input type="url" value={newEpisodeUrl} onChange={e => setNewEpisodeUrl(e.target.value)} placeholder="https://...m3u8" />
          <VodSourceType value={sourceHint} onChange={setSourceHint} />
        </Field>
      </div>
      <button className="button primary" onClick={addEpisodeInDialog}>Añadir episodio</button>
      <div className="modal-actions" style={{marginTop:32}}>
        <button className="button secondary" onClick={onClose}>
          Cancelar
        </button>
        <button
          className="button primary"
          onClick={() => void onSave({ season_number: number, title, order })}
        >
          Guardar temporada
        </button>
      </div>
    </dialog>
  );
}
function SeriesEditDialog({
  item,
  session,
  role,
  onSave,
  onClose,
}: {
  item: AdminSeries;
  session: Session;
  role: string;
  onSave: (x: Record<string, unknown>) => Promise<void>;
  onClose: () => void;
}) {
  const dialog = useRef<HTMLDialogElement>(null),
    [title, setTitle] = useState(item.title),
    [description, setDescription] = useState(item.description),
    [year, setYear] = useState(item.year),
    [age, setAge] = useState(item.age_rating),
	[ratingCandidates, setRatingCandidates] = useState<RatingCandidate[]>([]),
	[ratingCandidate, setRatingCandidate] = useState<RatingCandidate | null>(null),
	[ratingReason, setRatingReason] = useState(""),
	[ratingLoading, setRatingLoading] = useState(false),
	[ratingError, setRatingError] = useState(""),
    [adult, setAdult] = useState(item.adult),
    [poster, setPoster] = useState(item.poster_url ?? ""),
    [backdrop, setBackdrop] = useState(item.backdrop_url ?? ""),
    [trailer, setTrailer] = useState(item.trailer_url ?? ""),
    [trailerPreview, setTrailerPreview] = useState(item.trailer_preview_url ?? ""),
    [trailerCandidates, setTrailerCandidates] = useState<TrailerCandidate[]>([]);
  const readOnly = role !== "SUPER_ADMIN" && item.adult;
  useEffect(() => {
    dialog.current?.showModal();
    return () => dialog.current?.close();
  }, []);
	const refreshRatings = async () => {
	  if (!item.metadata_provider_id) return;
	  setRatingLoading(true); setRatingError(""); setRatingCandidate(null);
	  try {
	    const detail = await request<MetadataSeries>(`/admin/metadata/series/${encodeURIComponent(item.metadata_provider_id)}`, session);
	    setRatingCandidates(detail.rating_candidates || []); setTrailerCandidates(detail.trailer_candidates || []); setRatingError(detail.rating_warning || "");
	  } catch (error) { setRatingError(error instanceof Error ? error.message : "No se pudo consultar el proveedor"); }
	  finally { setRatingLoading(false); }
	};
  return (
    <dialog ref={dialog} className="modal edit-modal">
      <div className="modal-head">
        <h2>Editar serie</h2>
        <button className="icon-action" onClick={onClose}>
          Cerrar
        </button>
      </div>
      <div className="form-grid">
        <Field label="Título">
          <input value={title} onChange={(e) => setTitle(e.target.value)} />
        </Field>
        <Field label="Año">
          <input
            type="number"
            value={year || ""}
            onChange={(e) => setYear(Number(e.target.value))}
          />
        </Field>
        <Field label="Clasificación por edades" hint="18+ indica la edad recomendada; la casilla de contenido adulto controla el PIN.">
          <AgeRatingSelect value={age} onChange={setAge} />
        </Field>
        <AdultContentField role={role} adult={adult} onChange={setAdult} />
        <Field label="Descripción" wide>
          <textarea
            rows={4}
            value={description}
            onChange={(e) => setDescription(e.target.value)}
          />
        </Field>
        <Field label="Poster URL" wide>
          <input value={poster} onChange={(e) => setPoster(e.target.value)} />
        </Field>
        <Field label="Backdrop URL" wide>
          <input
            value={backdrop}
            onChange={(e) => setBackdrop(e.target.value)}
          />
        </Field>
        <Field label="Tráiler" wide><TrailerEditor value={trailer} onChange={setTrailer} previewValue={trailerPreview} onPreviewChange={setTrailerPreview} candidates={trailerCandidates} /></Field>
      </div>
	  {item.rating_conflict && <p role="alert">Revisión reabierta: la evidencia del proveedor cambió. La edad publicada se conserva. Confirma una decisión con motivo para cerrar el conflicto.</p>}
	  {item.rating_review && <p className="form-help">Clasificación vigente: {item.rating_review.country || "sin país"} · {item.rating_review.raw_rating || "decisión editorial"} · {item.rating_review.reviewed_by || "proveedor"}. Se conserva al editar otros campos.</p>}
	  {item.metadata_provider_id && <button type="button" className="button secondary" disabled={ratingLoading || readOnly} onClick={() => void refreshRatings()}>Reconsultar certificaciones</button>}
	  {(ratingLoading || ratingError || ratingCandidates.length > 0) && <RatingReview currentAge={item.age_rating} candidates={ratingCandidates} loading={ratingLoading} error={ratingError} selected={ratingCandidate} reason={ratingReason} onReasonChange={setRatingReason} onSelect={candidate => { setRatingCandidate(candidate); if (candidate?.suggested_level) setAge(candidate.suggested_level); }} />}
	  {!ratingCandidate && (age !== item.age_rating || item.age_rating_source === "UNVERIFIED" || item.rating_conflict) && age !== "UNRATED" && <label>Motivo de clasificación editorial<textarea value={ratingReason} onChange={event => setRatingReason(event.target.value)} required rows={2} /></label>}
      <div className="modal-actions">
        <button className="button secondary" onClick={onClose}>
          Cancelar
        </button>
        <button
          className="button primary"
          disabled={readOnly}
          onClick={() => {
            if (trailer && !parseTrailerLink(trailer)) { setRatingError("Enlace de tráiler inválido."); return; }
			if (trailerPreview && !parsePreviewClip(trailerPreview)) { setRatingError("El clip para miniatura debe ser MP4 o HLS directo por HTTPS."); return; }
			if ((ratingCandidate || (age !== item.age_rating && age !== "UNRATED")) && (!ratingReason.trim() || age === "UNRATED")) { setRatingError("Elige una edad y escribe el motivo editorial."); return; }
			void onSave({
              title,
              description,
              year,
			  ...(age !== item.age_rating || ratingCandidate || ratingReason.trim() ? {age_rating: age} : {}),
			  ...(ratingCandidate ? {rating_candidate:ratingCandidate} : {}),
			  ...(ratingCandidate || age !== item.age_rating || ratingReason.trim() ? {rating_review_reason:ratingReason.trim()} : {}),
              ...(role === "SUPER_ADMIN" ? { adult } : {}),
              poster_url: poster,
              backdrop_url: backdrop,
              trailer_url: trailer,
              trailer_preview_url: trailerPreview,
            });
		  }}
        >
          Guardar cambios
        </button>
      </div>
    </dialog>
  );
}
function EpisodeEditDialog({
  item,
  onSave,
  onClose,
}: {
  item: AdminEpisode;
  onSave: (x: Record<string, unknown>) => Promise<void>;
  onClose: () => void;
}) {
  const dialog = useRef<HTMLDialogElement>(null),
    [number, setNumber] = useState(item.episode_number),
    [title, setTitle] = useState(item.title),
    [description, setDescription] = useState(item.description),
    [introStart, setIntroStart] = useState(item.intro_start_seconds),
    [introEnd, setIntroEnd] = useState(item.intro_end_seconds),
    [credits, setCredits] = useState(item.credits_start_seconds),
    [source, setSource] = useState(""),
    [sourceHint, setSourceHint] = useState("MP4");
  useEffect(() => {
    dialog.current?.showModal();
    return () => dialog.current?.close();
  }, []);
  const save = () => {
    const changes: Record<string, unknown> = {
      episode_number: number,
      order: number,
      title,
      description,
      intro_start_seconds: introStart,
      intro_end_seconds: introEnd,
      credits_start_seconds: credits,
    };
    if (source) {
      changes.playback_url = emulatorSourceUrl(source);
      changes.source_type = detectSourceType(source, sourceHint);
    }
    return onSave(changes);
  };
  const canApplyIntroSuggestion =
    item.intro_detection_status === "REVIEW" &&
    item.intro_suggested_start_seconds !== undefined &&
    item.intro_suggested_end_seconds !== undefined &&
    item.intro_suggested_end_seconds > item.intro_suggested_start_seconds;
  const canApplyCreditsSuggestion =
    item.credits_detection_status === "REVIEW" &&
    item.credits_suggested_start_seconds !== undefined &&
    item.credits_suggested_start_seconds > 0;
  return (
    <dialog ref={dialog} className="modal edit-modal">
      <div className="modal-head">
        <h2>Editar episodio</h2>
        <button className="icon-action" onClick={onClose}>
          Cerrar
        </button>
      </div>
      <div className="form-grid">
        <Field label="Número">
          <input type="number" min="0" value={number} onChange={(e) => setNumber(Number(e.target.value))} />
        </Field>
        <Field label="Título" wide>
          <input value={title} onChange={(e) => setTitle(e.target.value)} />
        </Field>
        <Field label="Descripción" wide>
          <textarea
            rows={3}
            value={description}
            onChange={(e) => setDescription(e.target.value)}
          />
        </Field>
        <Field label="Inicio de intro">
          <input
            type="number"
            value={introStart}
            onChange={(e) => setIntroStart(Number(e.target.value))}
          />
        </Field>
        <Field label="Fin de intro">
          <input
            type="number"
            value={introEnd}
            onChange={(e) => setIntroEnd(Number(e.target.value))}
          />
        </Field>
        <Field label="Inicio de créditos">
          <input
            type="number"
            value={credits}
            onChange={(e) => setCredits(Number(e.target.value))}
          />
        </Field>
        <Field label={item.source_status === "MISSING" ? "URL de video" : "Reemplazar fuente (opcional)"} wide>
          <input
            type="url"
            value={source}
            onChange={(e) => setSource(e.target.value)}
            placeholder="https://...m3u8 o .mp4"
          />
        </Field>
        <VodSourceType value={sourceHint} onChange={setSourceHint} />
      </div>
      {(canApplyIntroSuggestion || canApplyCreditsSuggestion) && (
        <div className="detection-suggestion" role="status">
          <strong>Resultados sugeridos — requieren tu confirmación</strong>
          {canApplyIntroSuggestion && (
            <div>
              <span>Intro: {item.intro_suggested_start_seconds}s a {item.intro_suggested_end_seconds}s.</span>
              <button
                type="button"
                onClick={() => {
                  setIntroStart(item.intro_suggested_start_seconds!);
                  setIntroEnd(item.intro_suggested_end_seconds!);
                }}
              >
                Usar sugerencia de intro
              </button>
            </div>
          )}
          {canApplyCreditsSuggestion && (
            <div>
              <span>Créditos desde {item.credits_suggested_start_seconds}s.</span>
              <button type="button" onClick={() => setCredits(item.credits_suggested_start_seconds!)}>
                Usar sugerencia de créditos
              </button>
            </div>
          )}
        </div>
      )}
      <div className="modal-actions">
        <button className="button secondary" onClick={onClose}>
          Cancelar
        </button>
        <button className="button primary" onClick={() => void save()}>
          Guardar cambios
        </button>
      </div>
    </dialog>
  );
}

type FeaturedItem = {
  id: string;
  title: string;
  kind: "movies" | "series" | "channels";
  featured: boolean;
  priority: number;
  published: boolean;
  adult: boolean;
};
function Featured({ session }: { session: Session }) {
  const [filters,setFilters]=useSearchFilters(session,"featured",{published:"true"});
  const search=useAdminSearch<FeaturedItem>("content",session,filters,"featured");
  const items=search.data.items;
  const
    [message, setMessage] = useActionMessage("featured"),
    [priorities, setPriorities] = useState<Record<string, number>>({});
  const load = async () => { search.reload(); };
  useEffect(()=>{setPriorities(Object.fromEntries(search.data.items.map(x=>[`${x.kind}-${x.id}`,x.priority])))},[search.data]);
  const update = async (
    x: FeaturedItem,
    changes: { featured?: boolean; priority?: number },
  ) => {
    try {
      await request(`/admin/${x.kind}/${x.id}`, session, {
        method: "PATCH",
        body: JSON.stringify(changes),
      });
      await load();
      setMessage("Orden del Home actualizado.");
    } catch (e) {
      setMessage(e instanceof Error ? e.message : "No se pudo actualizar");
    }
  };
  return (
    <section className="content-page"><SearchToolbar search={search} label="Buscar contenido destacado"><label>Destacado<select value={String(filters.featured??"")} onChange={e=>setFilters({...filters,featured:e.target.value})}><option value="">Todos los publicados</option><option value="true">Destacados</option><option value="false">Sin destacar</option></select></label></SearchToolbar>
      <div className="page-intro">
        <div>
          <h2>Contenido destacado</h2>
          <p>
            Elige qué contenido tendrá mayor visibilidad en las aplicaciones TV.
          </p>
        </div>
      </div>
      <div className="content-list">
        {items.map((x) => {
          const key = `${x.kind}-${x.id}`;
          const readOnly = session.role !== "SUPER_ADMIN" && x.adult;
          return (
            <article className="content-row compact" key={key}>
              <div className="row-main">
                <strong>{x.title}</strong>
                <span>
                  {x.kind === "movies"
                    ? "Película"
                    : x.kind === "series"
                      ? "Serie"
                      : "Canal"}
                </span>
                {x.adult && <Status active label="Contenido adulto" />}
                {readOnly && <small>Solo Super Admin puede modificar contenido adulto.</small>}
              </div>
              <div className="row-actions">
                <Status
                  active={x.featured}
                  label={x.featured ? "Destacado" : "Normal"}
                />
                <label className="priority-field">
                  Orden<span className="sr-only"> de {x.title}</span>
                  <input
                    type="number"
                    min="0"
                    disabled={readOnly}
                    value={priorities[key] ?? 0}
                    onChange={(e) =>
                      setPriorities((current) => ({
                        ...current,
                        [key]: Number(e.target.value),
                      }))
                    }
                  />
                </label>
                <button
                  disabled={readOnly}
                  onClick={() =>
                    void update(x, { priority: priorities[key] ?? 0 })
                  }
                >
                  Guardar orden
                </button>
                <button
                  className="primary-action"
                  disabled={readOnly}
                  onClick={() => void update(x, { featured: !x.featured })}
                >
                  {x.featured ? "Quitar destacado" : "Destacar"}
                </button>
              </div>
            </article>
          );
        })}
      </div>
      {!message && items.length === 0 && (
        <EmptyState
          title="No hay contenido publicado"
          copy="Publica una película, serie o canal antes de organizar el Home."
        />
      )}
    </section>
  );
}

type AdminUser = {
  id: string;
  username: string;
  role: "SUPER_ADMIN" | "CONTENT_MANAGER" | "SUPPORT";
  active: boolean;
};
type CustomerAccount = {
  customer_ref: string; username: string; display_name: string; dni_last4: string;
  managed_by_php: boolean; created_at: string; service_status: string;
  expires_at: string | null; extra_screens: number;
  extra_screens_expires_at: string | null; profile_count: number;
};
const customerStatusLabels: Record<string, string> = {
  ACTIVE: "Activo", SUSPENDED: "Suspendido", CANCELLED: "Cancelado", EXPIRED: "Vencido",
};
function customerStatus(account: CustomerAccount) {
  return customerStatusLabels[account.service_status] ?? account.service_status;
}
function CustomerDetail({ account, onClose }: { account: CustomerAccount; onClose: () => void }) {
  const dialog = useRef<HTMLDialogElement>(null);
  useEffect(() => {
    dialog.current?.showModal();
    return () => dialog.current?.close();
  }, []);
  return <dialog ref={dialog} className="modal customer-detail" onClose={onClose} aria-labelledby="customer-detail-title">
    <div className="modal-head">
      <div>
        <p className="customer-eyebrow">Ficha de servicio</p>
        <h2 id="customer-detail-title">{account.display_name || account.username}</h2>
        <p>Referencia {account.customer_ref}</p>
      </div>
      <button type="button" className="button secondary" onClick={() => dialog.current?.close()}>Cerrar</button>
    </div>
    <dl className="customer-detail-grid">
      <div><dt>Usuario</dt><dd>{account.username}</dd></div>
      <div><dt>Estado del servicio</dt><dd>{customerStatus(account)}</dd></div>
      <div><dt>DNI</dt><dd>Termina en {account.dni_last4}</dd></div>
      <div><dt>Origen</dt><dd>{account.managed_by_php ? "Sincronizado" : "Local"}</dd></div>
      <div><dt>Vencimiento</dt><dd>{account.expires_at ? new Date(account.expires_at).toLocaleString("es-PE") : "No informado"}</dd></div>
      <div><dt>Perfiles</dt><dd>{account.profile_count}</dd></div>
      <div><dt>Pantallas adicionales</dt><dd>{account.extra_screens}</dd></div>
      <div><dt>Vencimiento de pantallas</dt><dd>{account.extra_screens_expires_at ? new Date(account.extra_screens_expires_at).toLocaleString("es-PE") : "No informado"}</dd></div>
      <div><dt>Registro en GO</dt><dd>{new Date(account.created_at).toLocaleString("es-PE")}</dd></div>
    </dl>
  </dialog>;
}
function Customers({ session }: { session: Session }) {
  const [draft, setDraft] = useState("");
  const [query, setQuery] = useState("");
  const [page, setPage] = useState(1);
  const [result, setResult] = useState<{ items: CustomerAccount[]; has_more: boolean } | null>(null);
  const [error, setError] = useState("");
  const [selected, setSelected] = useState<CustomerAccount | null>(null);
  useEffect(() => {
    let cancelled = false;
    setResult(null);
    setError("");
    void request<{ items: CustomerAccount[]; has_more: boolean }>(`/admin/customers?page=${page}&q=${encodeURIComponent(query)}`, session)
      .then(data => { if (!cancelled) setResult(data); })
      .catch(() => { if (!cancelled) setError("No se pudieron cargar las cuentas."); });
    return () => { cancelled = true; };
  }, [session, page, query]);
  return <section className="customers-page" aria-labelledby="customer-list-heading">
    <div className="customers-intro">
      <div>
        <p className="customer-eyebrow">Gestión de clientes</p>
        <h2 id="customer-list-heading">Cuentas Tecnocable GO</h2>
        <p>Consulta los servicios registrados y su estado de acceso a GO.</p>
      </div>
      <span className="customers-source-note">Contratos y facturas: sistema del proveedor</span>
    </div>
    <form className="customers-search" onSubmit={event => { event.preventDefault(); setPage(1); setQuery(draft.trim()); }} role="search">
      <label htmlFor="customer-search">Buscar cliente o servicio</label>
      <div className="customers-search-controls">
        <input id="customer-search" value={draft} maxLength={80} placeholder="Nombre, usuario o ID de servicio" onChange={event => setDraft(event.target.value)} />
        <button className="button" type="submit">Buscar</button>
      </div>
    </form>
    <div className="customers-results-heading">
      <h3>Servicios registrados</h3>
      {result && <span>Página {page} · {result.items.length} resultados</span>}
    </div>
    {error && <div className="customers-state" role="alert">No se pudieron cargar las cuentas. Vuelve a entrar en Clientes para reintentar.</div>}
    {!result && !error && <div className="customers-state" role="status">Cargando cuentas…</div>}
    {result && <>
      {result.items.length ? <div className="customers-grid">{result.items.map(item => <article className="customer-card" key={item.customer_ref}>
        <div className="customer-card-head">
          <div className="customer-card-avatar" aria-hidden="true">{(item.display_name || item.username).slice(0, 1).toUpperCase()}</div>
          <div className="customer-card-identity">
            <h4>{item.display_name || item.username}</h4>
            <span>{item.username}</span>
          </div>
          <span className={`customer-status customer-status--${item.service_status.toLowerCase()}`}>{customerStatus(item)}</span>
        </div>
        <dl className="customer-card-facts">
          <div><dt>Servicio</dt><dd>{item.customer_ref}</dd></div>
          <div><dt>Perfiles</dt><dd>{item.profile_count}</dd></div>
          <div><dt>Origen</dt><dd>{item.managed_by_php ? "Sincronizado" : "Local"}</dd></div>
        </dl>
        <button type="button" className="customer-detail-button" onClick={() => setSelected(item)} aria-label={`Ver detalle del servicio ${item.customer_ref}`}>Ver detalle <span aria-hidden="true">→</span></button>
      </article>)}</div> : <div className="customers-state">No se encontraron servicios con esa búsqueda.</div>}
      <div className="customers-pagination">
        <span>Página {page}</span>
        <div>
          <button className="button secondary" type="button" disabled={page === 1} onClick={() => setPage(page - 1)}>Anterior</button>
          <button className="button secondary" type="button" disabled={!result.has_more} onClick={() => setPage(page + 1)}>Siguiente</button>
        </div>
      </div>
    </>}
    {selected && <CustomerDetail account={selected} onClose={() => setSelected(null)} />}
  </section>;
}
function Administrators({ session }: { session: Session }) {
  const search=useAdminSearch<AdminUser>("administrators",session,{},"administrators");
  const items=search.data.items;
  const
    [username, setUsername] = useState(""),
    [password, setPassword] = useState(""),
    [role, setRole] = useState<AdminUser["role"]>("CONTENT_MANAGER"),
    [message, setMessage] = useActionMessage("administrators");
  const load = async () => { search.reload(); };
  const create = async () => {
    try {
      await request("/admin/administrators", session, {
        method: "POST",
        body: JSON.stringify({ username, password, role }),
      });
      setUsername("");
      setPassword("");
      await load();
    } catch (e) {
      setMessage(e instanceof Error ? e.message : "No se pudo crear");
    }
  };
  const update = async (
    x: AdminUser,
    changes: Partial<Pick<AdminUser, "role" | "active">>,
  ) => {
    if (changes.role === "SUPER_ADMIN" && x.role !== "SUPER_ADMIN" &&
      !window.confirm(`¿Conceder acceso total a ${x.username}?`)) return;
    if (changes.active === false &&
      !window.confirm(`¿Revocar el acceso de ${x.username}?`)) return;
    try {
      await request(`/admin/administrators/${x.id}`, session, {
        method: "PATCH",
        body: JSON.stringify(changes),
      });
      await load();
    } catch (e) {
      setMessage(e instanceof Error ? e.message : "No se pudo actualizar");
    }
  };
  return (
    <section className="movie-form">
      <article className="metadata">
        <h2>Nuevo administrador</h2>
        <p>Contenido edita el catálogo; Soporte consulta clientes; Superadministración gestiona permisos y configuración.</p>
        <div className="source">
          <label>
            Usuario
            <input
              value={username}
              onChange={(e) => setUsername(e.target.value)}
            />
          </label>
          <label>
            Contraseña temporal
            <input
              type="password"
              minLength={8}
              value={password}
              onChange={(e) => setPassword(e.target.value)}
            />
          </label>
          <label>
            Rol
            <select
              value={role}
              onChange={(e) => setRole(e.target.value as AdminUser["role"])}
            >
              <option>CONTENT_MANAGER</option>
              <option>SUPPORT</option>
              <option>SUPER_ADMIN</option>
            </select>
          </label>
        </div>
        <button onClick={create}>Crear administrador</button>
      </article>
      {message && <p className="error">{message}</p>}
      <div className="results">
        {items.map((x) => (
          <article className="metadata" key={x.id}>
            <strong>{x.username}</strong>
            <span>
              {x.role} · {x.active ? "Activo" : "Revocado"}
            </span>
            <div className="actions">
              <select
                value={x.role}
                onChange={(e) =>
                  update(x, { role: e.target.value as AdminUser["role"] })
                }
              >
                <option>SUPER_ADMIN</option>
                <option>CONTENT_MANAGER</option>
                <option>SUPPORT</option>
              </select>
              <button
                className="secondary"
                onClick={() => update(x, { active: !x.active })}
              >
                {x.active ? "Revocar" : "Activar"}
              </button>
            </div>
          </article>
        ))}
      </div>
    </section>
  );
}
function Placeholder({
  page,
  onNewMovie,
}: {
  page: string;
  onNewMovie: () => void;
}) {
  const isMovies = page === "movies";
  return (
    <section className="empty">
      <div>
        <p className="eyebrow">{title(page).toUpperCase()}</p>
        <h2>
          {isMovies
            ? "Construye la biblioteca de Tecnocable GO"
            : "Módulo todavía no disponible"}
        </h2>
        <p>
          {isMovies
            ? "Importa metadata, configura de video y publica sin exponer fuentes privadas a los clientes TV."
            : "El backend aún no expone el CRUD de esta sección. No se muestran datos simulados."}
        </p>
        {isMovies && <button onClick={onNewMovie}>Nueva película</button>}
      </div>
    </section>
  );
}

type AdTarget = { type: "GLOBAL" | "SECTION" | "CHANNEL" | "MOVIE" | "SERIES" | "SEASON" | "EPISODE"; id?: string; section?: string; series_id?: string; season_id?: string };
type AdCampaign = { active_order_count?:number; order_count?:number; id: string; name: string; asset_id: string; asset_url?: string; alt_text: string; published: boolean; placements: ("CATALOG" | "PLAYBACK")[]; targets: AdTarget[]; priority: number; maturity_level: number; height_fraction: number; starts_at?: string; ends_at?: string; timezone: string; active_days: number[]; daily_start_minute: number; daily_end_minute: number; display_seconds: number; repeat_after_seconds: number };
const emptyAd = (): Omit<AdCampaign, "id"> => ({ name: "", asset_id: "", alt_text: "", published: false, placements: ["PLAYBACK"], targets: [{ type: "GLOBAL" }], priority: 0, maturity_level: 0, height_fraction: .125, timezone: "America/Lima", active_days: [], daily_start_minute: 0, daily_end_minute: 1440, display_seconds: 10, repeat_after_seconds: 300 });

const adTargetLabels: Record<AdTarget["type"], string> = { GLOBAL: "General", SECTION: "Sección", CHANNEL: "Canal", MOVIE: "Película", SERIES: "Serie completa", SEASON: "Temporada completa", EPISODE: "Episodio específico" };
const adSections = [
  ["HOME", "Inicio"], ["MOVIES", "Películas"], ["SERIES", "Series"], ["CHANNELS", "Canales"], ["MY_LIST", "Mi lista"],
] as const;
function Advertising({ session, onCreateSale, openRequest, onOrdersClick, onMaterialSaved, onMaterialBack, onMaterialDeleted, capabilities }: { session: Session; onCreateSale:(id:string)=>void; openRequest:{id:string;version:number;step?:number;resume?:boolean;name?:string}|null; onOrdersClick:(id:string)=>void; onMaterialSaved?:(id:string)=>void; onMaterialBack?:()=>void; onMaterialDeleted?:()=>void; capabilities:Capabilities }) {
  const [filters,setFilters]=useSearchFilters(session,"campaigns");
  const search=useAdminSearch<AdCampaign>("campaigns",session,filters,"campaigns");
  const items=search.data.items.map(item=>({...item,active_days:normalizeActiveDays(item.active_days)}));
  const  [draft, setDraft] = useState(emptyAd), [editing, setEditing] = useState<AdCampaign | null>(null), [busy, setBusy] = useState(false), [message, setMessage] = useActionMessage("ad-material"), [preview, setPreview] = useState("");
  const demoEnabled=search.data.demo_enabled??false;
  const [deletingCampaign, setDeletingCampaign] = useState<AdCampaign | null>(null);
  const [policy, setPolicy] = useState<DeliveryPolicy | null>(null);
  const refreshPolicy = () => void request<DeliveryPolicy>("/admin/ads/delivery-policy", session).then(setPolicy).catch(() => setPolicy(null));
  useEffect(() => { refreshPolicy(); window.addEventListener("tcgo-ad-policy-changed",refreshPolicy); return()=>window.removeEventListener("tcgo-ad-policy-changed",refreshPolicy); }, [session]);
  const [imageDimensions, setImageDimensions] = useState<{ width: number; height: number } | null>(null);
  const [cropFile, setCropFile] = useState<File | null>(null);
  const [animatedFile, setAnimatedFile] = useState<File | null>(null);
  const [animatedInfo, setAnimatedInfo] = useState<GifBannerInfo | null>(null);
  const [animatedHeightFraction, setAnimatedHeightFraction] = useState<number | null>(null);
  const [animatedPreview, setAnimatedPreview] = useState("");
  const clearAnimatedSelection = () => { setAnimatedFile(null); setAnimatedInfo(null); setAnimatedHeightFraction(null); setAnimatedPreview(""); };
  const materialBaseline=useRef(JSON.stringify(draft));
  const [loadedRequestVersion, setLoadedRequestVersion] = useState<number | null>(null);
  useEffect(()=>{
    const guard=(event:Event)=>{
      const dirtyMaterial=JSON.stringify(draft)!==materialBaseline.current||!!cropFile||!!animatedFile;
      if(!allowDraftReplacement({pending:busy,dirty:dirtyMaterial},()=>window.confirm('Hay cambios sin guardar en esta imagen. ¿Descartar el recorte y los cambios para abrir otro material?')))event.preventDefault();
    };
    window.addEventListener('tcgo-ad-replace-material',guard);
    window.addEventListener('tcgo-ad-before-leave',guard);
    const unload=(event:BeforeUnloadEvent)=>{if(JSON.stringify(draft)!==materialBaseline.current||cropFile||animatedFile){event.preventDefault();event.returnValue=''}};
    window.addEventListener('beforeunload',unload);
    return()=>{window.removeEventListener('tcgo-ad-replace-material',guard);window.removeEventListener('tcgo-ad-before-leave',guard);window.removeEventListener('beforeunload',unload)};
  },[draft,cropFile,animatedFile,busy]);

  const [heightInput, setHeightInput] = useState("135");
  const [heightTouched, setHeightTouched] = useState(false);
  const [now, setNow] = useState(() => new Date());
  useEffect(() => { const timer = setInterval(() => setNow(new Date()), 60_000); return () => clearInterval(timer); }, []);
  useEffect(() => () => { if (preview.startsWith("blob:")) URL.revokeObjectURL(preview); }, [preview]);
  useEffect(() => () => { if (animatedPreview) URL.revokeObjectURL(animatedPreview); }, [animatedPreview]);
  const normalizeCampaign = (item: AdCampaign): AdCampaign => ({ ...item, height_fraction: item.height_fraction || .125, active_days: normalizeActiveDays(item.active_days) });
  const load = async () => { search.reload(); return items; };
  useEffect(() => {
    if (!openRequest) return;
    if (openRequest.resume && editing?.id === openRequest.id) {
      setLoadedRequestVersion(openRequest.version);
      return;
    }
    if (!openRequest.id) {
      const fresh = { ...emptyAd(), name: openRequest.name?.trim() || "" };
      materialBaseline.current = JSON.stringify(fresh);
      setEditing(null);
      setDraft(fresh);
      setHeightInput("135");
      setHeightTouched(false);
      setCropFile(null);
      clearAnimatedSelection();
      setPreview("");
      setImageDimensions(null);
      setLoadedRequestVersion(openRequest.version);
      return;
    }
    const controller = new AbortController();
    searchAdmin<AdCampaign>("campaigns", { id: openRequest.id, limit: 1 }, session, controller.signal)
      .then((result) => {
        if (controller.signal.aborted) return;
        const item = result.items[0];
        if (!item) { setMessage("La imagen ya no está disponible"); return; }
        const normalized = normalizeCampaign(item);
        materialBaseline.current = JSON.stringify(normalized);
        setEditing(normalized);
        setDraft(normalized);
        setHeightInput(String(Math.round(normalized.height_fraction * 1080)));
        setHeightTouched(false);
        setCropFile(null);
        clearAnimatedSelection();
        setPreview("");
        setImageDimensions(null);
        setLoadedRequestVersion(openRequest.version);
      })
      .catch((error) => { if (!controller.signal.aborted) setMessage(error.message); });
    return () => controller.abort();
  }, [openRequest, session.token]);
  const materialPending = !!openRequest && loadedRequestVersion !== openRequest.version;
  let heightError = "";
  try { bannerHeightFraction(BANNER_WIDTH, Number(heightInput)); }
  catch { heightError = "El alto debe estar entre 90 y 270 px para una TV de 1080p."; }
  const status = (item: AdCampaign) => campaignScheduleStatus(item, now);
  const targetSummary = (item: AdCampaign) => item.targets.map((entry) => entry.type === "SECTION" ? adSections.find(([id]) => id === entry.section)?.[1] ?? entry.section : adTargetLabels[entry.type]).join(", ");
  const createDemo = async () => { setBusy(true); try { const created = await request<{ items: AdCampaign[] }>("/admin/ads/demo", session, { method: "POST" }); const saved = (await load()).find((item) => item.id === created.items[0]?.id) ?? (created.items[0] && normalizeCampaign(created.items[0])); if (!saved) { setMessage("El servidor no creó las imágenes de prueba."); return; } setEditing(saved); setDraft(saved); setHeightInput(String(Math.round((saved.height_fraction || .125) * 1080))); setHeightTouched(false); setCropFile(null); clearAnimatedSelection(); setPreview(saved.asset_url ?? ""); setImageDimensions(null); setMessage("2 imágenes de prueba creadas como borradores. Revisa cada una antes de crear una venta."); } catch (cause) { setMessage(cause instanceof Error ? cause.message : "No se pudieron crear las imágenes de prueba."); } finally { setBusy(false); } };
  const chooseBanner = async (file: File) => {
    if (file.type === "image/gif" || file.name.toLowerCase().endsWith(".gif")) {
      try {
        if (file.size > 5 * 1024 * 1024) throw new Error("El GIF supera 5 MB.");
        const info = inspectGifBytes(new Uint8Array(await file.arrayBuffer()));
        const heightFraction = validateGifBanner(info, file.size);
        setCropFile(null);
        setAnimatedFile(file);
        setAnimatedInfo(info);
        setAnimatedHeightFraction(heightFraction);
        setAnimatedPreview(URL.createObjectURL(file));
        setMessage(`GIF listo para revisar: ${info.width}×${info.height} px, ${info.frames} fotogramas, ${(info.durationMs / 1000).toFixed(1)} s. Confirma la subida antes de guardar la campaña.`);
      } catch (cause) { clearAnimatedSelection(); setMessage(cause instanceof Error ? cause.message : "No se pudo revisar el GIF."); }
      return;
    }
    if (!["image/png", "image/jpeg"].includes(file.type)) { clearAnimatedSelection(); return setMessage("Elige PNG, JPEG o GIF animado."); }
    if (file.size > 20 * 1024 * 1024) { clearAnimatedSelection(); return setMessage("La imagen original supera 20 MB. Elige una más pequeña."); }
    clearAnimatedSelection();
    setCropFile(file);
    setMessage("Ajusta el recorte y revisa cómo se verá antes de subirlo.");
  };
  const editExistingBanner = async () => {
    if (!draft.asset_url) return setMessage("Esta campaña no tiene un banner disponible para recortar. Selecciona un archivo local.");
    if (draft.asset_url.toLowerCase().endsWith(".gif")) return setMessage("Los GIF conservan su movimiento: elige otro archivo GIF para reemplazarlo.");
    setBusy(true);
    try {
      setCropFile(await loadExistingBanner(draft.asset_url));
      setMessage("Recorta el banner actual. Si cancelas, la campaña seguirá usando el archivo anterior.");
    } catch (cause) {
      setMessage(cause instanceof Error ? cause.message : "No se pudo abrir el banner actual. Selecciona el archivo original.");
    } finally { setBusy(false); }
  };
  const upload = async (blob: Blob, { width, height, heightFraction }: BannerOutput) => {
    setBusy(true);
    try {
      const body = new FormData(); body.append("banner", blob, `banner-${width}x${height}.jpg`);
      const result = await request<{ asset_id: string; url: string }>("/admin/ad-assets", session, { method: "POST", body });
      setDraft((current) => ({ ...commitBannerReplacement(current, result), height_fraction: heightFraction }));
      setHeightInput(String(Math.round(heightFraction * 1080)));
      setHeightTouched(false);
      setPreview(URL.createObjectURL(blob));
      setImageDimensions({ width, height });
      setCropFile(null);
      setMessage("Banner recortado y cargado. Revisa el resultado y guarda la imagen.");
    } catch (cause) {
      setMessage(cause instanceof Error ? `${cause.message}. El banner anterior sigue disponible.` : "No se pudo guardar el banner. El anterior sigue disponible.");
      throw cause;
    } finally {
      setBusy(false);
    }
  };
  const uploadAnimatedBanner = async () => {
    if (!animatedFile || !animatedInfo) return;
    setBusy(true);
    setMessage("Subiendo GIF animado…");
    try {
      const body = new FormData(); body.append("banner", animatedFile, animatedFile.name.endsWith(".gif") ? animatedFile.name : "banner.gif");
      const result = await request<{ asset_id: string; url: string }>("/admin/ad-assets", session, { method: "POST", body });
      const heightFraction = validateGifBanner(animatedInfo, animatedFile.size);
      setDraft((current) => ({ ...commitBannerReplacement(current, result), height_fraction: heightFraction }));
      setHeightInput(String(Math.round(heightFraction * 1080)));
      setHeightTouched(false);
      setPreview(result.url);
      setImageDimensions({ width: animatedInfo.width, height: animatedInfo.height });
      clearAnimatedSelection();
      setMessage("GIF animado cargado. Revisa la vista previa y guarda la campaña para usarlo.");
    } catch (cause) {
      setMessage(cause instanceof Error ? `${cause.message}. El banner anterior sigue disponible.` : "No se pudo subir el GIF. El banner anterior sigue disponible.");
    } finally { setBusy(false); }
  };
  const save = async () => {
    if (materialPending) return setMessage("Espera a que termine de cargar la imagen antes de guardar.");
    if (cropFile) return setMessage("Confirma o cancela el recorte antes de guardar la campaña.");
    if (animatedFile) return setMessage("Sube o cancela el GIF antes de guardar la campaña.");
    if (heightError) return setMessage(heightError);
    if (!draft.name.trim() || !draft.asset_id) return setMessage("Escribe un nombre y carga el banner antes de guardar.");
    setBusy(true); try { const saved = await request<AdCampaign>(editing ? `/admin/ads/${editing.id}` : "/admin/ads", session, { method: editing ? "PATCH" : "POST", body: JSON.stringify({ ...draft, published: editing?.published ?? false }) }); if(onMaterialSaved){materialBaseline.current=JSON.stringify(draft);await load();onMaterialSaved(saved.id);return;} setDraft(emptyAd()); setEditing(null); setHeightInput("135"); setHeightTouched(false); setCropFile(null); clearAnimatedSelection(); setPreview(""); setImageDimensions(null); await load(); setMessage("Imagen guardada. Crea una venta para elegir ubicación, contenido y horario."); } catch (cause) { setMessage(cause instanceof Error ? cause.message : "No se pudo guardar la imagen."); } finally { setBusy(false); }
  };
  const archive = async (item: AdCampaign) => { if (!window.confirm(`¿Archivar “${item.name}”?`)) return; try { await request(`/admin/ads/${item.id}`, session, { method: "DELETE" }); await load(); setMessage("Campaña archivada."); } catch (cause) { setMessage(cause instanceof Error ? cause.message : "No se pudo archivar la campaña."); } };
  const deleteCampaign = async () => {
    if (!deletingCampaign) return;
    if ((deletingCampaign.order_count ?? 0) > 0) throw Error("Este material tiene ventas vinculadas y debe conservarse como parte del historial. Revisa esas ventas antes de archivarlo.");
    await request(`/admin/ads/${deletingCampaign.id}/permanent`, session, { method: "DELETE" });
    if (editing?.id === deletingCampaign.id) { setEditing(null); setDraft(emptyAd()); setHeightInput("135"); setHeightTouched(false); setCropFile(null); clearAnimatedSelection(); setPreview(""); }
    await load();
    setMessage("Material eliminado definitivamente.");
    onMaterialDeleted?.();
  };
  const visibleItems = items;
  return <section className="content-page ad-page">{onMaterialSaved&&<div className="ops-actions"><button type="button" className="button secondary" onClick={onMaterialBack}>Volver al asistente</button><p>La ubicación, el contenido, la duración y las fechas se eligen en el asistente.</p></div>}<div className="page-intro"><div><p className="eyebrow">PUBLICIDAD TV</p><h2>Imágenes publicitarias</h2><p>Sube una imagen o un GIF animado. Configura su aparición cuando crees una venta.</p></div><div className="actions">{demoEnabled && !onMaterialSaved && <button className="button secondary" disabled={busy} onClick={() => void createDemo()}>Crear 2 campañas de prueba</button>}{!onMaterialSaved&&<button className="button primary" disabled={busy} onClick={() => { setEditing(null); setDraft(emptyAd()); setHeightInput("135"); setHeightTouched(false); setCropFile(null); clearAnimatedSelection(); setPreview(""); setImageDimensions(null); }}>Nueva imagen</button>}</div></div>
    <div className="ad-stats"><span><b>{items.filter((item) => status(item) === "Publicada").length}</b> publicadas en esta página</span><span><b>{items.filter((item) => !item.published).length}</b> borradores en esta página</span><span><b>{items.filter((item) => status(item) === "Vencida").length}</b> vencidas en esta página</span></div>
    {message && <p className="form-help" role="status">{message}</p>}
    {materialPending ? <p role="status" className="form-help">Cargando imagen publicitaria…</p> : <article className="form-panel guided-form"><h3>{editing ? "Editar imagen" : "Nueva imagen"}</h3>
      {editing && session.role === "SUPER_ADMIN" && <div className="ad-material-delete"><button type="button" className="button danger-action" disabled={busy || (editing.order_count ?? 0) > 0} onClick={() => setDeletingCampaign(editing)}>Eliminar publicidad</button>{(editing.order_count ?? 0) > 0 && <small>Este material tiene {editing.order_count} venta(s) vinculada(s). Se conserva para mantener su historial; revisa las ventas antes de archivarlo.</small>}</div>}
      <p className="form-help">Prepara el banner de esta publicidad. Al volver podrás elegir su destino y horario; la imagen aparecerá automáticamente en la biblioteca.</p>
      <div className="ad-step">
        <div className="form-grid">
          {!openRequest?.name && <Field label="Nombre de la imagen" hint="Ejemplo: Promoción de septiembre"><input autoFocus value={draft.name} onChange={(event) => { const name = event.currentTarget.value; setDraft((current) => ({ ...current, name })); }} /></Field>}
          <Field label="Descripción de la imagen" hint="Describe lo que muestra; también sirve para lectores de pantalla."><input value={draft.alt_text} onChange={(event) => { const alt_text = event.currentTarget.value; setDraft((current) => ({ ...current, alt_text })); }} /></Field>
          <Field label="Banner PNG, JPEG o GIF animado" hint="PNG/JPEG: recorte disponible, original hasta 20 MB. GIF: hasta 5 MB, 1280–1920 px, máximo 60 fotogramas y 10 s; se carga sin recorte para conservar el movimiento." wide>
            <input type="file" accept="image/png,image/jpeg,image/gif" disabled={busy} onChange={(event) => { const file = event.target.files?.[0]; event.target.value = ""; if (file) void chooseBanner(file); }} />
          </Field>
          {!cropFile && <Field label="Alto visible en TV (px a 1080p)" hint="Cambia el alto sin reemplazar la imagen. Puede recortar sus lados; usa «Recortar banner actual» para ajustar el encuadre.">
            <input type="number" min="90" max="270" step="1" value={heightInput} disabled={busy || !!animatedFile} aria-invalid={heightTouched && !!heightError} aria-describedby={heightTouched && heightError ? "ad-height-error" : undefined} onBlur={() => setHeightTouched(true)} onChange={(event) => { const value = event.target.value; const numericHeight = Number(value); setHeightInput(value); setHeightTouched(false); try { setDraft((current) => ({ ...current, height_fraction: bannerHeightFraction(BANNER_WIDTH, numericHeight) })); } catch { /* Mantener la última altura válida mientras se escribe. */ } }} />
          </Field>}
        </div>
        {!cropFile && heightTouched && heightError && <p className="error" id="ad-height-error" role="alert">{heightError}</p>}
        {cropFile ? <AdBannerCropEditor file={cropFile} busy={busy} initialHeightFraction={draft.height_fraction} onUpload={upload} onCancel={() => { setCropFile(null); setMessage("Recorte cancelado; el banner anterior sigue disponible."); }} /> : <>
          {animatedFile && animatedInfo && <div className="ad-crop-editor__existing" role="status"><p>GIF animado listo: {animatedInfo.width}×{animatedInfo.height} px · {animatedInfo.frames} fotogramas · {(animatedInfo.durationMs / 1000).toFixed(1)} s. Revisa cómo se verá y súbelo para conservar el movimiento.</p><div className="actions"><button type="button" className="button primary" disabled={busy} onClick={() => void uploadAnimatedBanner()}>{busy ? "Subiendo GIF…" : "Subir GIF animado"}</button><button type="button" className="button secondary" disabled={busy} onClick={() => { clearAnimatedSelection(); setMessage("GIF cancelado; el banner anterior sigue disponible."); }}>Cancelar GIF</button></div></div>}
          {imageDimensions && <p className="form-help">Banner listo: {imageDimensions.width}×{imageDimensions.height} px; ocupará {Number((draft.height_fraction * 100).toFixed(1))} % de la altura de TV.</p>}
          <AdPlayerPreview imageUrl={animatedPreview || preview || draft.asset_url} animated={!!animatedFile || /\.gif(?:$|[?#])/i.test(preview || draft.asset_url || "")} altText={draft.alt_text} placement={draft.placements.includes("PLAYBACK") ? "PLAYBACK" : "CATALOG"} heightFraction={animatedHeightFraction ?? draft.height_fraction} displaySeconds={draft.display_seconds} repeatAfterSeconds={draft.repeat_after_seconds} />
          {draft.asset_url && !draft.asset_url.toLowerCase().endsWith(".gif") && <div className="ad-crop-editor__existing"><button type="button" className="button secondary" disabled={busy} onClick={() => void editExistingBanner()}>{busy ? "Cargando banner…" : "Recortar banner actual"}</button><p className="form-help">También puedes elegir otro archivo arriba. Si el banner antiguo ya se recortó, las partes perdidas solo se recuperan desde el original.</p></div>}
          {draft.asset_url?.toLowerCase().endsWith(".gif") && <p className="form-help">GIF animado guardado. Para cambiarlo, elige otro GIF arriba; el movimiento se conservará.</p>}
        </>}
      </div>
      <div className="modal-actions"><button className="button primary" disabled={busy || !!cropFile || !!animatedFile || !!heightError} onClick={() => void save()}>{onMaterialSaved ? "Guardar imagen y volver" : "Guardar imagen"}</button></div>
    </article>}
    <AdMaterialLibrary embedded={!!onMaterialSaved}>{()=> <>    <div className="ad-list-head"><h3>Imágenes guardadas</h3></div><SearchToolbar search={search} label="Buscar campaña"><CatalogFilters kind="campaigns" value={filters} onChange={setFilters}/><label>Ubicación<select value={String(filters.placement??"")} onChange={e=>setFilters({...filters,placement:e.target.value})}><option value="">Todas</option><option value="PLAYBACK">Reproducción</option><option value="CATALOG">Catálogo</option></select></label></SearchToolbar><div className="table-list">{visibleItems.map((item) => <article className="list-row ad-list-row" key={item.id}>{item.asset_url ? <img className="thumb" src={item.asset_url} alt="" /> : <div className="thumb" />}<div><b>{item.name}</b><span>{/\.gif(?:$|[?#])/i.test(item.asset_url || "") ? "GIF animado" : "Imagen estática"} · {item.active_order_count ? `${item.active_order_count} pedido(s) activo(s) vinculado(s)` : item.order_count ? "Sin pedidos activos" : "Sin pedido comercial"} · {status(item)} · {item.placements.map((placement) => placement === "CATALOG" ? "Catálogo" : "Reproducción").join(", ")} · {targetSummary(item)}</span><small>{campaignTiming(item, policy).map((line) => <span key={line}>{line}<br /></span>)}{item.placements.includes("PLAYBACK") && item.display_seconds > capabilities.playback.display_seconds.max && <b>Requiere ajustar duración</b>}</small></div><div className="row-actions">{item.placements.includes("PLAYBACK")&&<button className="button primary" disabled={busy||!!campaignDurationError(item,true,capabilities.playback.display_seconds)} onClick={()=>onCreateSale(item.id)}>Crear venta</button>}<button className="button secondary" onClick={()=>onOrdersClick(item.id)}>Ver pedidos</button><button className="button secondary" disabled={busy} onClick={() => { setEditing(item); setDraft(item); setHeightInput(String(Math.round((item.height_fraction || .125) * 1080))); setHeightTouched(false); setCropFile(null); clearAnimatedSelection(); setPreview(""); setImageDimensions(null); }}>Editar</button><button className="button secondary" disabled={busy} onClick={() => { setEditing(null); setDraft({ ...item, id: undefined, published: false, starts_at: undefined, ends_at: undefined, active_days: [], daily_start_minute: 0, daily_end_minute: 1440 } as Omit<AdCampaign, "id">); setHeightInput(String(Math.round((item.height_fraction || .125) * 1080))); setHeightTouched(false); setCropFile(null); clearAnimatedSelection(); setPreview(item.asset_url ?? ""); setImageDimensions(null); }}>Duplicar</button><button className="button danger-action" disabled={busy} onClick={() => void archive(item)}>Archivar</button>{session.role === "SUPER_ADMIN" && <button className="button danger-action" disabled={busy||(item.order_count??0)>0} onClick={() => setDeletingCampaign(item)}>Eliminar publicidad</button>}</div></article>)}</div></>}</AdMaterialLibrary>
    {deletingCampaign && <ConfirmDialog title="Eliminar material definitivamente" message={`Se eliminará “${deletingCampaign.name}” y sus destinos de la base de datos. Esta acción no se puede deshacer. Las ventas vinculadas impiden eliminarlo para conservar su historial.`} confirmLabel="Sí, eliminar material" onConfirm={deleteCampaign} onClose={() => setDeletingCampaign(null)} />}
  </section>;
}

type ProfileTemplate = {
  id: string;
  slug: string;
  name: string;
  profile_type: "ADULT" | "TEEN" | "KIDS";
  maturity_level: number;
  avatar_key: string;
  display_order: number;
  enabled: boolean;
};
function ProfileTemplates({ session }: { session: Session }) {
  const empty: Omit<ProfileTemplate, "id" | "slug"> = {
    name: "", profile_type: "ADULT", maturity_level: 18,
    avatar_key: "cyan", display_order: 0, enabled: true,
  };
  const search=useAdminSearch<ProfileTemplate>("profile-templates",session,{},"profile-templates");
  const items=search.data.items;
  const [editing, setEditing] = useState<ProfileTemplate | null>(null);
  const [draft, setDraft] = useState(empty);
  const [busy, setBusy] = useState(true);
  const [error, setError] = useState("");
  const [message, setMessage] = useActionMessage("profile-templates");
  const nameInput = useRef<HTMLInputElement>(null);
  const load = async () => {
    search.reload();
  };
  useEffect(() => {
    if (session.role !== "SUPER_ADMIN") return;
    void load()
      .catch((cause) => setError(cause instanceof Error ? cause.message : "No se pudieron cargar los perfiles predefinidos"))
      .finally(() => setBusy(false));
  }, [session]);
  const save = async (event: FormEvent) => {
    event.preventDefault();
    if (busy || session.role !== "SUPER_ADMIN") return;
    setBusy(true);
    setError("");
    setMessage("");
    try {
      await request(editing ? `/admin/profile-templates/${editing.id}` : "/admin/profile-templates", session, {
        method: editing ? "PATCH" : "POST",
        body: JSON.stringify({ ...draft, name: draft.name.trim(), slug: editing?.slug ?? `perfil-${Date.now().toString(36)}-${Math.random().toString(36).slice(2, 8)}` }),
      });
      setEditing(null);
      setDraft(empty);
      setMessage("Perfil predefinido guardado.");
      await load();
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : "No se pudo guardar el perfil predefinido");
    } finally {
      setBusy(false);
    }
  };
  if (session.role !== "SUPER_ADMIN") return null;
  const levels = draft.profile_type === "ADULT" ? [0, 7, 13, 16, 18] : [0, 7, 13, 16];
  return (
    <section className="content-page"><SearchToolbar search={search} label="Buscar perfil predefinido"/>
      <div className="page-intro">
        <div>
          <h2>Perfiles predefinidos</h2>
          <p>Valores predeterminados para perfiles nuevos creados desde TV. No administra perfiles ni PIN de clientes.</p>
        </div>
      </div>
      <form className="form-panel" onSubmit={(event) => void save(event)}>
        <h3>{editing ? "Editar perfil predefinido" : "Crear perfil predefinido"}</h3>
        <div className="form-grid">
          <Field label="Nombre">
            <input ref={nameInput} required maxLength={40} disabled={busy} value={draft.name} onChange={(event) => setDraft({ ...draft, name: event.target.value })} />
          </Field>
          <Field label="Tipo de perfil">
            <select disabled={busy} value={draft.profile_type} onChange={(event) => {
              const profile_type = event.target.value as ProfileTemplate["profile_type"];
              setDraft({ ...draft, profile_type, maturity_level: profile_type !== "ADULT" && draft.maturity_level === 18 ? 16 : draft.maturity_level });
            }}>
              <option value="ADULT">Adulto</option>
              <option value="TEEN">Adolescente</option>
              <option value="KIDS">Infantil</option>
            </select>
          </Field>
          <Field label="Madurez permitida">
            <select disabled={busy} value={draft.maturity_level} onChange={(event) => setDraft({ ...draft, maturity_level: Number(event.target.value) })}>
              {levels.map((level) => <option key={level} value={level}>{level === 0 ? "Todos" : `${level}+`}</option>)}
            </select>
          </Field>
          <Field label="Avatar">
            <select disabled={busy} value={draft.avatar_key} onChange={(event) => setDraft({ ...draft, avatar_key: event.target.value })}>
              <option value="cyan">Cian</option>
              <option value="blue">Azul</option>
              <option value="violet">Violeta</option>
              <option value="orange">Naranja</option>
              <option value="green">Verde</option>
            </select>
          </Field>
          <Field label="Orden">
            <input type="number" required min={0} step={1} disabled={busy} value={draft.display_order} onChange={(event) => setDraft({ ...draft, display_order: Number(event.target.value) })} />
          </Field>
          <label className="check-field">
            <input type="checkbox" disabled={busy} checked={draft.enabled} onChange={(event) => setDraft({ ...draft, enabled: event.target.checked })} />
            <span>Habilitado</span>
          </label>
        </div>
        <div className="actions">
          <button className="button primary" disabled={busy || !draft.name.trim()}>{busy ? "Cargando..." : "Guardar perfil predefinido"}</button>
          {editing && <button className="button secondary" type="button" disabled={busy} onClick={() => {
            setEditing(null);
            setDraft(empty);
            setError("");
            nameInput.current?.focus();
          }}>Cancelar edición</button>}
        </div>
      </form>
      {error && <p className="error" role="alert">{error}</p>}
      {!busy && !error && items.length === 0 && <p className="form-help">Aún no hay perfiles predefinidos. Crea el primero con el formulario.</p>}
      <div className="content-list">
        {items.map((item) => (
          <article className="content-row" key={item.id}>
            <div className="row-main">
              <strong>{item.name}</strong>
              <span>{item.profile_type === "KIDS" ? "Infantil" : item.profile_type === "TEEN" ? "Adolescente" : "Adulto"} · {item.maturity_level === 0 ? "Todos" : `${item.maturity_level}+`} · Orden {item.display_order}</span>
              <Status active={item.enabled} label={item.enabled ? "Habilitado" : "Deshabilitado"} />
            </div>
            <div className="row-actions">
              <button disabled={busy} onClick={() => {
                setEditing(item);
                setDraft({ name: item.name, profile_type: item.profile_type, maturity_level: item.maturity_level, avatar_key: item.avatar_key, display_order: item.display_order, enabled: item.enabled });
                setError("");
                setMessage("");
                nameInput.current?.focus();
              }}>Editar</button>
            </div>
          </article>
        ))}
      </div>
    </section>
  );
}

function MovieForm({
  session,
  onDone,
}: {
  session: Session;
  onDone: () => void;
}) {
  const [query, setQuery] = useState(""),
    [results, setResults] = useState<MetadataMovie[]>([]),
    [selected, setSelected] = useState<MetadataMovie | null>(null),
    [title, setMovieTitle] = useState(""),
    [description, setDescription] = useState(""),
    [year, setYear] = useState(0),
    [runtime, setRuntime] = useState(0),
    [ageRating, setAgeRating] = useState("UNRATED"),
	[ratingCandidate, setRatingCandidate] = useState<RatingCandidate | null>(null),
	[ratingReason, setRatingReason] = useState(""),
	[ratingLoading, setRatingLoading] = useState(false),
	[ratingError, setRatingError] = useState(""),
    [adult, setAdult] = useState(false),
    [genres, setGenres] = useState(""),
    [poster, setPoster] = useState(""),
    [backdrop, setBackdrop] = useState(""),
    [trailer, setTrailer] = useState(""),
    [trailerPreview, setTrailerPreview] = useState(""),
    [playbackURL, setPlaybackURL] = useState(""),
    [createdMovieId, setCreatedMovieId] = useState(""),
    [movieValidationPending, setMovieValidationPending] = useState(false),
    [moviePrepKick, setMoviePrepKick] = useState(0),
    [sourceType, setSourceType] = useState("HLS"),
    [message, setMessage] = useActionMessage("new-movie"),
    [saving, setSaving] = useState(false);
  const search = async () => {
    setMessage("");
    try {
      const result = await request<{ items: MetadataMovie[] }>(
        `/admin/metadata/movies?q=${encodeURIComponent(query)}`,
        session,
      );
      setResults(result.items);
    } catch (cause) {
      setMessage(
        cause instanceof Error ? cause.message : "No se pudo buscar metadata",
      );
    }
  };
  const applyMetadata = (item: MetadataMovie) => {
    setSelected(item);
    setMovieTitle(item.title);
    setDescription(item.description || "");
    setYear(item.year || 0);
    setRuntime(item.runtime_minutes || 0);
    setAgeRating(item.age_rating || "UNRATED");
    setGenres(item.genres.join(", "));
    setPoster(item.poster_url || "");
    setBackdrop(item.backdrop_url || "");
  };
  const choose = async (item: MetadataMovie) => {
    applyMetadata(item);
	setRatingCandidate(null);
	setRatingReason("");
	setRatingError("");
	setRatingLoading(true);
    setMessage("Cargando ficha completa…");
    try {
      const detail = await request<MetadataMovie>(
        `/admin/metadata/movies/${encodeURIComponent(item.provider_id)}`,
        session,
      );
      applyMetadata(detail);
      setMessage("Ficha cargada. Puedes corregir cualquier dato antes de guardar.");
    } catch (cause) {
	  setSelected(null);
	  setRatingError(cause instanceof Error ? cause.message : "No se pudo cargar la ficha completa");
      setMessage(cause instanceof Error ? cause.message : "No se pudo cargar la ficha completa");
	} finally {
	  setRatingLoading(false);
    }
  };
  const save = async () => {
    if (saving) return;
    const manualReview = !ratingCandidate && ageRating !== "UNRATED" && (!selected || ageRating !== (selected.age_rating || "UNRATED"));
    if (!createdMovieId) {
    if (!title.trim()) return setMessage("El título es obligatorio");
    if (trailer && !parseTrailerLink(trailer)) return setMessage("Enlace de tráiler inválido.");
    if (trailerPreview && !parsePreviewClip(trailerPreview)) return setMessage("El clip para miniatura debe ser MP4 o HLS directo por HTTPS.");
    if (!playbackURL.trim()) return setMessage("Agrega una URL de video para continuar");
	if (ratingCandidate && (!ratingReason.trim() || ageRating === "UNRATED")) return setMessage("Confirma la edad y explica el motivo de la clasificación elegida.");
	if (manualReview && !ratingReason.trim()) return setMessage("Explica el motivo de la clasificación editorial antes de guardar.");
    }
    const sourceURL =
      sourceType === "MP4" ? emulatorSourceUrl(playbackURL) : playbackURL;
    if (sourceURL !== playbackURL) setPlaybackURL(sourceURL);
    setSaving(true);
    try {
      const { created, validation } = await saveVodDraft<{ id: string }, SourceValidationResult>({
        saved: createdMovieId ? { id: createdMovieId } : undefined,
        onSaved: created => { setCreatedMovieId(created.id); setMovieValidationPending(true); },
        create: () => request<AdminMovie>("/admin/movies", session, {
        method: "POST",
        body: JSON.stringify({
          metadata_id: selected?.provider_id,
          title,
          description,
          year,
          runtime_minutes: runtime,
          ...(!selected || ratingCandidate || ageRating !== (selected.age_rating || "UNRATED")
            ? { age_rating: ageRating }
            : {}),
		  ...(ratingCandidate ? {rating_candidate:ratingCandidate} : {}),
		  ...(ratingCandidate || manualReview ? {rating_review_reason:ratingReason.trim()} : {}),
          ...(session.role === "SUPER_ADMIN" ? { adult } : {}),
          genres: genres
            .split(",")
            .map((x) => x.trim())
            .filter(Boolean),
          poster_url: poster,
          backdrop_url: backdrop,
          trailer_url: trailer,
          trailer_preview_url: trailerPreview,
          playback_url: sourceURL,
          source_type: detectSourceType(sourceURL, sourceType),
          publish: false,
        }),
        }),
        validate: created => request<SourceValidationResult>(`/admin/movies/${created.id}/validate-source`, session, { method: "POST" }),
      });
      setMovieValidationPending(!validation);
      setMoviePrepKick(current => current + 1);
      setMessage(validation
        ? sourcePreparationMessage(validation, "Película guardada como borrador y fuente lista", sourceValidationFailureMessage(validation))
        : `Película guardada como borrador (${created.id}); no se pudo confirmar la programación. Reintenta la validación de esta misma película.`);
    } catch (cause) {
      setMessage(cause instanceof Error ? cause.message : "No se pudo guardar");
    } finally {
      setSaving(false);
    }
  };
  return (
    <section className="movie-form">
      <article className="metadata guided-form">
        <h2>Nueva película</h2>
        <p>
          Busca metadata para autocompletar o llena los campos manualmente. La
          fuente se guarda protegida y debe validarse antes de publicar.
        </p>
        <ol className="guided-steps" aria-label="Pasos para crear una película">
          <li className={selected ? "done" : "active"}><b>1</b><span>Buscar ficha<small>Datos y reparto</small></span></li>
          <li className={title ? "done" : ""}><b>2</b><span>Revisar<small>Corrige los datos</small></span></li>
          <li className={playbackURL ? "done" : ""}><b>3</b><span>Agregar video<small>MP4, HLS, MKV, WebM, AVI o DASH</small></span></li>
          <li><b>4</b><span>Preparar para TV<small>Automático</small></span></li>
        </ol>
        <div className="step-heading"><span>1</span><div><h3>Busca la película</h3><p>Escribe el nombre y elige el resultado correcto. También puedes continuar manualmente.</p></div></div>
        <div className="search">
          <label>
            Buscar metadata
            <input
              value={query}
              onChange={(e) => setQuery(e.target.value)}
              placeholder="Interstellar"
            />
          </label>
          <button onClick={search}>Buscar</button>
        </div>
        {results.length > 0 && (
          <div className="results">
            {results.map((item) => (
              <button
                className={
                  selected?.provider_id === item.provider_id ? "selected" : ""
                }
                key={`${item.provider}:${item.provider_id}`}
                onClick={() => void choose(item)}
              >
                <strong>{item.title}</strong>
                <span>
                  {item.year} · {item.provider}{" "}
                  {item.provider_rating ?? "sin rating"}
                </span>
              </button>
            ))}
          </div>
        )}
        <div className="step-heading"><span>2</span><div><h3>Revisa la información</h3><p>Estos datos serán visibles en todas las aplicaciones de Tecnocable GO.</p></div></div>
        <div className="source">
          <label>
            Título
            <input
              value={title}
              onChange={(e) => setMovieTitle(e.target.value)}
            />
          </label>
          <label>
            Año
            <input
              type="number"
              min="1888"
              value={year || ""}
              onChange={(e) => setYear(Number(e.target.value))}
            />
          </label>
          <label>
            Duración (min)
            <input
              type="number"
              min="0"
              value={runtime || ""}
              onChange={(e) => setRuntime(Number(e.target.value))}
            />
          </label>
          <label>
            Clasificación por edades
            <select value={ageRating} onChange={(e) => setAgeRating(e.target.value)}>
              <option value="UNRATED">Sin clasificar; revisar antes de publicar</option>
              <option value="ATP">Todo público (ATP)</option>
              <option value="7+">7+</option>
              <option value="13+">13+</option>
              <option value="16+">16+</option>
              <option value="18+">18+</option>
            </select>
          </label>
		  {(selected || ratingLoading || ratingError) && <RatingReview candidates={selected?.rating_candidates || []} loading={ratingLoading} error={ratingError || selected?.rating_warning} selected={ratingCandidate} reason={ratingReason} onReasonChange={setRatingReason} onSelect={candidate => { setRatingCandidate(candidate); if (candidate?.suggested_level) setAgeRating(candidate.suggested_level); }} />}
		  {!ratingCandidate && ageRating !== "UNRATED" && (!selected || ageRating !== (selected.age_rating || "UNRATED")) && <label>Motivo de clasificación editorial<textarea value={ratingReason} onChange={event => setRatingReason(event.target.value)} required rows={2} /></label>}
        </div>
        <label>
          Sinopsis
          <textarea
            rows={4}
            value={description}
            onChange={(e) => setDescription(e.target.value)}
          />
        </label>
        <AdultContentField role={session.role} adult={adult} onChange={setAdult} />
        <label>
          Géneros separados por coma
          <input value={genres} onChange={(e) => setGenres(e.target.value)} />
        </label>
        <label>
          Poster URL
          <input
            type="url"
            value={poster}
            onChange={(e) => setPoster(e.target.value)}
          />
        </label>
        <label>
          Backdrop URL
          <input
            type="url"
            value={backdrop}
            onChange={(e) => setBackdrop(e.target.value)}
          />
        </label>
        <TrailerEditor value={trailer} onChange={setTrailer} previewValue={trailerPreview} onPreviewChange={setTrailerPreview} candidates={selected?.trailer_candidates || []} />
        {selected && (
          <dl className="metadata-summary">
            <div>
              <dt>Proveedor</dt>
              <dd>{selected.provider}</dd>
            </div>
            <div>
              <dt>Rating</dt>
              <dd>
                {selected.provider_rating ?? "sin rating"} ·{" "}
                {selected.provider_vote_count?.toLocaleString() ?? "sin votos"}{" "}
                votos
              </dd>
            </div>
            <div>
              <dt>Dirección</dt>
              <dd>{selected.director || "No disponible"}</dd>
            </div>
            <div>
              <dt>Reparto</dt>
              <dd>{selected.cast?.join(", ") || "No disponible"}</dd>
            </div>
          </dl>
        )}
        <div className="step-heading"><span>3</span><div><h3>Agrega el archivo de reproducción</h3><p>Usa el enlace entregado por Tecnocable. El sistema lo validará y preparará las miniaturas automáticamente.</p></div></div>
        <div className="source">
          <label>
            URL de reproducción
            <input
              placeholder="https://vod.example/master.m3u8"
              value={playbackURL}
              onChange={(e) => setPlaybackURL(e.target.value)}
            />
          </label>
          <label>
            Tipo
            <select
              value={sourceType}
              onChange={(e) => setSourceType(e.target.value)}
            >
              {vodSourceTypes.map(type => <option key={type}>{type}</option>)}
            </select>
          </label>
        </div>
        <div className="actions">
          <button disabled={saving || !!createdMovieId} onClick={() => void save()}>{saving ? "Guardando y validando…" : "Guardar y preparar"}</button>
          <button className="secondary" onClick={onDone}>Cancelar</button>
        </div>
      </article>
      {message && <p role="status">{message}</p>}
      {createdMovieId && <><ProcessingStatus session={session} entityType="movies" entityId={createdMovieId} onMessage={setMessage} kick={moviePrepKick} />{movieValidationPending && <button disabled={saving} onClick={() => void save()}>{saving ? "Programando…" : "Reintentar validación de la película guardada"}</button>}<button onClick={onDone}>Ir a la biblioteca para revisar y publicar</button></>}
    </section>
  );
}
function title(page: string) {
  return (
    (
      {
        dashboard: "Dashboard",
        audience: "Audiencia y consumo",
        movies: "Películas",
        "movies-new": "Nueva película",
        series: "Series",
        channels: "Canales",
        categories: "Categorías",
        featured: "Destacados",
        ads: "Anuncios",
        customers: "Clientes",
        administrators: "Administración",
        "profile-templates": "Perfiles predefinidos",
      } as Record<string, string>
    )[page] ?? "Tecnocable GO Admin"
  );
}
const Root = window.location.pathname === "/activate" ? DeviceActivation : App;
createRoot(document.getElementById("root")!).render(<Root />);
