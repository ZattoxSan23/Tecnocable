import { useCallback, useEffect, useState } from "react";

export type ActionFeedback = {
  scope: string;
  state: "pending" | "success" | "warning" | "error";
  title: string;
};

const FEEDBACK_EVENT = "tcgo-action-feedback";
const CLEAR_FEEDBACK_EVENT = "tcgo-action-feedback-clear";

export function classifyMessage(message: string): ActionFeedback["state"] {
  if (/^(configuración guardada|cambios revisados y guardados)/i.test(message)) return "success";
  if (/^(cargando|guardando|subiendo|preparando|procesando|generando|verificando|analizando|buscando|consultando|solicitud recibida)/i.test(message)) return "pending";
  if (/^(no se|no pudimos|falló|error|resource not found|failed|network|la sesión venció|el servidor no|el contenido ya no|la imagen ya no)/i.test(message)) return "error";
  if (/^(escribe|completa|revisa|selecciona|elige|confirma|espera|falta|no hay|debes|ajusta|recorta|sube|solo |el |la |esta |los gif)/i.test(message)) return "warning";
  if (/^(se |\d+ imágenes |categoría |canal |serie |temporada |episodio |película |contenido |orden |imagen |banner |gif |publicidad |activación |horario |fechas |material |perfil |ficha |recorte )/i.test(message)) return "success";
  return "warning";
}

export function actionRequestLabels(path: string, method: string): { pending: string; success: string } {
  if (path.startsWith("/admin/ad-assets") && method === "POST") {
    return { pending: "Subiendo banner al servidor…", success: "Banner recibido por el servidor." };
  }
  if (path.startsWith("/admin/ads/orders/check")) return { pending: "Comprobando la venta publicitaria…", success: "Comprobación de venta recibida del servidor." };
  if (path.includes("/schedule/preview")) return { pending: "Preparando vista del nuevo horario…", success: "Vista del nuevo horario preparada." };
  if (path.includes("/withdraw")) return { pending: "Cancelando venta publicitaria…", success: "Cancelación de venta confirmada por el servidor." };
  const object = path.startsWith("/admin/ads/orders") ? "venta publicitaria"
    : path.startsWith("/admin/ads/bookings") ? "reserva"
    : path.startsWith("/admin/ads/delivery-policy") ? "frecuencia de anuncios"
    : path.startsWith("/admin/ads/business-settings") ? "configuración comercial"
    : path.startsWith("/admin/ads/") || path === "/admin/ads" ? "publicidad"
    : path.startsWith("/admin/movies") ? "película"
    : path.startsWith("/admin/series") ? "serie"
    : path.startsWith("/admin/channels") ? "canal"
    : path.startsWith("/admin/categories") ? "categoría"
    : path.startsWith("/admin/profile-templates") ? "perfil"
    : "cambio";
  if (method === "DELETE") {
    const past = object === "canal" || object === "perfil" || object === "cambio" ? "eliminado" : "eliminada";
    return { pending: `Eliminando ${object}…`, success: `${object[0].toUpperCase()}${object.slice(1)} ${past} del servidor.` };
  }
  if (method === "POST") return { pending: `Enviando ${object} al servidor…`, success: `El servidor confirmó ${object}.` };
  return { pending: `Guardando ${object}…`, success: `El servidor confirmó los cambios de ${object}.` };
}

export function reduceFeedback(current: ActionFeedback[], incoming: ActionFeedback): ActionFeedback[] {
  const persistent = current.filter((item) => item.scope !== incoming.scope && (item.state === "error" || item.state === "warning"));
  const distinct = incoming.state === "error"
    ? persistent.filter((item) => !item.title.includes(incoming.title) && !incoming.title.includes(item.title))
    : persistent;
  return [...distinct, incoming];
}

export function publishFeedback(feedback: ActionFeedback): void {
  window.dispatchEvent(new CustomEvent<ActionFeedback>(FEEDBACK_EVENT, { detail: feedback }));
}

export function clearFeedback(scope: string): void {
  window.dispatchEvent(new CustomEvent<string>(CLEAR_FEEDBACK_EVENT, { detail: scope }));
}

export function useActionMessage(scope: string) {
  const [message, setMessageState] = useState("");
  const setMessage = useCallback((value: string) => {
    setMessageState(value);
    if (value) publishFeedback({ scope, state: classifyMessage(value), title: value });
  }, [scope]);
  return [message, setMessage] as const;
}

export function ActionFeedbackViewport() {
  const [feedbacks, setFeedbacks] = useState<ActionFeedback[]>([]);
  useEffect(() => {
    const listener = (event: Event) => {
      setFeedbacks((current) => reduceFeedback(current, (event as CustomEvent<ActionFeedback>).detail));
    };
    const clear = (event: Event) => {
      const scope = (event as CustomEvent<string>).detail;
      setFeedbacks((current) => current.filter((item) => item.scope !== scope));
    };
    window.addEventListener(FEEDBACK_EVENT, listener);
    window.addEventListener(CLEAR_FEEDBACK_EVENT, clear);
    return () => {
      window.removeEventListener(FEEDBACK_EVENT, listener);
      window.removeEventListener(CLEAR_FEEDBACK_EVENT, clear);
    };
  }, []);
  useEffect(() => {
    const latest = feedbacks.at(-1);
    if (!latest || latest.state !== "success") return;
    const timer = window.setTimeout(() => setFeedbacks((current) => current.filter((item) => item !== latest)), 6000);
    return () => window.clearTimeout(timer);
  }, [feedbacks]);
  if (!feedbacks.length) return null;
  return <div className="action-feedback-stack">
    {feedbacks.map((feedback) => <div key={feedback.scope} className={`action-feedback action-feedback--${feedback.state}`}
      role={feedback.state === "error" ? "alert" : "status"} aria-busy={feedback.state === "pending"} aria-atomic="true">
      <span className="action-feedback__marker" aria-hidden="true">{feedback.state === "success" ? "✓" : feedback.state === "error" ? "!" : feedback.state === "warning" ? "!" : "…"}</span>
      <p>{feedback.title}</p>
      {feedback.state !== "pending" && <button type="button" onClick={() => setFeedbacks((current) => current.filter((item) => item !== feedback))} aria-label={`Cerrar aviso: ${feedback.title}`}>×</button>}
    </div>)}
  </div>;
}
