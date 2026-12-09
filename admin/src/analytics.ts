import {limaDateTimeValue} from "./advertising";
export type Point={start:string;end?:string;watched_seconds:number|null;unique_profiles:number|null;observed_peak_profiles:number|null;starts?:number};
export function periodRange(period:string,now=new Date()){
 const end=period==="today"?now:new Date(Math.floor(now.valueOf()/3600000)*3600000);const to=end.toISOString();const from=period==="today"?new Date(`${limaDateTimeValue(to).slice(0,10)}T00:00:00-05:00`):new Date(end.valueOf()-Number(period)*86400000);
 return {from:from.toISOString(),to};
}
export function audienceRangeError(range:{from:string;to:string},now=new Date()):string|null{
 const start=Date.parse(range.from),end=Date.parse(range.to);
 if(!Number.isFinite(start)||!Number.isFinite(end))return "Ingresa fechas válidas para el periodo.";
 if(end<=start)return "La fecha final debe ser posterior a la inicial.";
 if(end-start>31*86400000)return "El periodo no puede superar 31 días.";
 if(end>now.valueOf()+1000)return "La fecha final no puede ser futura.";
 const earliest=new Date(now);earliest.setUTCFullYear(earliest.getUTCFullYear()-2);
 if(start<earliest.valueOf())return "El periodo debe estar dentro de los últimos 2 años.";
 return null;
}
export function hourHeatmap(points:Point[],metric:"hours"|"peak"){
 const cells=Array.from({length:7*24},(_,i)=>({day:Math.floor(i/24),hour:i%24,value:0,samples:0}));
 for(const p of points){if((metric==="peak"&&p.observed_peak_profiles===null)||(metric==="hours"&&p.watched_seconds===null))continue;const shifted=new Date(new Date(p.start).valueOf()-5*3600000);const c=cells[shifted.getUTCDay()*24+shifted.getUTCHours()];if(!c)continue;c.value+=metric==="hours"?(p.watched_seconds??0)/3600:(p.observed_peak_profiles??0);c.samples++;}
 return cells.map(c=>({...c,value:c.samples?c.value/c.samples:0}));
}
export function sectionConsumption(items:{content_type:string;watched_seconds:number;unique_profiles?:number}[]){
 const totals=new Map<string,number>();for(const i of items){const section=({MOVIE:"Películas",EPISODE:"Series",CHANNEL:"Canales"} as Record<string,string>)[i.content_type]??i.content_type;totals.set(section,(totals.get(section)??0)+i.watched_seconds)}
 return [...totals].map(([section,seconds])=>({section,seconds})).sort((a,b)=>b.seconds-a.seconds);
}
export function quotaProgress(o:{goal:number;confirmed:number;reserved:number}){return {percent:o.goal?Math.min(100,o.confirmed/o.goal*100):null,remaining:Math.max(0,o.goal-o.confirmed),available:Math.max(0,o.goal-o.confirmed-o.reserved)}};
export const number=(n:number|null|undefined)=>n==null?"—":new Intl.NumberFormat("es-PE",{maximumFractionDigits:1}).format(n);
export function formatAudienceDuration(seconds:number){
 if(seconds<=0)return "0 min";
 if(seconds<60)return "menos de 1 min";
 if(seconds<3600)return `${number(seconds/60)} min`;
 return `${number(seconds/3600)} h`;
}
export const limaTime=(value:string)=>new Intl.DateTimeFormat("es-PE",{timeZone:"America/Lima",day:"2-digit",month:"short",hour:"2-digit",minute:"2-digit",hourCycle:"h23"}).format(new Date(value));
