import {expect,it} from "vitest";
import {renderToStaticMarkup} from "react-dom/server";
import {AudienceNavigationTable} from "./AudienceNavigationTable";

it("explains cumulative navigation time, distinct profiles and repeated entries",()=>{
 const html=renderToStaticMarkup(<AudienceNavigationTable rows={[{section:"HOME",navigation_seconds:194*60,unique_profiles:3,visits:31}]} onRetry={()=>{}}/>);
 expect(html).toContain("194 min");
 expect(html).toContain("3 perfiles");
 expect(html).toContain("31 entradas");
 expect(html).toContain("3 h 14 min acumulados");
 expect(html).toContain("Un mismo perfil puede entrar varias veces");
});

it("does not display unavailable unique profiles as zero",()=>{
 const html=renderToStaticMarkup(<AudienceNavigationTable rows={[{section:"HOME",navigation_seconds:60,unique_profiles:null,visits:1}]} onRetry={()=>{}}/>);
 expect(html).toContain("No disponible");
 expect(html).not.toContain("0 perfiles");
});

it("does not round a short recorded visit down to zero minutes",()=>{
 const html=renderToStaticMarkup(<AudienceNavigationTable rows={[{section:"SERIES",navigation_seconds:1,unique_profiles:1,visits:1}]} onRetry={()=>{}}/>);
 expect(html).toContain("menos de 1 min");
 expect(html).not.toContain("0 min");
});
