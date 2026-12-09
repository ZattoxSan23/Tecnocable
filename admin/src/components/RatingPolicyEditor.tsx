import {useState} from 'react';
import {operationsRequest,type Session} from '../operationsApi';
type Rule={provider:string;country:string;system:string;media_type:string;raw_rating:string;level:string};
type Policy={version:string;created_by:string;created_at:string;reason:string;rules:Rule[]};
export function RatingPolicyEditor({session}:{session:Session}){
 const [policy,setPolicy]=useState<Policy|null>(null),[version,setVersion]=useState(''),[reason,setReason]=useState(''),[rules,setRules]=useState<Rule[]>([]),[busy,setBusy]=useState(false),[message,setMessage]=useState('');
 const load=async()=>{setBusy(true);try{const p=await operationsRequest<Policy>('/admin/rating-policy',session);setPolicy(p);setRules(p.rules);setVersion('');setReason('');setMessage('');}catch(e){setMessage(e instanceof Error?e.message:'No se pudo cargar');}finally{setBusy(false)}};
 const save=async()=>{if(!policy)return;setBusy(true);try{const p=await operationsRequest<Policy>('/admin/rating-policy',session,{method:'PUT',body:JSON.stringify({version,previous_version:policy.version,reason,rules})});setPolicy(p);setVersion('');setReason('');setMessage('Versión activada. Las decisiones existentes se conservan; las próximas consultas usan estas reglas.');}catch(e){setMessage(e instanceof Error?e.message:'No se pudo guardar');}finally{setBusy(false)}};
 return <details className="rating-review"><summary>Política de equivalencias de edad</summary>
  <p>Las equivalencias extranjeras son orientativas y siempre requieren confirmación individual. Cada cambio crea una versión auditable; no modifica edades guardadas.</p>
  <button type="button" className="button secondary" disabled={busy} onClick={()=>void load()}>Cargar política activa</button>
  {message&&<p role="status">{message}</p>}
  {policy&&<><p>Activa: {policy.version} · {policy.created_by} · {new Date(policy.created_at).toLocaleString()}</p>
   <label>Nueva versión<input value={version} onChange={e=>setVersion(e.target.value)} maxLength={100}/></label>
   <label>Motivo del cambio<textarea value={reason} onChange={e=>setReason(e.target.value)} maxLength={2000}/></label>
   <div style={{maxHeight:'24rem',overflow:'auto'}}><table><thead><tr><th>Proveedor</th><th>País / sistema</th><th>Obra</th><th>Etiqueta</th><th>Edad orientativa</th></tr></thead><tbody>{rules.map((rule,index)=><tr key={index}><td>{rule.provider}</td><td>{rule.country} · {rule.system}</td><td>{rule.media_type}</td><td>{rule.raw_rating}</td><td><select aria-label={`${rule.country} ${rule.media_type} ${rule.raw_rating}`} value={rule.level} onChange={e=>setRules(current=>current.map((r,i)=>i===index?{...r,level:e.target.value}:r))}>{['ATP','7+','13+','16+','18+'].map(age=><option key={age}>{age}</option>)}</select></td></tr>)}</tbody></table></div>
   <button type="button" className="button primary" disabled={busy||!version.trim()||version===policy.version||!reason.trim()} onClick={()=>void save()}>Activar nueva versión</button>
  </>}
 </details>;
}
