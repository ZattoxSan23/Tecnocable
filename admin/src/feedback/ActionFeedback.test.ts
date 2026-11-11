import { describe, expect, it } from "vitest";
import { actionRequestLabels, classifyMessage, reduceFeedback, type ActionFeedback } from "./ActionFeedback";

const pending: ActionFeedback = { scope: "ads", state: "pending", title: "Subiendo GIF animado…" };

describe("action feedback", () => {
  it("replaces progress with the result in the same operation", () => {
    const success = { scope: "ads", state: "success" as const, title: "GIF animado cargado." };
    expect(reduceFeedback([pending], success)).toEqual([success]);
  });

  it("preserves a newer operation when an older one ends", () => {
    expect(reduceFeedback([{ scope: "profiles", state: "pending", title: "Guardando perfil…" }],
      { scope: "ads", state: "success", title: "Banner guardado." })).toEqual([{ scope: "ads", state: "success", title: "Banner guardado." }]);
  });

  it("retains an unresolved error from another action", () => {
    const previous: ActionFeedback = { scope: "profile-save", state: "error", title: "No se pudo guardar el perfil." };
    expect(reduceFeedback([previous], pending)).toEqual([previous, pending]);
  });

  it("labels progress, validation, failure and success distinctly", () => {
    expect(classifyMessage("Subiendo GIF animado…")).toBe("pending");
    expect(classifyMessage("Escribe un nombre para la campaña.")).toBe("warning");
    expect(classifyMessage("No se pudo guardar el banner.")).toBe("error");
    expect(classifyMessage("Banner guardado como borrador.")).toBe("success");
    expect(classifyMessage("Configuración guardada.")).toBe("success");
    expect(classifyMessage("Resource not found")).toBe("error");
    expect(classifyMessage("El servidor no creó las imágenes de prueba.")).toBe("error");
    expect(classifyMessage("Respuesta inesperada del servidor")).toBe("warning");
  });

  it("names a server mutation with its object and confirmed result", () => {
    expect(actionRequestLabels("/admin/ad-assets", "POST")).toEqual({
      pending: "Subiendo banner al servidor…", success: "Banner recibido por el servidor.",
    });
    expect(actionRequestLabels("/admin/ads/123", "DELETE")).toEqual({
      pending: "Eliminando publicidad…", success: "Publicidad eliminada del servidor.",
    });
  });
});
