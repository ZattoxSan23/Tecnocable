import type {ReactNode} from 'react';
import type {useAdminSearch} from '../search';
import './search.css';
type SearchState=ReturnType<typeof useAdminSearch<unknown>>;
export function SearchToolbar({search,label,children}:{search:SearchState;label:string;children?:ReactNode}){
 return <div className="catalog-search"><div className="catalog-search-fields"><label>{label}<input type="search" value={search.q} maxLength={120} onChange={e=>search.setQ(e.target.value)} placeholder="Escribe parte del nombre…"/></label>{children}<label>Por página<select value={search.limit} onChange={e=>search.setLimit(Number(e.target.value))}>{[25,50,100].map(n=><option key={n} value={n}>{n}</option>)}</select></label></div><div className="catalog-search-navigation"><span role="status">{search.loading?'Buscando…':`${search.data.total_matching} resultados · página ${search.page}`}</span><button type="button" className="secondary" disabled={search.loading||!search.hasPrevious} onClick={search.previous}>Anterior</button><button type="button" className="secondary" disabled={search.loading||!search.data.has_more} onClick={search.next}>Siguiente</button></div>{search.error&&<p role="alert" className="error">{search.error} <button type="button" onClick={search.reload}>Reintentar</button></p>}</div>;
}
