import {useState} from 'react';

type ReviewItem={id:string;title:string;age_rating?:string;age_rating_source?:string;adult?:boolean;rating_conflict?:unknown};
export function pendingRatingReviews<T extends ReviewItem>(items:T[]):T[]{
 return items.filter(item=>!item.age_rating||item.age_rating==='UNRATED'||item.age_rating_source==='UNVERIFIED'||Boolean(item.rating_conflict));
}
export function toggleReviewSelection(selected:string[],id:string):string[]{
 return selected.includes(id)?selected.filter(value=>value!==id):[...selected,id];
}
export function RatingReviewBatch<T extends ReviewItem>({items,onReview,canReviewAdult=true}:{items:T[];onReview:(item:T)=>void;canReviewAdult?:boolean}){
 const [selected,setSelected]=useState<string[]>([]);
 const pending=pendingRatingReviews(items).filter(item=>canReviewAdult||!item.adult);
 const selectedItems=pending.filter(item=>selected.includes(item.id));
 if(!pending.length)return null;
 return <details className="rating-review">
  <summary>Revisar lote · {pending.length} pendientes en esta página</summary>
  <p>Filtra «Revisión de edad» para ver pendientes y conflictos. Selecciona títulos y revisa cada edición con su motivo. El responsable y la fecha se registran al guardar cada decisión.</p>
  <button type="button" className="button secondary" onClick={()=>setSelected(pending.map(item=>item.id))}>Seleccionar esta página</button>
  <button type="button" className="button secondary" onClick={()=>setSelected([])}>Limpiar selección</button>
  <ul>{pending.map(item=><li key={item.id}><label><input type="checkbox" checked={selected.includes(item.id)} onChange={()=>setSelected(current=>toggleReviewSelection(current,item.id))}/>{item.title} · {item.age_rating||'UNRATED'}{item.rating_conflict?' · conflicto pendiente':''}</label></li>)}</ul>
  <button type="button" className="button primary" disabled={!selectedItems.length} onClick={()=>{if(selectedItems[0])onReview(selectedItems[0]);}}>Revisar siguiente ({selectedItems.length})</button>
  <p>Solo se guarda el título abierto. Una revisión guardada sale de pendientes; la publicación se decide después.</p>
 </details>;
}
