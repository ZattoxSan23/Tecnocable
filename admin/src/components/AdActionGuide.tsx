import { useRef, useState, type MouseEvent, type FocusEvent, type ReactNode } from "react";
import { describeAdAction, helpKeyForControl, type AdActionDescription } from "../adActionHelp";

const guideId = "ad-action-guide-text";

export function AdActionGuide({ children }: { children: ReactNode }) {
  const [help, setHelp] = useState<AdActionDescription | null>(null);
  const described = useRef<{ element: HTMLElement; previous: string | null } | null>(null);
  const explain = (target: EventTarget) => {
    if (!(target instanceof HTMLElement)) return;
    const element = target.closest<HTMLElement>("button, input, select, textarea, a[href]");
    if (!element || element.closest(".ad-action-guide")) return;
    const label = element.getAttribute("aria-label") || element.closest("label")?.textContent?.trim() || element.textContent?.trim() || element.getAttribute("placeholder") || element.getAttribute("type") || "Campo";
    const key = label.trim() === "Guardar borrador" && element.closest(".ad-page")
      ? "saveMaterial"
      : helpKeyForControl(element.dataset.adHelp || label);
    if (described.current?.element !== element) {
      if (described.current) {
        if (described.current.previous === null) described.current.element.removeAttribute("aria-describedby");
        else described.current.element.setAttribute("aria-describedby", described.current.previous);
      }
      const previous = element.getAttribute("aria-describedby");
      described.current = { element, previous };
      element.setAttribute("aria-describedby", [previous, guideId].filter(Boolean).join(" "));
    }
    setHelp(describeAdAction(key));
  };
  return <section onFocusCapture={(event: FocusEvent<HTMLElement>) => explain(event.target)} onClickCapture={(event: MouseEvent<HTMLElement>) => explain(event.target)}>
    <div className="ad-action-guide" aria-label="Ayuda de anuncios">
      <strong>¿Qué hará este control?</strong>
      {help ? <p id={guideId}><b>{help.title}: </b>{help.before} {help.next}</p> : <p id={guideId}>Selecciona o enfoca un control para ver qué hará. Cambiar un campo no guarda nada hasta que confirmes.</p>}
    </div>
    {children}
  </section>;
}
