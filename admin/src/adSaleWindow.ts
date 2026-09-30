import { limaTime } from "./analytics";

export function materialDateIssue(
  material: Record<string, unknown>,
  saleStart: string,
  saleEnd: string,
): string {
  const start = Date.parse(saleStart);
  const end = Date.parse(saleEnd);
  const materialEnd = material.ends_at ? Date.parse(String(material.ends_at)) : NaN;
  const materialStart = material.starts_at ? Date.parse(String(material.starts_at)) : NaN;
  if (Number.isFinite(materialEnd) && start >= materialEnd)
    return `Esta venta antigua usa una imagen que vence el ${limaTime(String(material.ends_at))}. Para vender después, inicia otra venta con la misma imagen y elige allí las nuevas fechas.`;
  if (Number.isFinite(materialStart) && end <= materialStart)
    return `Esta venta antigua usa una imagen disponible desde el ${limaTime(String(material.starts_at))}. Ajusta las fechas de esta venta o inicia una nueva con la misma imagen.`;
  return "";
}
