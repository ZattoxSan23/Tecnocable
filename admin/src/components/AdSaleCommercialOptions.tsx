import type { Sale, Policy } from "../commercial";
import { rateSummary } from "../commercial";
import { commercialOptionsFor, profileCapSummary } from "../adCommercialOptions";
import { formatDuration } from "../advertising";

export function AdSaleCommercialOptions({ sale, policy, maxCap, disabled, onChange }: {
  sale: Sale; policy: Policy; maxCap: number; disabled: boolean; onChange: (value: Partial<Sale>) => void;
}) {
  const { showPace, editableCap } = commercialOptionsFor(sale.mode);
  const multipleHours = sale.allowed_hours?.length ? sale.allowed_hours.length > 1 : Date.parse(sale.ends_at) - Date.parse(sale.starts_at) > 3600000;
  return <section className="ad-commercial-options" aria-label="Condiciones comerciales">
    <h3>{sale.mode === "SHARE" ? "Precio y repetición" : "Precio y entrega"}</h3>
    <div className="ops-form">
      <label>Precio total acordado · S/
        <input type="number" min={0} step=".01" value={sale.price_minor / 100} disabled={disabled}
          onChange={e => onChange({ price_minor: Math.round(Number(e.target.value) * 100) })} />
        <small>Importe total de esta venta para todas las fechas elegidas. Cambiar días o partes no multiplica el precio.</small>
      </label>
      {editableCap ? <>
        <label>Máximo de apariciones por perfil en toda esta venta
          <select name="sale-cap" value={sale.per_profile_cap === 0 ? "none" : sale.per_profile_cap === 1 ? "once" : "n"} disabled={disabled}
            onChange={e => onChange({ per_profile_cap: e.target.value === "none" ? 0 : e.target.value === "once" ? 1 : 2 })}>
            <option value="none">Sin límite adicional</option>
            <option value="once">Una vez en toda la venta</option>
            <option value="n">Hasta N veces en toda la venta</option>
          </select>
        </label>
        {sale.per_profile_cap > 1 && <label>Veces por perfil en toda la venta
          <input type="number" min={2} max={maxCap} value={sale.per_profile_cap} disabled={disabled}
            onChange={e => onChange({ per_profile_cap: Number(e.target.value) })} />
        </label>}
      </> : null}
    </div>
    {!editableCap && <p>Cada perfil participa una vez en esta venta, aunque vuelva otro día.</p>}
    {editableCap && <p>{profileCapSummary(sale.mode, sale.per_profile_cap)}</p>}
    {editableCap && sale.per_profile_cap === 1 && multipleHours && <p className="notice">Un perfil que ya vio este anuncio no volverá a verlo durante las demás horas o días de esta venta.</p>}
    {editableCap && sale.per_profile_cap > 0 && <p className="form-help">El límite se comparte entre todos los dispositivos del perfil. Las apariciones pendientes pueden ocuparlo mientras se confirma el resultado.</p>}
    {sale.mode === "SHARE" && <p>Reparto según las participaciones reservadas de cada hora. La exclusividad también respeta el máximo por perfil.</p>}
    <p className="form-help">Se respeta siempre la frecuencia global: ahora, {formatDuration(policy.interval_seconds)} de reproducción entre oportunidades.</p>
    {sale.mode === "IMPRESSIONS" && sale.per_profile_cap === 1 && <p className="form-help">Con una aparición por perfil necesitarás perfiles distintos para completar la meta.</p>}
    {showPace && <details className="ad-commercial-pace"><summary>Entrega de la meta · {sale.pace === "EVEN" ? "avance progresivo" : "cuanto antes"}</summary>
      <label>Entrega de la meta
        <select name="sale-pace" value={sale.pace} disabled={disabled} onChange={e => onChange({ pace: e.target.value })}>
          <option value="ASAP">Buscar completar la meta cuanto antes</option>
          <option value="EVEN">Limitar el avance progresivamente durante el periodo</option>
        </select>
      </label>
      <p className="form-help">{sale.pace === "EVEN" ? "El tope de entrega aumenta entre el inicio y el final del periodo. Las franjas determinan cuándo puede mostrarse. No asegura la misma cantidad en cada hora ni completar la meta." : "Se buscan oportunidades aptas desde el inicio, respetando horario, frecuencia y máximo por perfil. La entrega termina al completar la meta o vencer el plazo."}</p>
    </details>}
    <p className="form-help">{rateSummary(sale)}. Guardar el importe no cobra ni emite un comprobante.</p>
  </section>;
}
