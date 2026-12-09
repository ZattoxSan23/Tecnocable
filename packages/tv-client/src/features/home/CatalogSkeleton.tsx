import './catalogSkeleton.css';

export function CatalogSkeleton() {
  return <section className="catalog-skeleton" role="status" aria-label="Cargando catálogo">
    <span className="skeleton-hero" aria-hidden="true" />
    <span className="skeleton-heading" aria-hidden="true" />
    <span className="skeleton-rail" aria-hidden="true">{Array.from({ length: 4 }, (_, index) => <span className="skeleton-card" key={index} />)}</span>
  </section>;
}
