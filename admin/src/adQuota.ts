export function quotaBalance(sale: { goal: number; confirmed?: number; reserved?: number; uncertain?: number }) {
  const confirmed = sale.confirmed ?? 0;
  const reserved = sale.reserved ?? 0;
  return {
    remaining: Math.max(0, sale.goal - confirmed),
    availableToAssign: Math.max(0, sale.goal - confirmed - reserved),
    pending: reserved,
    uncertain: sale.uncertain ?? 0,
  };
}

export function saleDeliveryBrief(sale: { status: string; starts_at: string; ends_at: string; goal: number; confirmed?: number }, at = new Date().toISOString()) {
  if (sale.status === "DRAFT") return "Borrador · sin entrega";
  if (sale.status === "PAUSED") return "Pausada · sin nuevas entregas";
  if (sale.status === "CANCELED") return "Cancelada · resultados conservados";
  if (sale.goal > 0 && (sale.confirmed ?? 0) >= sale.goal) return "Meta completada";
  if (Date.parse(at) >= Date.parse(sale.ends_at)) {
    const pending = Math.max(0, sale.goal - (sale.confirmed ?? 0));
    return sale.goal > 0 ? `Venció con ${pending} apariciones pendientes` : "Franja vencida · revisar resultados";
  }
  if (Date.parse(at) < Date.parse(sale.starts_at)) return "Programada · sin entrega aún";
  return sale.confirmed ? "En curso · con apariciones confirmadas" : "En curso · aparición aún no confirmada";
}
