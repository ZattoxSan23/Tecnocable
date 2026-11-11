import {operationsRequest,type Session} from "./operationsApi";
import type {Point} from "./analytics";

export type Section={section:string;navigation_seconds:number;unique_profiles:number|null;visits:number};
export type Content={content_type:string;content_id:string;title:string;watched_seconds:number;unique_profiles:number|null;starts:number};
export type Insights={from:string;to:string;quality?:{coverage:string;sample_count:number;expected_samples:number;missing_samples:number};sample_profiles:number|null;watched_seconds:number;peak:null|{profiles:number;at:string};forecast:{status:string;reason?:string;sample_weeks?:number;low_watched_seconds?:number;central_watched_seconds?:number;high_watched_seconds?:number}};
export type AudienceWindow={from:string;to:string};
type Response<T>={data:T|null;error:string|null};
const response=<T,>(result:PromiseSettledResult<T>):Response<T>=>result.status==="fulfilled"
 ?{data:result.value,error:null}
 :{data:null,error:result.reason instanceof Error?result.reason.message:"No se pudo cargar este dato"};

export async function loadAudienceAnalysis(session:Session,query:string,previous:string,request:typeof operationsRequest=operationsRequest){
 const [series,sections,contents,insights,comparison]=await Promise.allSettled([
  request<AudienceWindow&{points:Point[]}>(`/admin/audience/timeseries?${query}&step=hour`,session),
  request<AudienceWindow&{sections:Section[]}>(`/admin/audience/sections?${query}`,session),
  request<AudienceWindow&{contents:Content[];totals_by_type:{content_type:string;watched_seconds:number}[]}>(`/admin/audience/contents?${query}`,session),
  request<Insights>(`/admin/audience/insights?${query}`,session),
  request<Insights>(`/admin/audience/insights?${previous}`,session),
 ]);
 return {series:response(series),sections:response(sections),contents:response(contents),insights:response(insights),comparison:response(comparison)};
}
