import {useCallback,useEffect,useRef,useState} from 'react';
import {operationsRequest,type Session} from './operationsApi';
export type SearchFilters=Record<string,string|number|boolean|undefined>;
export type SearchPage<T>={items:T[];next_cursor:string|null;has_more:boolean;total_matching:number;demo_enabled?:boolean};
export const searchText=(value:string)=>value.normalize('NFD').replace(/[\u0300-\u036f]/g,'').toLowerCase().trim().replace(/\s+/g,' ');
export function searchPath(kind:string,filters:SearchFilters){
 const params=new URLSearchParams();
 for(const [key,value] of Object.entries(filters))if(value!==undefined&&value!=='')params.set(key,String(value));
 return `/admin/search/${encodeURIComponent(kind)}?${params}`;
}
export function searchAdmin<T>(kind:string,filters:SearchFilters,session:Session,signal?:AbortSignal){return operationsRequest<SearchPage<T>>(searchPath(kind,filters),session,{signal})}
const EMPTY_SEARCH_PAGE:SearchPage<never>={items:[],next_cursor:null,has_more:false,total_matching:0};
const emptySearchPage=<T,>():SearchPage<T>=>EMPTY_SEARCH_PAGE as SearchPage<T>;
export function visibleSearchPage<T>(result:{signature:string;page:SearchPage<T>},signature:string):SearchPage<T>{return result.signature===signature?result.page:emptySearchPage<T>()}
export function createLatestSearch<T>(){
 let generation=0,controller:AbortController|null=null;
 const invalidate=()=>{generation++;controller?.abort();controller=null};
 return {invalidate,run:(request:(signal:AbortSignal)=>Promise<T>,success:(value:T)=>void,failure?:(error:unknown)=>void,done?:()=>void)=>{
  invalidate();const activeController=new AbortController(),id=generation;controller=activeController;
  const current=()=>id===generation&&!activeController.signal.aborted;
  request(activeController.signal).then(value=>{if(current())success(value)}).catch(error=>{if(current())failure?.(error)}).finally(()=>{if(current())done?.()});
  return ()=>{if(current())invalidate()};
 }};
}
export function settleDebouncedQuery(previous:string,raw:string,canceled:boolean){
 const query=raw.trim().replace(/\s+/g,' ');
 return {query,retry:canceled&&query===previous};
}
export function useAdminSearch<T>(kind:string,session:Session,filters:SearchFilters={},storageKey?:string){
 const key=storageKey?`tcgo-search:${session.username}:${storageKey}`:undefined;
 const [q,setRawQ]=useState(()=>{try{return key?sessionStorage.getItem(key)??'':''}catch{return ''}});
 const [debounced,setDebounced]=useState(q),[cursor,setCursor]=useState(''),[history,setHistory]=useState<string[]>([]),[limit,setLimit]=useState(25),[revision,setRevision]=useState(0);
 const [result,setResult]=useState<{signature:string;page:SearchPage<T>}>({signature:'',page:emptySearchPage<T>()}),[requestLoading,setRequestLoading]=useState(true),[requestError,setRequestError]=useState('');
 const latest=useRef(createLatestSearch<SearchPage<T>>()),canceledByInput=useRef(false);const serialized=JSON.stringify(filters);
 const normalize=(value:string)=>value.trim().replace(/\s+/g,' ');
 const setQ=useCallback((value:string)=>{latest.current.invalidate();canceledByInput.current=true;setRawQ(value)},[]);
 useEffect(()=>{const timer=setTimeout(()=>{const next=settleDebouncedQuery(debounced,q,canceledByInput.current);canceledByInput.current=false;if(next.retry)setRevision(v=>v+1);else setDebounced(next.query)},300);try{if(key)sessionStorage.setItem(key,q)}catch{/* Search remains usable if storage is unavailable. */}return()=>clearTimeout(timer)},[q,key]);
 const signature=JSON.stringify([kind,debounced,serialized,limit]);
 const previousSignature=useRef(signature);
 const viewSignature=JSON.stringify([kind,normalize(q),serialized,limit,cursor,session.token]);
 const data=visibleSearchPage(result,viewSignature),loading=requestLoading||result.signature!==viewSignature;
 useEffect(()=>{
  let pageCursor=cursor;
  if(previousSignature.current!==signature){previousSignature.current=signature;pageCursor='';setCursor('');setHistory([])}
  const requestSignature=JSON.stringify([kind,debounced,serialized,limit,pageCursor,session.token]);
  if(debounced.length===1&&!(['channels','seasons','episodes'].includes(kind)&&/^\d$/.test(debounced))){latest.current.invalidate();setRequestLoading(false);setRequestError('Escribe al menos 2 caracteres para buscar.');setResult({signature:requestSignature,page:emptySearchPage<T>()});return}
  setRequestLoading(true);setRequestError('');
  return latest.current.run(signal=>searchAdmin<T>(kind,{...JSON.parse(serialized),q:debounced,limit,cursor:pageCursor},session,signal),
   page=>setResult({signature:requestSignature,page}),
   error=>{setRequestError(error instanceof Error?error.message:'No se pudo buscar');setResult({signature:requestSignature,page:emptySearchPage<T>()})},
   ()=>setRequestLoading(false));
 },[signature,serialized,cursor,revision,session.token]);
 const reload=useCallback(()=>setRevision(v=>v+1),[]);
 return {q,setQ,limit,setLimit,data,loading,error:result.signature===viewSignature?requestError:'',reload,page:history.length+1,hasPrevious:history.length>0,
 next:()=>{if(data.next_cursor&&!loading){setHistory(v=>[...v,cursor]);setCursor(data.next_cursor)}},
 previous:()=>{if(history.length&&!loading){setCursor(history[history.length-1]);setHistory(v=>v.slice(0,-1))}}};
}
export function useSearchFilters(session:Session,key:string,initial:SearchFilters={}){
 const storage=`tcgo-filters:${session.username}:${key}`;
 const [filters,setFilters]=useState<SearchFilters>(()=>{try{return {...initial,...JSON.parse(sessionStorage.getItem(storage)??'{}')}}catch{return initial}});
 useEffect(()=>{try{sessionStorage.setItem(storage,JSON.stringify(filters))}catch{/* Optional local preference. */}},[storage,filters]);
 return [filters,setFilters] as const;
}
