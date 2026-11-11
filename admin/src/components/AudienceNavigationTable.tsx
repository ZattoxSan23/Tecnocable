import {number} from "../analytics";
import type {Section} from "../audienceData";

const names:Record<string,string>={HOME:"Inicio",MOVIES:"Películas",SERIES:"Series",CHANNELS:"Canales",MY_LIST:"Mi lista",SEARCH:"Búsqueda"};
const minutes=(seconds:number)=>seconds>0&&seconds<60?"menos de 1 min":`${number(seconds/60)} min`;
const counted=(count:number,singular:string,plural:string)=>`${number(count)} ${count===1?singular:plural}`;
const duration=(seconds:number)=>{
 const minutes=Math.round(seconds/60);
 if(minutes<1)return "menos de 1 min";
 if(minutes<60)return `${number(minutes)} min`;
 const hours=Math.floor(minutes/60),rest=minutes%60;
 return `${number(hours)} h${rest?` ${number(rest)} min`:""}`;
};

export function AudienceNavigationTable({rows,error,onRetry}:{rows:Section[];error?:string|null;onRetry:()=>void}){
 const example=rows[0];
 return <article className="ops-panel audience-navigation">
  <h3>Permanencia navegando</h3>
  <p className="form-help">Tiempo con cada sección abierta en primer plano, sumado entre todos los perfiles. El tiempo de reproducción aparece aparte en «Tiempo realmente reproducido».</p>
  {error?<div className="audience-panel-error" role="alert"><p>No se pudo cargar la navegación: {error}</p><button className="secondary" onClick={onRetry}>Reintentar navegación</button></div>:<>
   <div className="ops-table"><table>
    <caption className="sr-only">Tiempo acumulado de navegación, perfiles distintos y entradas por sección</caption>
    <thead><tr><th scope="col">Sección</th><th scope="col">Tiempo acumulado</th><th scope="col">Perfiles distintos</th><th scope="col">Entradas a la sección</th></tr></thead>
    <tbody>{rows.map(row=><tr key={row.section}><th scope="row">{names[row.section]??row.section}</th><td>{minutes(row.navigation_seconds)}</td><td>{row.unique_profiles===null?"No disponible":number(row.unique_profiles)}</td><td>{number(row.visits)}</td></tr>)}</tbody>
   </table></div>
   {example?<p className="audience-reading-example"><strong>Cómo leerlo:</strong> {names[example.section]??example.section} sumó {minutes(example.navigation_seconds)}{example.unique_profiles===null?"; el recuento de perfiles no está disponible":` entre ${counted(example.unique_profiles,"perfil","perfiles")}`} y {counted(example.visits,"entrada","entradas")}: {duration(example.navigation_seconds)} acumulados. Un mismo perfil puede entrar varias veces.</p>:<p className="ops-empty">No hubo navegación registrada en este periodo.</p>}
   <p className="form-help">Los perfiles son cuentas configuradas en la TV; estas cifras no cuentan personas físicas. Los avisos periódicos de actividad acumulan tiempo, pero no crean una entrada nueva.</p>
  </>}
 </article>;
}
