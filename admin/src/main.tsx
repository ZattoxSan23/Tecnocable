import { useEffect, useId, useRef, useState } from "react";
import type { FormEvent, ReactNode } from "react";
import { createRoot } from "react-dom/client";
import "./styles.css";
import "./logo.css";
import { ConfirmDialog, PreviewDialog } from "./components/Dialogs";
import { MarkerTimelineEditorDialog } from "./components/MarkerTimelineEditorDialog";
import type { PreviewSource } from "./components/Dialogs";
import { formatMarkerClock } from "./components/markerTimeline";

const apiBase = import.meta.env.VITE_API_BASE_URL ?? "/v1";
type MetadataMovie = {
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

async function request<T>(
  path: string,
  session?: Session,
  init?: RequestInit,
): Promise<T> {
  const response = await fetch(`${apiBase}${path}`, {
    ...init,
    headers: {
      "Content-Type": "application/json",
      ...(session ? { Authorization: `Bearer ${session.token}` } : {}),
      ...init?.headers,
    },
  });
  if (!response.ok) {
    const body = await response.json().catch(() => null);
    throw new Error(body?.error?.message ?? "No se pudo completar la acción");
  }
  return response.status === 204 ? (undefined as T) : response.json();
}
function emulatorSourceUrl(value: string) {
  return value
    .replace("://localhost:8081/", "://10.0.2.2:8081/")
    .replace("://0.0.0.0:8081/", "://10.0.2.2:8081/");
}

function App() {
  const [session, setSession] = useState<Session | null>(() => {
    const raw = localStorage.getItem("tcgo-admin");
    return raw ? JSON.parse(raw) : null;
  });
  const [page, setPage] = useState("dashboard");
  const logout = () => {
    localStorage.removeItem("tcgo-admin");
    setSession(null);
  };
  if (!session)
    return (
      <Login
        onSession={(next) => {
          localStorage.setItem("tcgo-admin", JSON.stringify(next));
          setSession(next);
        }}
      />
    );
  return (
    <>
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
          <Nav role={session.role} page={page} onPage={setPage} />
          <button className="logout" onClick={logout}>
            Cerrar sesión
          </button>
        </aside>
        <main id="main-content">
          <header>
            <div>
              <p className="eyebrow">OPERACIONES DE CONTENIDO</p>
              <h1>{title(page)}</h1>
            </div>
            <div className="identity">
              {session.username}
              <span>{session.role}</span>
            </div>
          </header>
          {page === "dashboard" ? (
            <Dashboard
              session={session}
              onNewMovie={() => setPage("movies-new")}
              onMovies={() => setPage("movies")}
            />
          ) : page === "movies-new" ? (
            <MovieForm session={session} onDone={() => setPage("movies")} />
          ) : page === "movies" ? (
            <Movies
              session={session}
              onNewMovie={() => setPage("movies-new")}
            />
          ) : page === "series" ? (
            <SeriesAdmin session={session} />
          ) : page === "channels" ? (
            <Channels session={session} />
          ) : page === "categories" ? (
            <Categories session={session} />
          ) : page === "featured" ? (
            <Featured session={session} />
          ) : page === "profile-templates" && session.role === "SUPER_ADMIN" ? (
            <ProfileTemplates session={session} />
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

function Login({ onSession }: { onSession: (session: Session) => void }) {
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
  ];
  const items = [
    ["Dashboard", "dashboard"],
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
}: {
  session: Session;
  onNewMovie: () => void;
  onMovies: () => void;
}) {
  const [metrics, setMetrics] = useState<{
    movies: number;
    channels: number;
    categories: number;
  } | null>(null);
  const [error, setError] = useState("");
  useEffect(() => {
    Promise.all([
      request<{ items: AdminMovie[] }>("/admin/movies", session),
      request<{ items: { active: boolean; published: boolean }[] }>(
        "/admin/channels",
        session,
      ),
      request<{ items: Category[] }>("/admin/categories", session),
    ])
      .then(([movies, channels, categories]) =>
        setMetrics({
          movies: movies.items.filter((item) => item.published).length,
          channels: channels.items.filter(
            (item) => item.active && item.published,
          ).length,
          categories: categories.items.filter((item) => item.published).length,
        }),
      )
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
  if (status === "VALID") return "Fuente lista";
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
  id: string;
  title: string;
  description?: string;
  year: number;
  runtime_minutes?: number;
  age_rating?: string;
  genres?: string[];
  poster_url?: string;
  backdrop_url?: string;
  trailer_url?: string;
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
  job_type: "ARTWORK_CAPTURE" | "SCRUB_PREVIEW";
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
  http_status?: number;
  latency_ms?: number;
  code?: string;
  preparation?: PreparationResult;
};

function hasQueuedPreparation(result: SourceValidationResult | PreparationResult | undefined) {
  if (!result) return false;
  return ("queued_job_types" in result
    ? result.queued_job_types
    : result.preparation?.queued_job_types ?? []).length > 0;
}

function sourcePreparationMessage(
  result: SourceValidationResult,
  validPrefix: string,
  invalidPrefix: string,
) {
  if (result.status !== "VALID") {
    if (result.code === "RANGE_UNSUPPORTED") return "La fuente no permite adelantar por bytes. Usa el servidor de medios con Range antes de preparar para TV.";
    return invalidPrefix;
  }
  if (!hasQueuedPreparation(result)) return `${validPrefix}. No hay procesamiento pendiente.`;
  return result.preparation?.artwork_preserved
    ? `${validPrefix}. Portada existente conservada; se generan fotogramas.`
    : `${validPrefix}. Se generan portada y fotogramas.`;
}

async function streamIntroDetectionProgress(
  seasonId: string,
  session: Session,
  signal: AbortSignal,
  onProgress: (progress: IntroDetectionProgress) => void,
) {
  const response = await fetch(`${apiBase}/admin/seasons/${seasonId}/intro-detection/events`, {
    headers: {
      Accept: "text/event-stream",
      Authorization: `Bearer ${session.token}`,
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
  const response = await fetch(`${apiBase}/admin/${entityType}/${entityId}/marker-analysis/events`, {
    headers: { Accept: "text/event-stream", Authorization: `Bearer ${session.token}` },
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

function ProcessingStatus({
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
}) {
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
      setWatching(nextJobs.some((job) => job.status === "PENDING" || job.status === "RUNNING"));
      setLoadError(null);
      setLastUpdated(new Date());
    } catch (cause) {
      setLoadError(cause instanceof Error ? cause.message : "No se pudo consultar la preparación");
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
      onMessage(result.artwork_preserved
        ? "Portada existente conservada. Generando fotogramas para adelantar."
        : "Generando portada y fotogramas para adelantar.");
      await load();
    } catch (cause) {
      onMessage(cause instanceof Error ? cause.message : "No se pudo reintentar");
    }
  };
  if (jobs.length === 0) return null;
  const progressDetail = (job: ProcessingJob) => {
    if (job.total_seconds && job.processed_seconds != null) return `${Math.floor(job.processed_seconds / 60)}:${String(job.processed_seconds % 60).padStart(2, "0")} / ${Math.floor(job.total_seconds / 60)}:${String(job.total_seconds % 60).padStart(2, "0")}`;
    if (job.units_total && job.units_completed != null) return `${job.units_completed}/${job.units_total} fotogramas`;
    return job.progress_percent > 0 ? `${job.progress_percent}%` : "";
  };
  return (
    <div className="processing-status" aria-label="Preparación para TV en tiempo real">
      <div className={`processing-connection${loadError ? " processing-connection-error" : ""}`}>
        {loadError ? `No se pudo actualizar: ${loadError}` : watching ? "● Preparación activa · sincronizado" : lastUpdated ? `✓ Estado actualizado ${lastUpdated.toLocaleTimeString()}` : "Consultando preparación..."}
      </div>
      {jobs.map((job) => (
        <div className="processing-job" key={job.id}>
          <div>
            <span>{job.job_type === "ARTWORK_CAPTURE" ? "Portada automática" : "Fotogramas al adelantar"}</span>
            <strong>{stageText(job.stage || job.status, job.job_type)}</strong>
            <span>{progressDetail(job)}</span>
          </div>
          <progress max="100" value={job.progress_percent || 0} style={{width:"100%"}} />
        </div>
      ))}
      {jobs.some((job) => job.status === "FAILED") && (
        <>
          <div className="error" style={{marginTop:8,fontSize:13}}>
            {jobs.find(j => j.status === "FAILED")?.error || "La fuente no permitió terminar la preparación. Corrige la URL o confirma soporte Range."}
          </div>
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
  onNewMovie,
}: {
  session: Session;
  onNewMovie: () => void;
}) {
  const [items, setItems] = useState<AdminMovie[]>([]),
    [message, setMessage] = useState("Cargando películas..."),
    [editing, setEditing] = useState<AdminMovie | null>(null),
    [preview, setPreview] = useState<{
      item: AdminMovie;
      source: PreviewSource;
    } | null>(null),
    [deleting, setDeleting] = useState<AdminMovie | null>(null),
    [hardDeleting, setHardDeleting] = useState<AdminMovie | null>(null),
    [prepKick, setPrepKick] = useState<Record<string, number>>({});
  const load = () =>
    request<{ items: AdminMovie[] }>("/admin/movies", session)
      .then((result) => {
        setItems(result.items);
        setMessage("");
      })
      .catch((cause) =>
        setMessage(
          cause instanceof Error
            ? cause.message
            : "No se pudieron cargar las películas",
        ),
      );
  useEffect(() => {
    void load();
  }, [session]);
  const update = async (item: AdminMovie, changes: Record<string, unknown>) => {
    try {
      await request(`/admin/movies/${item.id}`, session, {
        method: "PATCH",
        body: JSON.stringify(changes),
      });
      await load();
      setMessage("Cambios guardados.");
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
      if (result.preparation?.queued_job_types.length) {
        setPrepKick((current) => ({ ...current, [item.id]: (current[item.id] || 0) + 1 }));
      }
      setMessage(
        result.status === "VALID"
          ? result.preparation?.artwork_preserved
            ? "Fuente validada. Portada existente conservada; generando fotogramas para adelantar."
            : `Fuente validada. HTTP ${result.http_status ?? "sin dato"}, ${result.latency_ms ?? 0} ms. Generando portada y fotogramas.`
          : result.http_status
            ? `La fuente respondió HTTP ${result.http_status}, pero no entregó un archivo MP4 o HLS válido.`
            : "Docker no pudo conectarse a la fuente. Para una prueba local usa una IP accesible desde Docker, no localhost.",
      );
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
      setMessage(result.artwork_preserved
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
        <strong>{items.length}</strong> películas registradas
      </div>
      <p className="feedback" aria-live="polite">
        {message}
      </p>
      {items.length === 0 && !message ? (
        <EmptyState
          title="Aún no hay películas"
          copy="Crea la primera película y agrega su fuente HLS o MP4."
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
                  {item.featured && <Status active label="Destacada" />}
                  {item.adult && <Status active label="Contenido adulto" />}
                </div>
                {readOnly && <small>Solo Super Admin puede modificar contenido adulto.</small>}
                <ProcessingStatus readOnly={readOnly} session={session} entityType="movies" entityId={item.id} onMessage={setMessage} kick={prepKick[item.id] || 0} />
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
                  disabled={readOnly}
                  onClick={() =>
                    void update(item, { published: !item.published })
                  }
                >
                  {item.published ? "Despublicar" : "Publicar"}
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
  role,
  onSave,
  onClose,
}: {
  item: AdminMovie;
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
    [adult, setAdult] = useState(item.adult),
    [genres, setGenres] = useState((item.genres ?? []).join(", ")),
    [poster, setPoster] = useState(item.poster_url ?? ""),
    [backdrop, setBackdrop] = useState(item.backdrop_url ?? ""),
    [trailer, setTrailer] = useState(item.trailer_url ?? ""),
    [source, setSource] = useState(""),
    [busy, setBusy] = useState(false);
  const readOnly = role !== "SUPER_ADMIN" && item.adult;
  useEffect(() => {
    dialog.current?.showModal();
    return () => dialog.current?.close();
  }, []);
  const save = async () => {
    if (readOnly) return;
    setBusy(true);
    try {
      const changes: Record<string, unknown> = {
        title,
        description,
        year,
        runtime_minutes: runtime,
        age_rating: age,
        ...(role === "SUPER_ADMIN" ? { adult } : {}),
        genres: genres
          .split(",")
          .map((x) => x.trim())
          .filter(Boolean),
        poster_url: poster,
        backdrop_url: backdrop,
        trailer_url: trailer,
      };
      if (source) {
        changes.playback_url = emulatorSourceUrl(source);
        changes.source_type = source.toLowerCase().endsWith(".m3u8")
          ? "HLS"
          : "MP4";
      }
      await onSave(changes);
    } finally {
      setBusy(false);
    }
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
        <Field label="Clasificación">
          <input value={age} onChange={(e) => setAge(e.target.value)} />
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
        <Field label="Trailer URL" wide>
          <input
            type="url"
            value={trailer}
            onChange={(e) => setTrailer(e.target.value)}
          />
        </Field>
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
      </div>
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
  const [items, setItems] = useState<Category[]>([]),
    [name, setName] = useState(""),
    [adult, setAdult] = useState(false),
    [order, setOrder] = useState(0),
    [creating, setCreating] = useState(false),
    [message, setMessage] = useState(""),
    [editing, setEditing] = useState<Category | null>(null),
    [deleting, setDeleting] = useState<Category | null>(null),
    [hardDeleting, setHardDeleting] = useState<Category | null>(null);
  const load = () =>
    request<{ items: Category[] }>("/admin/categories", session)
      .then((x) => {
        setItems(x.items);
        setMessage("");
      })
      .catch((e) =>
        setMessage(
          e instanceof Error
            ? e.message
            : "No se pudieron cargar las categorías",
        ),
      );
  useEffect(() => {
    void load();
  }, [session]);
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
      <p className="feedback" aria-live="polite">
        {message}
      </p>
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
function Channels({ session }: { session: Session }) {
  const [items, setItems] = useState<AdminChannel[]>([]),
    [categories, setCategories] = useState<Category[]>([]),
    [name, setName] = useState(""),
    [category, setCategory] = useState(""),
    [adult, setAdult] = useState(false),
    [url, setURL] = useState(""),
    [logo, setLogo] = useState(""),
    [thumbnailInterval, setThumbnailInterval] = useState(30),
    [creating, setCreating] = useState(false),
    [message, setMessage] = useState(""),
    [editing, setEditing] = useState<AdminChannel | null>(null),
    [preview, setPreview] = useState<{
      item: AdminChannel;
      source: PreviewSource;
    } | null>(null),
    [deleting, setDeleting] = useState<AdminChannel | null>(null),
    [hardDeleting, setHardDeleting] = useState<AdminChannel | null>(null);
  const inheritedAdult = categories.find((item) => item.id === category)?.adult ?? false;
  const load = async () => {
    try {
      const [cats, channels] = await Promise.all([
        request<{ items: Category[] }>("/admin/categories", session),
        request<{ items: AdminChannel[] }>("/admin/channels", session),
      ]);
      setCategories(cats.items);
      setCategory((current) => current || cats.items.find((item) => session.role === "SUPER_ADMIN" || !item.adult)?.id || "");
      setItems(channels.items);
      setMessage("");
    } catch (e) {
      setMessage(e instanceof Error ? e.message : "No se pudo cargar");
    }
  };
  useEffect(() => {
    void load();
  }, [session]);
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
	  const validation = await request<{ status: string }>(`/admin/channels/${created.id}/validate-source`, session, { method: "POST" });
      setName("");
      setURL("");
      setLogo("");
      setAdult(false);
      setCreating(false);
      await load();
	  setMessage(validation.status === "VALID" ? "Canal guardado y señal validada. Ya puedes publicarlo." : "Canal guardado como borrador; revisa la URL porque la señal no pudo validarse.");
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
      const result = await request<{
        status: string;
        http_status?: number;
        latency_ms?: number;
      }>(`/admin/channels/${x.id}/validate-source`, session, {
        method: "POST",
      });
      await load();
      setMessage(
        result.status === "VALID"
          ? `Fuente validada. HTTP ${result.http_status ?? "sin dato"}, ${result.latency_ms ?? 0} ms.`
          : result.http_status
            ? `La señal respondió HTTP ${result.http_status}, pero no entregó un manifiesto HLS válido.`
            : "Docker no pudo conectarse a la señal. Revisa que la URL sea accesible desde el backend.",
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
    <section className="content-page">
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
          <Field label="Categoría">
            <select
              value={category}
              onChange={(e) => setCategory(e.target.value)}
            >
              {categories.map((x) => (
                <option value={x.id} key={x.id} disabled={session.role !== "SUPER_ADMIN" && x.adult}>
                  {x.name}
                </option>
              ))}
            </select>
          </Field>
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
      <p className="feedback" aria-live="polite">
        {message}
      </p>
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
          const readOnly = session.role !== "SUPER_ADMIN" && (x.adult || !!categories.find((category) => category.id === x.category_id)?.adult);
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
                {categories.find((c) => c.id === x.category_id)?.name ??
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
                {(x.adult || categories.find((item) => item.id === x.category_id)?.adult) && <Status active label="Contenido adulto" />}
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
          categories={categories}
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
  categories,
  onSave,
  onClose,
}: {
  item: AdminChannel;
  role: string;
  categories: Category[];
  onSave: (changes: Record<string, unknown>) => Promise<void>;
  onClose: () => void;
}) {
  const dialog = useRef<HTMLDialogElement>(null),
    [name, setName] = useState(item.name),
    [category, setCategory] = useState(item.category_id),
    [age, setAge] = useState(item.age_rating),
    [adult, setAdult] = useState(item.adult),
    [logo, setLogo] = useState(item.logo_url ?? ""),
    [priority, setPriority] = useState(item.priority),
    [thumbnailInterval, setThumbnailInterval] = useState(item.thumbnail_interval_minutes || 30),
    [source, setSource] = useState("");
  const inheritedAdult = categories.find((item) => item.id === category)?.adult ?? false;
  const readOnly = role !== "SUPER_ADMIN" && (item.adult || inheritedAdult || !!categories.find((category) => category.id === item.category_id)?.adult);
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
        <Field label="Categoría">
          <select
            value={category}
            onChange={(e) => setCategory(e.target.value)}
          >
            {categories.map((x) => (
              <option value={x.id} key={x.id} disabled={role !== "SUPER_ADMIN" && x.adult}>
                {x.name}
              </option>
            ))}
          </select>
        </Field>
        <Field label="Clasificación">
          <input value={age} onChange={(e) => setAge(e.target.value)} />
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
  id: string;
  title: string;
  description: string;
  year: number;
  age_rating: string;
  adult: boolean;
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
  season_number: number;
  title: string;
  order: number;
};
type AdminEpisode = {
  id: string;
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
function episodeFromURL(value: string, fallbackNumber: number) {
  const decoded = decodeURIComponent(value.split("/").pop() || "");
  const match = decoded.match(/S\d{1,2}E(\d{1,3})/i);
  const number = match ? Number(match[1]) : fallbackNumber;
  const title = decoded
    .replace(/\.[a-z0-9]+$/i, "")
    .replace(/^\d+[-_. ]*/, "")
    .replace(/S\d{1,2}E\d{1,3}/i, "")
    .replace(/[-_.]+/g, " ")
    .trim();
  return { number, title: title || `Episodio ${number}` };
}
function SeriesAdmin({ session }: { session: Session }) {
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
    [seriesGenres, setSeriesGenres] = useState(""),
    [seriesCast, setSeriesCast] = useState(""),
    [seriesDirector, setSeriesDirector] = useState(""),
    [seriesPoster, setSeriesPoster] = useState(""),
    [seriesBackdrop, setSeriesBackdrop] = useState(""),
    [creatingSeries, setCreatingSeries] = useState(false),
    [seasonNumber, setSeasonNumber] = useState(1),
    [episodeNumber, setEpisodeNumber] = useState(1),
    [episodeTitle, setEpisodeTitle] = useState(""),
    [source, setSource] = useState(""),
    [introStart, setIntroStart] = useState(0),
    [introEnd, setIntroEnd] = useState(0),
    [credits, setCredits] = useState(0),
    [bulkSources, setBulkSources] = useState(""),
    [bulkBusy, setBulkBusy] = useState(false),
    [message, setMessage] = useState(""),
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
  const selection = useRef({ seriesId: "", seasonId: "", seasonsRequest: 0, episodesRequest: 0 });
  const selectSeason = (id: string) => {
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
  const loadSeries = () =>
    request<{ items: AdminSeries[] }>("/admin/series", session)
      .then((x) => {
        setSeries(x.items);
        selectSeries(
          x.items.some((s) => s.id === selection.current.seriesId)
            ? selection.current.seriesId
            : x.items[0]?.id || "",
        );
      })
      .catch((e) =>
        setMessage(
          e instanceof Error ? e.message : "No se cargaron las series",
        ),
      );
  const readOnly = session.role !== "SUPER_ADMIN" && !!series.find((item) => item.id === seriesId)?.adult;
  const loadSeasons = async (id: string) => {
    if (!id || id !== selection.current.seriesId) return;
    const requestId = ++selection.current.seasonsRequest;
    try {
      const x = await request<{ items: AdminSeason[] }>(`/admin/series/${id}/seasons`, session);
      if (id !== selection.current.seriesId || requestId !== selection.current.seasonsRequest) return;
      setSeasons(x.items);
      selectSeason(
        x.items.some((season) => season.id === selection.current.seasonId)
          ? selection.current.seasonId
          : x.items[0]?.id || "",
      );
    } catch (error) {
      if (id !== selection.current.seriesId || requestId !== selection.current.seasonsRequest) return;
      setMessage(error instanceof Error ? error.message : "No se cargaron las temporadas");
    }
  };
  const loadEpisodes = async (id: string) => {
    if (!id || id !== selection.current.seasonId) return;
    const requestId = ++selection.current.episodesRequest;
    try {
      const x = await request<{ items: AdminEpisode[] }>(`/admin/seasons/${id}/episodes`, session);
      if (id !== selection.current.seasonId || requestId !== selection.current.episodesRequest) return;
      setEpisodes(x.items);
    } catch (error) {
      if (id !== selection.current.seasonId || requestId !== selection.current.episodesRequest) return;
      setMessage(error instanceof Error ? error.message : "No se cargaron los episodios");
    }
  };
  useEffect(() => {
    void loadSeries();
  }, [session]);
  useEffect(() => {
    void loadSeasons(seriesId);
  }, [seriesId]);
  useEffect(() => {
    void loadEpisodes(seasonId);
  }, [seasonId]);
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
    try {
      const detail = await request<MetadataSeries>(`/admin/metadata/series/${encodeURIComponent(item.provider_id)}`, session);
      setSelectedSeriesMetadata(detail);
      setSeriesTitle(detail.title);
      setSeriesDescription(detail.description || "");
      setSeriesYear(detail.year || 0);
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
      setMessage(error instanceof Error ? error.message : "No se pudo cargar la ficha");
    }
  };
  const createSeries = async () => {
    if (!seriesTitle.trim())
      return setMessage("Escribe el título de la serie.");
    try {
      const created = await request<AdminSeries>("/admin/series", session, {
        method: "POST",
        body: JSON.stringify({
          metadata_id: selectedSeriesMetadata?.provider_id,
          title: seriesTitle,
          ...(session.role === "SUPER_ADMIN" ? { adult } : {}),
          description: seriesDescription,
          year: seriesYear,
          genres: seriesGenres.split(",").map((value) => value.trim()).filter(Boolean),
          cast: seriesCast.split(",").map((value) => value.trim()).filter(Boolean),
          director: seriesDirector,
          poster_url: seriesPoster,
          backdrop_url: seriesBackdrop,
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
      selectSeason(result.id); // auto-select new season and show editor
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
  const createEpisode = async () => {
    if (!seasonId || !episodeTitle.trim() || !source.trim())
      return setMessage("Completa temporada, título y URL del episodio.");
    try {
      const playback = emulatorSourceUrl(source);
      const created = await request<AdminEpisode>(`/admin/seasons/${seasonId}/episodes`, session, {
        method: "POST",
        body: JSON.stringify({
          episode_number: episodeNumber,
          title: episodeTitle,
          playback_url: playback,
          source_type: playback.toLowerCase().endsWith(".m3u8") ? "HLS" : "MP4",
          intro_start_seconds: introStart,
          intro_end_seconds: introEnd,
          credits_start_seconds: credits,
          order: episodeNumber,
          publish: false,
        }),
      });
      const validation = await request<SourceValidationResult>(`/admin/episodes/${created.id}/validate-source`, session, { method: "POST" });
      setEpisodeTitle("");
      setSource("");
      await loadEpisodes(seasonId);
      if (hasQueuedPreparation(validation)) {
        setPrepKick((current) => ({ ...current, [created.id]: (current[created.id] || 0) + 1 }));
      }
      setMessage(sourcePreparationMessage(
        validation,
        "Episodio guardado y fuente validada",
        "Episodio guardado, pero la fuente no se pudo validar. Corrige el enlace antes de publicarlo.",
      ));
    } catch (e) {
      setMessage(
        e instanceof Error ? e.message : "No se pudo crear el episodio",
      );
    }
  };
  const createEpisodesBulk = async () => {
    if (!seasonId) return;
    const urls = bulkSources.split(/\r?\n/).map((value) => value.trim()).filter(Boolean);
    if (!urls.length) return setMessage("Pega al menos una URL, una por línea.");
    setBulkBusy(true);
    setMessage(`Preparando ${urls.length} episodios…`);
    let createdCount = 0;
    let failedCount = 0;
    let invalidCount = 0;
    let queuedCount = 0;
    try {
      for (let start = 0; start < urls.length; start += 3) {
        const batch = urls.slice(start, start + 3);
        const results = await Promise.allSettled(batch.map(async (url, offset) => {
          const playback = emulatorSourceUrl(url);
          const inferred = episodeFromURL(playback, start + offset + 1);
        const created = await request<AdminEpisode>(`/admin/seasons/${seasonId}/episodes`, session, {
            method: "POST",
            body: JSON.stringify({ episode_number: inferred.number, title: inferred.title, playback_url: playback, source_type: playback.toLowerCase().endsWith(".m3u8") ? "HLS" : "MP4", publish: false, order: inferred.number }),
          });
          const validation = await request<SourceValidationResult>(`/admin/episodes/${created.id}/validate-source`, session, { method: "POST" });
          return { created, validation };
        }));
        createdCount += results.filter((result) => result.status === "fulfilled").length;
        failedCount += results.filter((result) => result.status === "rejected").length;
        results.forEach((result) => {
          if (result.status !== "fulfilled") return;
          if (result.value.validation.status !== "VALID") invalidCount++;
          if (hasQueuedPreparation(result.value.validation)) queuedCount++;
        });
        setMessage(`Procesados ${Math.min(start + batch.length, urls.length)} de ${urls.length}…`);
      }
      setBulkSources("");
      await loadEpisodes(seasonId);
      setMessage(
        `${createdCount} episodios agregados` +
          `${queuedCount ? `; ${queuedCount} enviados a preparación` : ""}` +
          `${invalidCount || failedCount ? `; ${invalidCount + failedCount} necesitan revisión` : ""}.`,
      );
    } finally {
      setBulkBusy(false);
    }
  };
  const detectSeasonIntros = async () => {
    if (!seasonId) return;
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
      if (result.preparation?.queued_job_types.length) {
        setPrepKick((current) => ({ ...current, [x.id]: (current[x.id] || 0) + 1 }));
      }
      setMessage(
        result.status === "VALID"
          ? result.preparation?.artwork_preserved
            ? "Fuente del episodio validada. Portada existente conservada; se generan fotogramas."
            : "Fuente del episodio validada. Se generan portada y fotogramas."
          : "El backend no pudo acceder o reconocer la fuente del episodio.",
      );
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
          ? result.artwork_preserved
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
      <p className="feedback" aria-live="polite">
        {message}
      </p>
      <div className="workspace-grid">
        <section className="workspace-panel">
          <h3>1. Elige una serie</h3>
          {series.length === 0 && (
            <EmptyState
              title="Aún no hay series"
              copy="Crea una serie para añadir temporadas y episodios."
              action="Crear serie"
              onAction={() => setCreatingSeries(true)}
            />
          )}
          <div className="selection-list">
            {series.map((x) => (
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
          <h3>2. Temporadas</h3>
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
            {seasons.map((x) => (
              <button
                className={seasonId === x.id ? "selected" : ""}
                onClick={() => selectSeason(x.id)}
                key={x.id}
              >
                <span>{x.title || `Temporada ${x.season_number}`}</span>
                <small>{episodes.length} episodios visibles</small>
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
                  <ProcessingStatus readOnly={readOnly} session={session} entityType="episodes" entityId={x.id} onMessage={setMessage} kick={prepKick[x.id] || 0} />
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
                    disabled={readOnly}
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
    [episodes, setEpisodes] = useState(initialEpisodes),
    [newEpisodeNumber, setNewEpisodeNumber] = useState(() => Math.max(0, ...initialEpisodes.map((episode) => episode.episode_number)) + 1 || 1),
    [newEpisodeTitle, setNewEpisodeTitle] = useState(""),
    [newEpisodeUrl, setNewEpisodeUrl] = useState(""),
    [prepKick, setPrepKick] = useState<Record<string, number>>({});
  useEffect(() => {
    dialog.current?.showModal();
    return () => dialog.current?.close();
  }, []);
  const addEpisodeInDialog = async () => {
    const playback = newEpisodeUrl.trim() ? emulatorSourceUrl(newEpisodeUrl) : "";
    const existing = episodes.find((episode) => episode.episode_number === newEpisodeNumber);
    if (existing) {
      if (!playback) {
        onMessage("Ese número ya existe. Pega el enlace HLS/MP4 para rellenarlo.");
        return;
      }
      try {
        const validation = await onEpisodeSave(existing, {
          playback_url: playback,
          source_type: playback.toLowerCase().endsWith(".m3u8") ? "HLS" : "MP4",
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
      const created = await request<AdminEpisode>(`/admin/seasons/${item.id}/episodes`, session, {
        method: "POST",
        body: JSON.stringify({
          episode_number: newEpisodeNumber,
          title: newEpisodeTitle,
          playback_url: playback,
          source_type: playback ? (playback.toLowerCase().endsWith(".m3u8") ? "HLS" : "MP4") : "",
          publish: false,
        }),
      });
      let validation: SourceValidationResult | undefined;
      if (playback) {
        validation = await request<SourceValidationResult>(`/admin/episodes/${created.id}/validate-source`, session, { method: "POST" });
        if (hasQueuedPreparation(validation)) {
          setPrepKick((current) => ({ ...current, [created.id]: (current[created.id] || 0) + 1 }));
        }
      }
      setNewEpisodeTitle("");
      setNewEpisodeUrl("");
      setNewEpisodeNumber(newEpisodeNumber + 1);
      setEpisodes([...episodes, created].sort((a, b) => a.episode_number - b.episode_number));
      onMessage(
        playback && validation
          ? sourcePreparationMessage(
              validation,
              "Episodio añadido y fuente validada",
              "Episodio añadido, pero la fuente no se pudo validar. Corrige el enlace antes de publicarlo.",
            )
          : "Episodio añadido sin enlace.",
      );
    } catch (e) {
      onMessage(e instanceof Error ? e.message : "No se pudo añadir el episodio");
    }
  };
  const saveEpisodeNumber = async (episode: AdminEpisode, value: number) => {
    if (!Number.isFinite(value) || value < 0 || value === episode.episode_number) return;
    await onEpisodeSave(episode, { episode_number: value, order: value });
    setEpisodes((current) =>
      current
        .map((item) => (item.id === episode.id ? { ...item, episode_number: value, order: value } : item))
        .sort((a, b) => a.episode_number - b.episode_number),
    );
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
      <h3>Episodios de esta temporada ({episodes.length})</h3>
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
                <ProcessingStatus session={session} entityType="episodes" entityId={ep.id} onMessage={onMessage} kick={prepKick[ep.id] || 0} />
              </td>
              <td style={{padding:"10px 8px",fontSize:"13px",color:"var(--muted)"}}>{ep.source_status === "MISSING" ? "Sin enlace" : "Enlace configurado (protegido)"}</td>
              <td style={{padding:"10px 8px",fontSize:"13px"}}>{ep.intro_start_seconds || 0}s – {ep.intro_end_seconds || 0}s</td>
              <td style={{padding:"10px 8px",fontSize:"13px"}}>{ep.credits_start_seconds || "pendiente"}</td>
              <td style={{padding:"10px 8px"}}>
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
        <Field label="URL HLS o MP4 (opcional)" wide>
          <input type="url" value={newEpisodeUrl} onChange={e => setNewEpisodeUrl(e.target.value)} placeholder="https://...m3u8" />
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
  role,
  onSave,
  onClose,
}: {
  item: AdminSeries;
  role: string;
  onSave: (x: Record<string, unknown>) => Promise<void>;
  onClose: () => void;
}) {
  const dialog = useRef<HTMLDialogElement>(null),
    [title, setTitle] = useState(item.title),
    [description, setDescription] = useState(item.description),
    [year, setYear] = useState(item.year),
    [age, setAge] = useState(item.age_rating),
    [adult, setAdult] = useState(item.adult),
    [poster, setPoster] = useState(item.poster_url ?? ""),
    [backdrop, setBackdrop] = useState(item.backdrop_url ?? "");
  const readOnly = role !== "SUPER_ADMIN" && item.adult;
  useEffect(() => {
    dialog.current?.showModal();
    return () => dialog.current?.close();
  }, []);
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
        <Field label="Clasificación">
          <input value={age} onChange={(e) => setAge(e.target.value)} />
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
      </div>
      <div className="modal-actions">
        <button className="button secondary" onClick={onClose}>
          Cancelar
        </button>
        <button
          className="button primary"
          disabled={readOnly}
          onClick={() =>
            void onSave({
              title,
              description,
              year,
              age_rating: age,
              ...(role === "SUPER_ADMIN" ? { adult } : {}),
              poster_url: poster,
              backdrop_url: backdrop,
            })
          }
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
    [source, setSource] = useState("");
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
      changes.source_type = source.toLowerCase().endsWith(".m3u8")
        ? "HLS"
        : "MP4";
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
        <Field label={item.source_status === "MISSING" ? "URL HLS o MP4" : "Reemplazar fuente (opcional)"} wide>
          <input
            type="url"
            value={source}
            onChange={(e) => setSource(e.target.value)}
            placeholder="https://...m3u8 o .mp4"
          />
        </Field>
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
  const [items, setItems] = useState<FeaturedItem[]>([]),
    [message, setMessage] = useState("Cargando contenido..."),
    [priorities, setPriorities] = useState<Record<string, number>>({});
  const load = () =>
    Promise.all([
      request<{ items: AdminMovie[] }>("/admin/movies", session),
      request<{ items: AdminSeries[] }>("/admin/series", session),
      request<{ items: AdminChannel[] }>("/admin/channels", session),
    ])
      .then(([m, s, c]) => {
        const next = [
          ...m.items.map((x) => ({ ...x, kind: "movies" as const })),
          ...s.items.map((x) => ({ ...x, kind: "series" as const })),
          ...c.items.map((x) => ({
            ...x,
            title: x.name,
            kind: "channels" as const,
          })),
        ]
          .filter((x) => x.published)
          .sort((a, b) => b.priority - a.priority);
        setItems(next);
        setPriorities(
          Object.fromEntries(
            next.map((x) => [`${x.kind}-${x.id}`, x.priority]),
          ),
        );
        setMessage("");
      })
      .catch((e) =>
        setMessage(
          e instanceof Error ? e.message : "No se pudieron cargar destacados",
        ),
      );
  useEffect(() => {
    void load();
  }, [session]);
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
    <section className="content-page">
      <div className="page-intro">
        <div>
          <h2>Contenido destacado</h2>
          <p>
            Elige qué contenido tendrá mayor visibilidad en las aplicaciones TV.
          </p>
        </div>
      </div>
      <p className="feedback" aria-live="polite">
        {message}
      </p>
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
function Administrators({ session }: { session: Session }) {
  const [items, setItems] = useState<AdminUser[]>([]),
    [username, setUsername] = useState(""),
    [password, setPassword] = useState(""),
    [role, setRole] = useState<AdminUser["role"]>("CONTENT_MANAGER"),
    [message, setMessage] = useState("");
  const load = () =>
    request<{ items: AdminUser[] }>("/admin/administrators", session)
      .then((x) => {
        setItems(x.items);
        setMessage("");
      })
      .catch((e) =>
        setMessage(
          e instanceof Error
            ? e.message
            : "No se pudieron cargar administradores",
        ),
      );
  useEffect(() => {
    void load();
  }, [session]);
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
            ? "Importa metadata, configura HLS/MP4 y publica sin exponer fuentes privadas a los clientes TV."
            : "El backend aún no expone el CRUD de esta sección. No se muestran datos simulados."}
        </p>
        {isMovies && <button onClick={onNewMovie}>Nueva película</button>}
      </div>
    </section>
  );
}

type ProfileTemplate = {
  id: string;
  slug: string;
  name: string;
  profile_type: "ADULT" | "KIDS";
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
  const [items, setItems] = useState<ProfileTemplate[]>([]);
  const [editing, setEditing] = useState<ProfileTemplate | null>(null);
  const [draft, setDraft] = useState(empty);
  const [busy, setBusy] = useState(true);
  const [error, setError] = useState("");
  const [message, setMessage] = useState("");
  const nameInput = useRef<HTMLInputElement>(null);
  const load = async () => {
    const result = await request<{ items: ProfileTemplate[] }>("/admin/profile-templates", session);
    setItems(result.items);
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
  const levels = draft.profile_type === "KIDS" ? [0, 7, 13, 16] : [0, 7, 13, 16, 18];
  return (
    <section className="content-page">
      <div className="page-intro">
        <div>
          <h2>Perfiles predefinidos</h2>
          <p>Configura las opciones disponibles al crear un perfil en la aplicación.</p>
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
              setDraft({ ...draft, profile_type, maturity_level: profile_type === "KIDS" && draft.maturity_level === 18 ? 7 : draft.maturity_level });
            }}>
              <option value="ADULT">Adulto</option>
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
      <p className="feedback" aria-live="polite">{message}</p>
      {!busy && !error && items.length === 0 && <p className="form-help">Aún no hay perfiles predefinidos. Crea el primero con el formulario.</p>}
      <div className="content-list">
        {items.map((item) => (
          <article className="content-row" key={item.id}>
            <div className="row-main">
              <strong>{item.name}</strong>
              <span>{item.profile_type === "KIDS" ? "Infantil" : "Adulto"} · {item.maturity_level === 0 ? "Todos" : `${item.maturity_level}+`} · Orden {item.display_order}</span>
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
    [ageRating, setAgeRating] = useState("ATP"),
    [adult, setAdult] = useState(false),
    [genres, setGenres] = useState(""),
    [poster, setPoster] = useState(""),
    [backdrop, setBackdrop] = useState(""),
    [trailer, setTrailer] = useState(""),
    [playbackURL, setPlaybackURL] = useState(""),
    [sourceType, setSourceType] = useState("HLS"),
    [message, setMessage] = useState(""),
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
    setAgeRating(item.age_rating || "ATP");
    setGenres(item.genres.join(", "));
    setPoster(item.poster_url || "");
    setBackdrop(item.backdrop_url || "");
  };
  const choose = async (item: MetadataMovie) => {
    applyMetadata(item);
    setMessage("Cargando ficha completa…");
    try {
      const detail = await request<MetadataMovie>(
        `/admin/metadata/movies/${encodeURIComponent(item.provider_id)}`,
        session,
      );
      applyMetadata(detail);
      setMessage("Ficha cargada. Puedes corregir cualquier dato antes de guardar.");
    } catch (cause) {
      setMessage(cause instanceof Error ? cause.message : "No se pudo cargar la ficha completa");
    }
  };
  const save = async () => {
    if (!title.trim()) return setMessage("El título es obligatorio");
    if (!playbackURL.trim()) return setMessage("Agrega una URL HLS o MP4 para continuar");
    const sourceURL =
      sourceType === "MP4" ? emulatorSourceUrl(playbackURL) : playbackURL;
    if (sourceURL !== playbackURL) setPlaybackURL(sourceURL);
    setSaving(true);
    try {
      const created = await request<AdminMovie>("/admin/movies", session, {
        method: "POST",
        body: JSON.stringify({
          metadata_id: selected?.provider_id,
          title,
          description,
          year,
          runtime_minutes: runtime,
          age_rating: ageRating,
          ...(session.role === "SUPER_ADMIN" ? { adult } : {}),
          genres: genres
            .split(",")
            .map((x) => x.trim())
            .filter(Boolean),
          poster_url: poster,
          backdrop_url: backdrop,
          trailer_url: trailer,
          playback_url: sourceURL,
          source_type: sourceType,
          publish: false,
        }),
      });
      const validation = await request<SourceValidationResult>(
        `/admin/movies/${created.id}/validate-source`,
        session,
        { method: "POST" },
      );
      if (validation.status !== "VALID") {
        setMessage("La película se guardó como borrador, pero la fuente no está disponible. Corrígela desde la biblioteca.");
      }
      onDone();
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
          <li className={playbackURL ? "done" : ""}><b>3</b><span>Agregar video<small>HLS o MP4</small></span></li>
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
            Clasificación
            <input
              value={ageRating}
              onChange={(e) => setAgeRating(e.target.value)}
            />
          </label>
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
        <label>
          Trailer URL
          <input
            type="url"
            value={trailer}
            onChange={(e) => setTrailer(e.target.value)}
          />
        </label>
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
              <option>HLS</option>
              <option>MP4</option>
            </select>
          </label>
        </div>
        <div className="actions">
          <button disabled={saving} onClick={() => void save()}>{saving ? "Guardando y validando…" : "Guardar y preparar"}</button>
          <button className="secondary" onClick={onDone}>Cancelar</button>
        </div>
      </article>
      {message && <p className="error">{message}</p>}
    </section>
  );
}
function title(page: string) {
  return (
    (
      {
        dashboard: "Dashboard",
        movies: "Películas",
        "movies-new": "Nueva película",
        series: "Series",
        channels: "Canales",
        categories: "Categorías",
        featured: "Destacados",
        customers: "Clientes",
        administrators: "Administración",
        "profile-templates": "Perfiles predefinidos",
      } as Record<string, string>
    )[page] ?? "Tecnocable GO Admin"
  );
}
const Root = window.location.pathname === "/activate" ? DeviceActivation : App;
createRoot(document.getElementById("root")!).render(<Root />);
