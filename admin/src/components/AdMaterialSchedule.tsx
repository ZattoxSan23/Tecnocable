import type { Campaign } from "../commercial";
import { limaTime } from "../analytics";
import { hasMaterialScheduleLimits } from "../advertising";
export function AdMaterialSchedule({
  campaign,
  onEdit,
}: {
  campaign: Campaign;
  onEdit?: () => void;
}) {
  const days = Array.isArray(campaign.active_days)
    ? (campaign.active_days as number[])
    : [];
  const limited = hasMaterialScheduleLimits({
    starts_at: typeof campaign.starts_at === "string" ? campaign.starts_at : undefined,
    ends_at: typeof campaign.ends_at === "string" ? campaign.ends_at : undefined,
    active_days: days,
    daily_start_minute: Number(campaign.daily_start_minute ?? 0),
    daily_end_minute: Number(campaign.daily_end_minute ?? 1440),
  });
  const time = (value: unknown) => {
    const minutes = Number(value);
    return `${String(Math.floor(minutes / 60)).padStart(2, "0")}:${String(minutes % 60).padStart(2, "0")}`;
  };
  return (
    <section aria-label="Horario real del material">
      <h4>Disponibilidad de la imagen</h4>
      {limited ? <p>
        Límite adicional: {campaign.starts_at ? `desde ${limaTime(String(campaign.starts_at))}` : "sin inicio fijo"}
        {" · "}{campaign.ends_at ? `hasta ${limaTime(String(campaign.ends_at))}` : "sin fin fijo"}
        {" · "}{days.length ? days.map((day) => ["Domingo", "Lunes", "Martes", "Miércoles", "Jueves", "Viernes", "Sábado"][day]).join(", ") : "todos los días"}
        {" · "}{time(campaign.daily_start_minute ?? 0)}–{time(campaign.daily_end_minute ?? 1440)}.
      </p> : <p>La imagen no limita fechas ni horas. Elige el calendario de esta venta abajo.</p>}
      {limited && <p>Esta venta antigua conserva límites propios de la imagen. Para usar otro calendario, inicia una venta nueva con la misma imagen.</p>}
      {onEdit && (
        <button type="button" onClick={onEdit}>
          Editar horario del material
        </button>
      )}
    </section>
  );
}
