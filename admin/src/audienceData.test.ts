import {expect,it} from "vitest";
import {loadAudienceAnalysis} from "./audienceData";
import type {Session} from "./operationsApi";

const session:Session={token:"test",username:"admin",role:"ADMIN"};

it("keeps current sections and contents when the previous-period comparison fails",async()=>{
 const request=async <T,>(path:string):Promise<T>=>{
  if(path.includes("/insights?")&&path.includes("from=previous"))throw new Error("Comparación no disponible");
  if(path.includes("/sections?"))return {sections:[{section:"HOME",navigation_seconds:120,unique_profiles:1,visits:2}]} as T;
  if(path.includes("/contents?"))return {contents:[{content_type:"MOVIE",content_id:"movie",title:"Película",watched_seconds:60,unique_profiles:1,starts:1}],totals_by_type:[{content_type:"MOVIE",watched_seconds:60}]} as T;
  if(path.includes("/timeseries?"))return {points:[]} as T;
  return {from:"2026-10-03T05:00:00Z",to:"2026-10-04T01:00:00Z",watched_seconds:60,sample_profiles:1,peak:null,forecast:{status:"insufficient_history"}} as T;
 };
 const result=await loadAudienceAnalysis(session,"from=current&to=now","from=previous&to=current",request);
 expect(result.sections.data?.sections[0].navigation_seconds).toBe(120);
 expect(result.contents.data?.contents[0].title).toBe("Película");
 expect(result.comparison.error).toBe("Comparación no disponible");
 expect(result.insights.error).toBeNull();
});

it.each(["series","sections","contents","insights","comparison"] as const)("keeps other audience responses when %s fails",async failed=>{
 const request=async <T,>(path:string):Promise<T>=>{
  const key=path.includes("/timeseries?")?"series":path.includes("/sections?")?"sections":path.includes("/contents?")?"contents":path.includes("from=previous")?"comparison":"insights";
  if(key===failed)throw new Error(`${key} sin conexión`);
  const window={from:"2026-10-03T05:00:00Z",to:"2026-10-04T01:00:00Z"};
  if(key==="series")return {...window,points:[]} as T;
  if(key==="sections")return {...window,sections:[]} as T;
  if(key==="contents")return {...window,contents:[],totals_by_type:[]} as T;
  return {...window,watched_seconds:0,sample_profiles:0,peak:null,forecast:{status:"insufficient_history"}} as T;
 };
 const result=await loadAudienceAnalysis(session,"from=current&to=now","from=previous&to=current",request);
 expect(result[failed].error).toBe(`${failed} sin conexión`);
 for(const key of ["series","sections","contents","insights","comparison"] as const){
  if(key!==failed){expect(result[key].error).toBeNull();expect(result[key].data).not.toBeNull()}
 }
});
