import test from 'node:test';
import assert from 'node:assert/strict';
import { browser } from './browser.mjs';
import { origin, login, material, request, sale, updateSale, reviewOrder } from './fixtures.mjs';

test('pausar y editar enseguida utiliza la versión guardada por el servidor', { timeout:60000 }, async t=>{
  const page=await browser(); t.after(()=>page.close());
  const session=await login();
  await page.send('Page.navigate',{url:origin+'/admin/'});
  await page.until('document.readyState === "complete"');
  await page.evaluate(`localStorage.setItem('tcgo-admin',${JSON.stringify(JSON.stringify(session))})`);
  await page.send('Page.reload'); await page.click('Anuncios');
  const campaign=await material(page,session);
  const draft=await request('/v1/admin/ads/orders',{token:session.token,method:'POST',body:sale(campaign,'IMPRESSIONS',{goal:20})});
  const active=await request('/v1/admin/ads/orders/'+draft.id,{token:session.token,method:'PATCH',body:await reviewOrder({...updateSale(draft,{status:'ACTIVE'}),id:draft.id},session.token)});
  await page.click('Ventas'); await page.fill('Buscar nombre o empresa',active.name); await page.click('Abrir detalle');
  await page.evaluate(`document.querySelector('.ad-sale-management').open=true`);
  await page.click('Pausar entregas');
  await page.until(`document.body.innerText.includes('pausada. Conserva reservas')`);
  await page.click('Editar acuerdo');
  await page.fill('Precio total acordado',123);
  await page.click('Siguiente'); await page.click('Guardar borrador');
  await page.until(`document.body.innerText.includes('Borrador guardado en el servidor')`);
  const saved=(await request('/v1/admin/ads/orders',{token:session.token})).items.find(x=>x.id===draft.id);
  assert.equal(saved.status,'PAUSED'); assert.equal(saved.price_minor,12300);
  assert.ok(saved.version>active.version+1);
  assert.deepEqual(page.exceptions,[]);
});
