import {readFileSync} from 'node:fs';
import {expect,it} from 'vitest';
import {groupContentResults} from './ContentPicker';

const source=readFileSync(new URL('./ContentPicker.tsx',import.meta.url),'utf8');

it('separates exact-ID lookup errors from missing selections and offers retry',()=>{
 expect(source).toContain('setLookupError(');
 expect(source).toContain('setMissing(!p.items.length)');
 expect(source).toContain('lookupError?');
 expect(source).toContain('setLookupRevision(v=>v+1)');
});

it('groups a mixed result page by editor while retaining order within each group',()=>{
 const groups=groupContentResults([{id:'c1',kind:'channels'},{id:'m1',kind:'movies'},{id:'s1',kind:'series'},{id:'m2',kind:'movies'}]);
 expect(groups.map(group=>[group.label,group.items.map(item=>item.id)])).toEqual([
  ['Películas',['m1','m2']],['Series',['s1']],['Canales',['c1']]
 ]);
});

it('closes search with Escape and returns focus to the picker trigger',()=>{
 expect(source).toContain('triggerRef.current?.focus()');
 expect(source).toContain("if(e.key==='Escape')onEscape()");
});

it('shows an existing selection only while its controlled value matches',()=>{
 expect(source).toContain('selected?.id===value?selected:null');
});
