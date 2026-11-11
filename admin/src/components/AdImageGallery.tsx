import { useEffect, useState } from "react";
import { operationsRequest as api, type Session } from "../operationsApi";
import { groupAdImages, type AdImage, type AdImageGroup } from "../adImageGallery";

export function AdImageTiles({ images, onChoose }: { images: AdImageGroup[]; onChoose: (id: string) => void }) {
  return <div className="ad-image-grid">{images.map(image => {
    const first = image.materials[0];
    const names = [...new Set(image.materials.map(m => m.name))];
    return <article key={image.key} className="ad-image-tile">
      <a href={image.url} target="_blank" rel="noopener noreferrer" aria-label={`Ampliar imagen: ${first.name}`}>
        <img src={image.url} alt={first.alt_text || first.name} loading="lazy" />
      </a>
      <h3>{first.name}</h3>
      {names.length > 1 && <details><summary>Otros nombres asociados a esta imagen ({names.length - 1})</summary><ul>{names.slice(1).map(name => <li key={name}>{name}</li>)}</ul></details>}
      <div className="ops-actions"><button type="button" onClick={() => onChoose(first.id)}>Usar esta imagen</button><a href={image.url} target="_blank" rel="noopener noreferrer">Ampliar</a></div>
    </article>;
  })}</div>;
}

export function AdImageGallery({ session, onChoose, embedded = false }: { session: Session; onChoose: (id: string) => void; embedded?: boolean }) {
  const [materials, setMaterials] = useState<AdImage[] | null>(null);
  const [query, setQuery] = useState("");
  const [error, setError] = useState("");
  const [revision, setRevision] = useState(0);
  useEffect(() => {
    const controller = new AbortController();
    setMaterials(null); setError("");
    api<{ items: AdImage[] }>("/admin/ads", session, { signal: controller.signal })
      .then(result => { if (!controller.signal.aborted) setMaterials(result.items); })
      .catch(cause => { if (!controller.signal.aborted) setError(cause instanceof Error ? cause.message : "No se pudieron cargar las imágenes."); });
    return () => controller.abort();
  }, [session.token, revision]);
  const images = groupAdImages(materials ?? [], query);
  return <section className="ad-image-library" aria-label={embedded ? "Elegir imagen guardada" : "Biblioteca de imágenes"}>
    {!embedded && <header className="page-intro"><div><h2>Imágenes publicitarias</h2><p>Las imágenes que guardas al preparar una publicidad aparecen aquí. Puedes verlas y reutilizarlas en otra venta.</p></div><button type="button" onClick={() => setRevision(v => v + 1)}>Actualizar imágenes</button></header>}
    <p className="form-help">Cada archivo aparece una sola vez, aunque varias ventas lo utilicen. Reutilizarlo no vuelve a subir la imagen.</p>
    <label>Buscar imágenes<input type="search" maxLength={120} value={query} onChange={e => setQuery(e.target.value)} placeholder="Nombre del anuncio o de la imagen" /></label>
    {error ? <p role="alert">{error} <button type="button" onClick={() => setRevision(v => v + 1)}>Reintentar imágenes</button></p> : materials === null ? <p role="status">Cargando imágenes…</p> : <>
      <p role="status">{images.length} {images.length === 1 ? "imagen" : "imágenes"}{query ? " para esta búsqueda" : " guardadas"}.</p>
      {images.length ? <AdImageTiles images={images} onChoose={onChoose} /> : <p>{query ? "No hay imágenes con ese nombre. Prueba otra búsqueda." : "Todavía no hay imágenes guardadas. Sube una desde el paso 2 de Nueva venta."}</p>}
    </>}
  </section>;
}
