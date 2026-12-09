# Editor visual de marcadores del Admin Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Reemplazar la corrección numérica en segundos por un editor visual que permita reproducir, arrastrar y guardar el inicio y fin de intro, créditos o post-créditos usando una línea de tiempo legible en minutos.

**Architecture:** El Admin solicitará la fuente temporal ya autorizada mediante el endpoint existente de vista previa y reutilizará una única capa de reproducción HLS/MP4. El editor mantendrá un borrador local en milisegundos, pero toda cifra visible se mostrará como `MM:SS` o `H:MM:SS`; al guardar usará sin conversión el endpoint actual de auditoría `CORRECT`, que certifica y bloquea el marcador frente al analizador automático.

**Tech Stack:** React 19, TypeScript, Vite, Hls.js, CSS nativo, HTML `<dialog>` y el API Go existente.

## Global Constraints

- [ ] El alcance es Admin web. No cambiar la UI aprobada del reproductor Android TV ni la política de publicación de marcadores.
- [ ] No crear otro endpoint ni cambiar la base de datos: `POST /v1/admin/{movies|episodes}/{id}/preview` y `POST .../marker-certifications/review` ya cubren carga y guardado.
- [ ] La UI muestra `MM:SS`; si supera una hora muestra `H:MM:SS`. Nunca mostrar un número aislado como `312 segundos`.
- [ ] La memoria y la petición conservan `start_millis` y `end_millis` enteros. No redondear al arrastrar ni al guardar.
- [ ] `INTRO` y `POST_CREDITS` editan un rango. `CREDITS` edita solo el inicio, porque el reproductor necesita el momento para ofrecer el siguiente contenido, no un falso final de créditos.
- [ ] Un guardado manual deja el estado `HUMAN_CERTIFIED` y `locked=true`; un nuevo análisis no podrá sobrescribirlo.
- [ ] Solo cargar metadatos de video al abrir el editor. No descargar ni procesar video en segundo plano desde la lista de episodios.
- [ ] Mantener el tema oscuro existente, `--accent: #38bdf8`, radios de 10 a 12 px y el espaciado base de 4 px y 8 px. No añadir gradientes, brillos azules ni tarjetas anidadas.
- [ ] Todos los controles interactivos tienen área táctil de al menos 44 px, foco visible de 2 px, estado de carga, error y éxito.

## Design Read

Reading this as: una herramienta de auditoría para operadores de contenido, con una estética técnica sobria y compacta, dentro del sistema oscuro existente de Tecnocable Admin.

- **DESIGN_VARIANCE:** 2/10. Conserva la jerarquía actual de modal y panel de auditoría.
- **MOTION_INTENSITY:** 2/10. Solo respuesta inmediata al arrastrar y al guardar, sin animaciones decorativas.
- **VISUAL_DENSITY:** 6/10. Video, regla temporal y acciones precisas deben convivir sin obligar a abrir otras pantallas.

## Resultado UX

| Antes | Después | Por qué |
| --- | --- | --- |
| Dos campos `Inicio (segundos)` y `Fin (segundos)` | Un video, una vista completa de duración y una regla ampliada con tiradores | El operador ve el corte real y no debe convertir segundos mentalmente. |
| El video de vista previa y la corrección están separados | El video y los controles de marcador viven en el mismo `<dialog>` | Arrastrar, escuchar y validar ocurre en una sola decisión. |
| La auditoría solo permite corregir si aún no está bloqueada | Todos los resultados tienen `Ver y ajustar`; guardar siempre crea una nueva decisión humana bloqueada | Una corrección humana posterior debe ser posible sin volver a exponer el marcador al análisis automático. |
| El tiempo se formatea como minutos sin horas | `MM:SS` y `H:MM:SS`, con numerales tabulares | Series y películas largas continúan siendo legibles. |

## Estructura de archivos

| Archivo | Responsabilidad |
| --- | --- |
| `admin/src/components/markerTimeline.ts` | Tipos puros, límites del rango, mapeo de puntero y conversión segura entre milisegundos y reloj legible. |
| `admin/src/components/markerTimeline.test.ts` | Pruebas unitarias de precisión, límites y formato. |
| `admin/src/components/sourceVideoURL.ts` | Normaliza la URL de vista previa para navegador sin depender de React ni del reproductor HLS. |
| `admin/src/components/sourceVideoURL.test.ts` | Pruebas unitarias de normalización de URL. |
| `admin/src/components/SourceVideo.tsx` | Carga reutilizable de MP4/HLS, limpieza de Hls.js y eventos de duración, posición y error. |
| `admin/src/components/MarkerTimelineEditorDialog.tsx` | Modal accesible con video, regla temporal, tiradores, controles de precisión y guardado. |
| `admin/src/components/Dialogs.tsx` | Reutiliza `SourceVideo` para no duplicar la lógica HLS actual de `PreviewDialog`. |
| `admin/src/main.tsx` | Abre el editor desde cada auditoría, pide la fuente de vista previa y persiste con el endpoint actual. |
| `admin/src/styles.css` | Estilos de línea de tiempo, estados interactivos y adaptación móvil. |
| `admin/package.json` y `admin/package-lock.json` | Añaden Vitest y el script de pruebas de UI. |

---

### Task 1: Crear el núcleo temporal sin pérdida de precisión

**Files:**
- Create: `admin/src/components/markerTimeline.ts`
- Create: `admin/src/components/markerTimeline.test.ts`
- Modify: `admin/package.json`
- Modify: `admin/package-lock.json`

**Consumes:** Duración real del elemento `HTMLVideoElement` en segundos.

**Produces:** `formatMarkerClock`, `parseMarkerClock`, `clampMarkerDraft`, `pointerMillis` y los tipos que usará el modal.

- [ ] **Step 1: Añadir el ejecutor de pruebas.**

Ejecutar desde `admin`:

```json
{
  "scripts": {
    "dev": "vite",
    "build": "tsc -b && vite build",
    "test": "vitest run"
  },
  "devDependencies": {
    "vitest": "^3.2.4"
  }
}
```

Usar `npm install -D vitest@^3.2.4` para actualizar también `admin/package-lock.json`.

- [ ] **Step 2: Escribir las pruebas rojas de tiempo y límites.**

```ts
import { describe, expect, it } from "vitest";
import {
  clampMarkerDraft,
  formatMarkerClock,
  parseMarkerClock,
  pointerMillis,
} from "./markerTimeline";

describe("marker timeline", () => {
  it("muestra minutos y horas sin exponer segundos absolutos", () => {
    expect(formatMarkerClock(312_438)).toBe("05:12");
    expect(formatMarkerClock(3_905_000)).toBe("1:05:05");
  });

  it("acepta reloj humano y devuelve milisegundos", () => {
    expect(parseMarkerClock("05:12")).toBe(312_000);
    expect(parseMarkerClock("1:05:12")).toBe(3_912_000);
    expect(parseMarkerClock("312")).toBeNull();
  });

  it("impide que el rango de intro se invierta", () => {
    expect(clampMarkerDraft("INTRO", { startMillis: 9_900, endMillis: 9_950 }, 20_000))
      .toEqual({ startMillis: 8_950, endMillis: 9_950 });
  });

  it("convierte una posición del tirador de forma acotada", () => {
    expect(pointerMillis(-10, 100, 20_000)).toBe(0);
    expect(pointerMillis(150, 100, 20_000)).toBe(20_000);
    expect(pointerMillis(25, 100, 20_000)).toBe(5_000);
  });
});
```

- [ ] **Step 3: Ejecutar la prueba para comprobar que falla.**

Run: `npm run test -- markerTimeline.test.ts`

Expected: FAIL porque `markerTimeline.ts` todavía no existe.

- [ ] **Step 4: Implementar la matemática pura.**

```ts
export type EditableMarkerKind = "INTRO" | "CREDITS" | "POST_CREDITS";
export type MarkerDraft = { startMillis: number; endMillis: number };

export const MIN_RANGE_MILLIS = 1_000;

export function formatMarkerClock(milliseconds: number): string {
  const total = Math.max(0, Math.floor(milliseconds / 1_000));
  const hours = Math.floor(total / 3_600);
  const minutes = Math.floor((total % 3_600) / 60);
  const seconds = total % 60;
  return hours > 0
    ? `${hours}:${String(minutes).padStart(2, "0")}:${String(seconds).padStart(2, "0")}`
    : `${String(minutes).padStart(2, "0")}:${String(seconds).padStart(2, "0")}`;
}

export function parseMarkerClock(value: string): number | null {
  const parts = value.trim().split(":").map(Number);
  if (parts.some((part) => !Number.isInteger(part) || part < 0) || (parts.length !== 2 && parts.length !== 3)) return null;
  const [hours, minutes, seconds] = parts.length === 3 ? parts : [0, parts[0], parts[1]];
  if (minutes > 59 || seconds > 59) return null;
  return ((hours * 3_600) + (minutes * 60) + seconds) * 1_000;
}

export function clampMarkerDraft(kind: EditableMarkerKind, draft: MarkerDraft, durationMillis: number): MarkerDraft {
  const duration = Math.max(0, Math.floor(durationMillis));
  const start = Math.min(Math.max(0, Math.floor(draft.startMillis)), Math.max(0, duration - 1));
  if (kind === "CREDITS") return { startMillis: start, endMillis: 0 };
  const end = Math.min(Math.max(0, Math.floor(draft.endMillis)), duration);
  return end >= start + MIN_RANGE_MILLIS
    ? { startMillis: start, endMillis: end }
    : { startMillis: Math.max(0, end - MIN_RANGE_MILLIS), endMillis: end };
}

export function pointerMillis(offsetX: number, trackWidth: number, durationMillis: number): number {
  if (trackWidth <= 0 || durationMillis <= 0) return 0;
  const ratio = Math.min(1, Math.max(0, offsetX / trackWidth));
  return Math.round(ratio * durationMillis);
}
```

La implementación debe conservar el milisegundo calculado. `formatMarkerClock` solo cambia la presentación humana.

- [ ] **Step 5: Verificar y confirmar.**

Run: `npm run test -- markerTimeline.test.ts`

Expected: PASS con cuatro pruebas. Después confirmar con:

```bash
git add admin/package.json admin/package-lock.json admin/src/components/markerTimeline.ts admin/src/components/markerTimeline.test.ts
git commit -m "test: add precise marker timeline helpers"
```

### Task 2: Extraer la reproducción de fuente para reutilizarla

**Files:**
- Create: `admin/src/components/SourceVideo.tsx`
- Create: `admin/src/components/sourceVideoURL.ts`
- Create: `admin/src/components/sourceVideoURL.test.ts`
- Modify: `admin/src/components/Dialogs.tsx`
- Test: `admin/src/components/sourceVideoURL.test.ts`

**Consumes:** `PreviewSource` existente, de forma `{ url: string; type: string }`.

**Produces:** `<SourceVideo>` para la vista previa normal y para el editor, con una sola creación y destrucción de Hls.js.

- [ ] **Step 1: Crear una prueba de formato de fuente local.**

Crear `sourceVideoURL.test.ts` con una función pura `browserPreviewURL` y verificar:

```ts
import { describe, expect, it } from "vitest";
import { browserPreviewURL } from "./sourceVideoURL";

describe("browserPreviewURL", () => {
  it("traduce la dirección del emulador al navegador local", () => {
    expect(browserPreviewURL("http://10.0.2.2:8081/e1.mp4"))
      .toBe("http://localhost:8081/e1.mp4");
    expect(browserPreviewURL("https://cdn.example/e1.m3u8"))
      .toBe("https://cdn.example/e1.m3u8");
  });
});
```

- [ ] **Step 2: Ejecutar la prueba roja.**

Run: `npm run test -- sourceVideoURL.test.ts`

Expected: FAIL porque `browserPreviewURL` no existe.

- [ ] **Step 3: Implementar `SourceVideo`.**

Implementar `sourceVideoURL.ts`:

```ts
export function browserPreviewURL(url: string): string {
  return url.replace("://10.0.2.2:8081/", "://localhost:8081/");
}
```

Exportar desde `SourceVideo.tsx`:

```ts
export type PreviewSource = { url: string; type: string };
export function SourceVideo(props: {
  source: PreviewSource;
  videoRef: React.RefObject<HTMLVideoElement | null>;
  onDurationMillis: (value: number) => void;
  onPositionMillis: (value: number) => void;
  onError: (message: string) => void;
}): React.ReactElement;
```

`SourceVideo` importa `browserPreviewURL` y la usa antes de asignar la fuente. Mover al componente el efecto actual de `PreviewDialog`: HLS usa `new Hls({ enableWorker: true, lowLatencyMode: true })`, MP4 usa `video.src`, y cada cleanup ejecuta `hls.destroy()` o limpia `src` y llama `load()`. `onLoadedMetadata` y `onDurationChange` entregan `Math.round(video.duration * 1000)` si la duración es finita. `onTimeUpdate` entrega `Math.round(video.currentTime * 1000)`. Si `source.type === "HLS"` y el navegador soporta HLS nativo, asignar `src` directamente.

- [ ] **Step 4: Cambiar `PreviewDialog` sin alterar su comportamiento.**

`Dialogs.tsx` importa `PreviewSource` y `SourceVideo` desde el nuevo archivo. Elimina su efecto Hls local y renderiza:

```tsx
<SourceVideo
  source={source}
  videoRef={video}
  onDurationMillis={(value) => setDuration(value / 1_000)}
  onPositionMillis={(value) => setPosition(value / 1_000)}
  onError={setError}
/>
```

La vista previa existente conserva controles nativos, avance de 10 s y mensajes actuales.

- [ ] **Step 5: Ejecutar pruebas y build.**

Run: `npm run test && npm run build`

Expected: PASS. Abrir una película MP4 y un HLS en Admin y comprobar que cerrar ambos modales detiene la descarga y el audio.

- [ ] **Step 6: Confirmar.**

```bash
git add admin/src/components/SourceVideo.tsx admin/src/components/sourceVideoURL.ts admin/src/components/sourceVideoURL.test.ts admin/src/components/Dialogs.tsx
git commit -m "refactor: share admin preview video source"
```

### Task 3: Construir el modal de edición con regla, selección y precisión

**Files:**
- Create: `admin/src/components/MarkerTimelineEditorDialog.tsx`
- Modify: `admin/src/styles.css`
- Test: `admin/src/components/markerTimeline.test.ts`

**Consumes:** `EditableMarkerKind`, `MarkerDraft`, `SourceVideo`, duración del navegador y la función asíncrona `onSave`.

**Produces:** Un `<dialog>` nativo que devuelve un rango milimétrico validado, sin enviar datos mientras el usuario arrastra.

- [ ] **Step 1: Declarar la interfaz pública del editor.**

```ts
export type TimelineMarker = {
  kind: EditableMarkerKind;
  predictedStartMillis: number;
  predictedEndMillis: number;
  locked: boolean;
};

export function MarkerTimelineEditorDialog(props: {
  title: string;
  source: PreviewSource;
  marker: TimelineMarker;
  onClose: () => void;
  onSave: (draft: MarkerDraft) => Promise<void>;
}): React.ReactElement;
```

Al abrir, el `<dialog>` se abre con `showModal()`. Tras `loadedmetadata`, inicializa el borrador desde la predicción, lo limita mediante `clampMarkerDraft` y posiciona el video en `max(0, startMillis - 10_000)`. No hacer `autoplay`.

- [ ] **Step 2: Renderizar dos escalas temporales complementarias.**

1. **Vista completa:** una barra de 14 px de alto que representa toda la duración. Muestra el segmento azul semitransparente para intro/post-créditos; para créditos muestra una línea azul y atenúa solo el futuro. Sus marcas se calculan en cinco posiciones y se etiquetan con `formatMarkerClock`.
2. **Regla de precisión:** una barra de 64 px centrada en el borde que se está editando, con una ventana de 90 s. Sus marcas cada 5 s muestran `MM:SS`. Si la duración total es menor de 90 s, usa el total. El operador puede ver y arrastrar con precisión incluso en una película de dos horas.

La vista completa permite click para acercar la regla al instante elegido. La regla de precisión permite el ajuste definitivo.

- [ ] **Step 3: Implementar tiradores reales y no solo gestos visuales.**

Para cada borde usar un `<input type="range">` superpuesto y etiquetado, con `min={precisionWindowStartMillis}`, `max={precisionWindowEndMillis}`, `step="1"`. El CSS hace transparente el track nativo, pero conserva el control nativo para teclado y lectores de pantalla. El tirador visual queda encima con `pointer-events: none`. La barra completa es el mapa de duración; los tiradores de la regla ampliada realizan el ajuste preciso.

Reglas de cada tipo:

```text
INTRO        inicio y fin. Distancia mínima: 1 000 ms.
POST_CREDITS inicio y fin. Distancia mínima: 1 000 ms.
CREDITS      solo Inicio de créditos. endMillis siempre 0.
```

En `onInput`, acumular el siguiente valor en un `useRef` y llamar `setDraft` una vez por `requestAnimationFrame`. Cancelar ese frame al desmontar. Así un arrastre no genera cientos de renders ni interrumpe el video.

- [ ] **Step 4: Añadir controles de auditoría visibles.**

Debajo del video renderizar, en este orden:

```text
Posición actual  05:12
[ Retroceder 10 s ] [ Retroceder 1 s ] [ Adelantar 1 s ] [ Adelantar 10 s ]
[ Usar posición actual como inicio ] [ Usar posición actual como fin ]
```

Ocultar el segundo botón para `CREDITS`. `Usar posición actual` guarda `Math.round(video.currentTime * 1000)` en el borrador. Si el usuario escribe un valor, los campos visibles son `Inicio (MM:SS)` y `Fin (MM:SS)`, nunca campos numéricos de segundos. En `blur`, `parseMarkerClock` actualiza el borrador; ante error muestra debajo del campo `Usa MM:SS o H:MM:SS.` con `aria-describedby`.

La cabecera de selección debe decir, por ejemplo:

```text
Intro seleccionada: 05:12 a 05:24
Inicio de créditos: 47:23
```

- [ ] **Step 5: Definir guardado, estados y foco.**

El botón principal es `Guardar y bloquear`; se deshabilita si falta duración, el borrador es inválido o `onSave` está activo. Durante guardado muestra `Guardando marcador...`. Solo tras respuesta satisfactoria muestra `Marcador guardado y bloqueado.` y cierra el modal.

Si falla la fuente, conservar el borrador y mostrar el error bajo el video junto a `Reintentar carga`. Si falla el guardado, conservar el modal y mostrar el mensaje del API. `Escape` y `Cancelar` no guardan. Al cerrar, devolver foco al botón `Ver y ajustar` que abrió el dialog.

- [ ] **Step 6: Aplicar el diseño exacto.**

Agregar estas reglas a `styles.css`:

```css
.marker-editor-modal { width: min(1120px, calc(100vw - 32px)); padding: 24px; }
.marker-editor-summary { display: flex; justify-content: space-between; gap: 16px; margin: 16px 0; font-variant-numeric: tabular-nums; }
.marker-overview { position: relative; height: 44px; padding-block: 15px; }
.marker-track { position: relative; height: 14px; border-radius: 7px; background: #1a3442; }
.marker-selection { position: absolute; top: 0; height: 100%; background: color-mix(in srgb, var(--accent) 72%, transparent); }
.marker-precision { position: relative; min-height: 64px; margin-top: 20px; border-top: 1px solid var(--line); border-bottom: 1px solid var(--line); }
.marker-handle-input { position: absolute; inset: 0; width: 100%; opacity: 0; cursor: ew-resize; }
.marker-handle { position: absolute; width: 16px; height: 32px; border: 2px solid #dff5ff; border-radius: 8px; background: var(--accent); transform: translateX(-50%); pointer-events: none; }
.marker-editor-modal :focus-visible { outline: 2px solid var(--accent); outline-offset: 3px; }
```

Completar con `@media (max-width: 720px)` para apilar resumen y controles, conservar botones de 44 px y hacer que la regla ocupe todo el ancho. Usar `font-variant-numeric: tabular-nums` en todas las cifras temporales. No usar `transition: all`; si se usa feedback de color, limitarlo a `background-color 160ms var(--ease), border-color 160ms var(--ease)` y respetar `prefers-reduced-motion`.

- [ ] **Step 7: Añadir casos de prueba del rango.**

```ts
it("conserva milisegundos al ajustar desde la posición del reproductor", () => {
  expect(clampMarkerDraft("INTRO", { startMillis: 312_438, endMillis: 324_763 }, 3_600_000))
    .toEqual({ startMillis: 312_438, endMillis: 324_763 });
});
it("los créditos guardan un único punto", () => {
  expect(clampMarkerDraft("CREDITS", { startMillis: 2_843_438, endMillis: 2_900_000 }, 3_600_000))
    .toEqual({ startMillis: 2_843_438, endMillis: 0 });
});
```

- [ ] **Step 8: Verificar y confirmar.**

Run: `npm run test && npm run build`

Expected: PASS. Realizar una revisión manual de intro y créditos en un archivo MP4 de más de una hora y confirmar que la regla ampliada permite distinguir el minuto correcto.

```bash
git add admin/src/components/MarkerTimelineEditorDialog.tsx admin/src/styles.css admin/src/components/markerTimeline.test.ts
git commit -m "feat: add visual marker timeline editor"
```

### Task 4: Conectar el editor a la auditoría V5 existente

**Files:**
- Modify: `admin/src/main.tsx:768-960`
- Modify: `admin/src/styles.css:1157-1198`
- Test: `admin/src/components/markerTimeline.test.ts`

**Consumes:** `request`, `PreviewSource`, `MarkerTimelineEditorDialog` y `reviewMarkerCertification` existentes.

**Produces:** Apertura de fuente bajo demanda y persistencia mediante el contrato actual en milisegundos.

- [ ] **Step 1: Sustituir el estado y diálogo numérico.**

Eliminar `MarkerCorrectionDialog`, `startSeconds` y `endSeconds`. En `MarkerAnalysisStatus`, usar:

```ts
const [editing, setEditing] = useState<{ item: MarkerCertificationAudit; source: PreviewSource } | null>(null);
const [openingEditor, setOpeningEditor] = useState<string | null>(null);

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
```

Esto mantiene la URL de reproducción fuera de `MarkerCertificationAudit` y nunca inicia descargas para cada fila.

- [ ] **Step 2: Reemplazar las acciones de cada fila.**

Cada fila con un marcador debe tener un primer botón `Ver y ajustar`. Se muestra para AUTO, REVIEW, HUMAN_CERTIFIED, MANUAL y REJECTED. Durante la solicitud muestra `Abriendo...` y queda deshabilitado solo ese botón. Si la fuente dejó de ser válida, el endpoint existente informa el error y la fila no pierde su auditoría.

Para estados no bloqueados y no rechazados, conservar `Confirmar y bloquear` y `Rechazar`. Para estados bloqueados, el único ajuste posterior ocurre desde `Ver y ajustar`; si se guarda, sigue bloqueado y se registra como nueva corrección humana. No añadir un botón de desbloqueo.

- [ ] **Step 3: Guardar el borrador sin redondearlo y no cerrar ante error.**

Crear dentro de `MarkerAnalysisStatus` una función que conserve el error para el diálogo y relance la excepción:

```ts
const saveTimelineDraft = async (item: MarkerCertificationAudit, draft: MarkerDraft) => {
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
```

Renderizar el editor como:

```tsx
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
```

El cuerpo entregado coincide con el contrato actual: el API recibe `start_millis` y `end_millis`. Para créditos, el editor entrega `endMillis: 0`, que respeta la semántica actual del backend. Como `saveTimelineDraft` relanza el error, el diálogo conserva el borrador y no muestra éxito falso.

- [ ] **Step 4: Unificar la presentación de tiempo.**

Eliminar `markerTime` y usar `formatMarkerClock` en la auditoría. La fila actual pasa a usar:

```tsx
<span>
  {formatMarkerClock(item.predicted_start_millis)}
  {item.kind !== "CREDITS" && item.predicted_end_millis > 0
    ? ` a ${formatMarkerClock(item.predicted_end_millis)}`
    : ""}
  {` · evidencia ${Math.round(item.existence_confidence * 10_000) / 100}% · límite ${Math.round(item.boundary_confidence * 10_000) / 100}%`}
</span>
```

Así los episodios de una hora ya no muestran `65:05` sino `1:05:05`.

- [ ] **Step 5: Preparar la coexistencia con SSE.**

Si llega por SSE un nuevo resultado mientras el editor está abierto, no mover los tiradores del borrador. Mostrar sobre la regla: `Hay un resultado nuevo. Tu ajuste no cambió.` y un botón `Recargar propuesta` que solo reemplaza el borrador tras confirmación explícita. Al cerrar o guardar, `loadCertifications()` recupera el estado actual.

- [ ] **Step 6: Verificar y confirmar.**

Run: `npm run test && npm run build`

Expected: PASS. Probar en una película y en un episodio: abrir el editor, arrastrar, guardar, cerrar, recargar la lista y comprobar que la fila dice `certificado por persona` y la misma hora guardada.

```bash
git add admin/src/main.tsx admin/src/styles.css
git commit -m "feat: edit marker certifications on timeline"
```

### Task 5: Garantizar accesibilidad, errores y rendimiento de interacción

**Files:**
- Modify: `admin/src/components/MarkerTimelineEditorDialog.tsx`
- Modify: `admin/src/styles.css`
- Test: `admin/src/components/markerTimeline.test.ts`

**Consumes:** Modal y controles de la tarea 3.

**Produces:** Una herramienta operable con ratón, táctil y teclado, que no degrada la reproducción mientras se ajusta.

- [ ] **Step 1: Implementar teclado completo.**

Los inputs rango tienen `aria-label` explícito: `Inicio de intro`, `Fin de intro`, `Inicio de créditos`, `Inicio de post-créditos` y `Fin de post-créditos`. Sus teclas nativas aplican:

```text
ArrowLeft / ArrowRight  100 ms
PageUp / PageDown       1 s
Home / End              inicio o final permitido
```

`Tab` recorre video, controles, inicio, fin, campos de reloj, cancelar y guardar. El estado de foco debe verse incluso sin hover. Al abrir, el foco inicial va a `Inicio de ...`; al cerrar vuelve al disparador.

- [ ] **Step 2: Cubrir los ocho estados.**

| Elemento | Default | Hover | Focus | Active | Disabled | Loading | Error | Success |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Tirador | Azul sólido | Borde claro | Anillo de 2 px | Contraste más oscuro | 45% opacidad | No aplica | Borde rojo si rango inválido | Vuelve a azul al corregir |
| Guardar | Azul y texto oscuro | Fondo más claro | Anillo visible | `scale(0.97)` | Opacidad 45% | `Guardando marcador...` | Mensaje bajo acciones | Check verde y cierre |
| Abrir editor | Fondo actual | Cambio de color | Anillo visible | `scale(0.97)` | Solo durante la petición | `Abriendo...` | Error bajo la auditoría | Abre modal |

Aplicar hover solo dentro de `@media (hover: hover) and (pointer: fine)`. Para `prefers-reduced-motion: reduce`, eliminar transformaciones y transiciones.

- [ ] **Step 3: Evitar trabajo de render innecesario.**

No guardar `currentTime` del video en el estado padre. El editor mantiene `playheadMillis` local y actualiza el texto solo en eventos `timeupdate`. El arrastre usa `requestAnimationFrame`, no un `setState` por cada `pointermove`. Las marcas de regla se calculan con `useMemo([windowStartMillis, windowEndMillis])`. Al cerrar, cancelar cualquier frame pendiente y destruir Hls.js a través de `SourceVideo`.

- [ ] **Step 4: Añadir pruebas para accesibilidad de la entrada humana.**

```ts
it("rechaza una hora inválida sin degradar el borrador", () => {
  expect(parseMarkerClock("01:67")).toBeNull();
  expect(parseMarkerClock("01:02:67")).toBeNull();
});
it("nunca deja un intro fuera de la duración", () => {
  expect(clampMarkerDraft("INTRO", { startMillis: 99_000, endMillis: 102_000 }, 100_000))
    .toEqual({ startMillis: 99_000, endMillis: 100_000 });
});
```

- [ ] **Step 5: Verificar y confirmar.**

Run: `npm run test && npm run build`

Expected: PASS. Manualmente usar solo teclado para cambiar inicio y fin, guardar, cerrar con Escape y comprobar que ningún valor se altera sin pulsar guardar.

```bash
git add admin/src/components/MarkerTimelineEditorDialog.tsx admin/src/styles.css admin/src/components/markerTimeline.test.ts
git commit -m "fix: harden marker editor accessibility and performance"
```

### Task 6: Validación funcional contra el flujo V5 publicado

**Files:**
- Modify: `backend/internal/admin/application/service_test.go`
- Test: `admin/src/components/markerTimeline.test.ts`

**Consumes:** Contrato de revisión existente y la nueva UI.

**Produces:** Evidencia de que el editor conserva precisión y que un marcador humano se mantiene bloqueado para TV.

- [ ] **Step 1: Añadir una prueba Go de corrección exacta.**

En `service_test.go`, comprobar que una acción `CORRECT` transmite sin cambio `2_843_438` y `0` para créditos, y que una intro conserva `312_438` y `324_763`.

```go
func TestReviewMarkerCertificationKeepsExactMillis(t *testing.T) {
    repository := &repositorySpy{}
    service := NewService(repository, metadataStub{})
    cases := []struct {
        kind domain.DetectionKind
        start, end int64
    }{
        {domain.DetectionCredits, 2_843_438, 0},
        {domain.DetectionIntro, 312_438, 324_763},
    }
    for _, tc := range cases {
        err := service.ReviewMarkerCertification(context.Background(), Actor{ID:"admin-1", Role:domain.RoleContentManager}, "EPISODE", "episode-1", MarkerCertificationReviewCommand{
            Kind: tc.kind, Action: MarkerReviewCorrect, StartMillis: tc.start, EndMillis: tc.end,
        })
        got := repository.markerReview.Command
        if err != nil || got.StartMillis != tc.start || got.EndMillis != tc.end {
            t.Fatalf("review=%+v err=%v", got, err)
        }
    }
}
```

- [ ] **Step 2: Ejecutar primero la prueba Go.**

Run: `GOCACHE=/tmp/tecnocable-go-build-cache go test ./internal/admin/application -run TestReviewMarkerCertificationKeepsExactMillis -count=1`

Expected: PASS con el contrato ya existente. Si falla, corregir la serialización o el comando antes de continuar. No compensar en el navegador.

- [ ] **Step 3: Ejecutar la matriz manual de aceptación.**

| Caso | Acción | Resultado esperado |
| --- | --- | --- |
| Intro de 11 s | Arrastrar ambos tiradores | La selección no se invierte ni baja de 1 s. |
| Créditos de película de 1 h 30 min | Arrastrar inicio a `1:17:23` | La fila y el guardado muestran `1:17:23`, no `77:23` ni `4643`. |
| Post-créditos | Seleccionar inicio y fin | Se guardan ambos milisegundos y la fila muestra un rango. |
| Fuente HLS | Abrir, adelantar y ajustar | Hls.js se destruye al cerrar; no queda audio en segundo plano. |
| Fuente no válida | Abrir editor | Se informa que la fuente debe validarse; no aparece un modal vacío. |
| Reanálisis SSE durante edición | Cambiar un tirador mientras llega actualización | El borrador local permanece intacto hasta que el operador pulse recargar. |
| Marcador humano bloqueado | Abrir, ajustar y guardar de nuevo | Permanece `HUMAN_CERTIFIED` y bloqueado. |

- [ ] **Step 4: Ejecutar verificación final.**

Run:

```bash
cd admin && npm run test && npm run build
cd ../backend && GOCACHE=/tmp/tecnocable-go-build-cache go test ./internal/admin/application -count=1
```

Expected: todos los comandos terminan con código 0.

- [ ] **Step 5: Confirmar.**

```bash
git add admin backend/internal/admin/application/service_test.go
git commit -m "test: verify visual marker correction precision"
```

## Cobertura y decisiones finales

- La barra completa responde a la necesidad de seleccionar visualmente el fragmento en el contexto del capítulo.
- La regla ampliada evita que una película larga convierta cada píxel en varios segundos y permite un ajuste profesional.
- El operador ve minutos y horas, mientras el sistema guarda milisegundos exactos para no deteriorar el marcador.
- La corrección no toca la detección automática ni el diseño del reproductor. Solo convierte un resultado de auditoría en una decisión humana bloqueada mediante el contrato V5 que ya existe.
- El video se abre únicamente cuando el operador pulsa `Ver y ajustar`, por lo que la lista Admin continúa ligera y en tiempo real.
