import {describe,it,expect,vi,afterEach} from 'vitest';
import {searchPath,searchAdmin,searchText,createLatestSearch,visibleSearchPage,settleDebouncedQuery} from './search';
afterEach(()=>vi.unstubAllGlobals());
describe('administrative search',()=>{
 it('retries a canceled request when the settled query still equals the prior dispatch',()=>{
  expect(settleDebouncedQuery('amor','amor ',true)).toEqual({query:'amor',retry:true});
  expect(settleDebouncedQuery('amor','amor',true)).toEqual({query:'amor',retry:true});
  expect(settleDebouncedQuery('amor','amor',false)).toEqual({query:'amor',retry:false});
  expect(settleDebouncedQuery('amor','amor nuevo',true)).toEqual({query:'amor nuevo',retry:false});
 });
 it('never exposes a previous filter page under a new signature',()=>{
  const old={signature:'series=A',page:{items:[{id:'old'}],next_cursor:null,has_more:false,total_matching:1}};
  expect(visibleSearchPage(old,'series=B').items).toEqual([]);
  expect(visibleSearchPage(old,'series=B')).toBe(visibleSearchPage(old,'series=B'));
  expect(visibleSearchPage(old,'series=A').items).toEqual([{id:'old'}]);
 });
 it('ignores an old response as soon as the user changes the query',async()=>{
  const latest=createLatestSearch<number>();
  const seen:number[]=[];
  let finishOld:(value:number)=>void=()=>{};
  latest.run(()=>new Promise<number>(resolve=>{finishOld=resolve}),value=>seen.push(value));
  latest.invalidate();
  latest.run(()=>Promise.resolve(2),value=>seen.push(value));
  finishOld(1);
  await Promise.resolve();await Promise.resolve();
  expect(seen).toEqual([2]);
 });
 it('normalizes Spanish names without dropping digits',()=>{
  expect(searchText('  PELÍCULA   del año 2 ')).toBe('pelicula del ano 2');
 });
 it('sends full server filters and literal search text',()=>{
  const path=searchPath('movies',{q:'100% Amor',limit:25,genre:'Acción',published:'false',cursor:'a+b='});
  const url=new URL(path,'http://local');
  expect(url.pathname).toBe('/admin/search/movies');
  expect(Object.fromEntries(url.searchParams)).toEqual({q:'100% Amor',limit:'25',genre:'Acción',published:'false',cursor:'a+b='});
 });
 it('passes cancellation to network rather than filtering a downloaded catalogue',async()=>{
  const controller=new AbortController();
  const fetch=vi.fn().mockResolvedValue({ok:true,status:200,json:async()=>({items:[{id:'remote',title:'Última película'}],total_matching:1,has_more:false,next_cursor:null})});
  vi.stubGlobal('fetch',fetch);
  const result=await searchAdmin<{id:string}>('movies',{q:'ultima'},{token:'token',username:'editor',role:'CONTENT_MANAGER'},controller.signal);
  expect(result.items[0].id).toBe('remote');
  expect(fetch.mock.calls[0][0]).toContain('/admin/search/movies?q=ultima');
  expect(fetch.mock.calls[0][1].signal).toBe(controller.signal);
 });
});
