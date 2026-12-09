import { describe, expect, it } from "vitest";
import { describeAdAction, helpKeyForControl } from "./adActionHelp";

describe("ayuda de acciones publicitarias", () => {
  it("distingue material, venta y reserva de una vista confirmada", () => {
    expect(describeAdAction("saveDraft").before).toContain("no muestra anuncios");
    expect(describeAdAction("bookHours").before).toContain("no activa");
    expect(describeAdAction("bookHours").before).toContain("ni equivale a una vista confirmada");
    expect(describeAdAction("activateSale").before).toContain("no garantiza");
  });

  it("explica las consecuencias de acciones que afectan acuerdos", () => {
    expect(describeAdAction("pauseSale").before).toContain("Conserva las reservas");
    expect(describeAdAction("cancelSale").before).toContain("libera las reservas futuras");
    expect(describeAdAction("savePolicy").before).toContain("toda la plataforma");
    expect(describeAdAction("saveTemplates").before).toContain("ventas futuras");
    expect(describeAdAction("exportResults").before).toContain("último corte consultado");
  });

  it("identifica controles de horario sin jerga técnica", () => {
    expect(helpKeyForControl("Editar horario del material")).toBe("editMaterialSchedule");
    expect(helpKeyForControl("Ir a la fecha del material")).toBe("editMaterialSchedule");
    expect(helpKeyForControl("Guardar borrador y reservar")).toBe("bookHours");
    expect(helpKeyForControl("Guardar material y volver")).toBe("saveMaterial");
    expect(helpKeyForControl("Siguiente")).toBe("nextStep");
  });
});
