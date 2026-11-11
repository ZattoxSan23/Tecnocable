import test from 'node:test';
import assert from 'node:assert/strict';
import { browser } from './browser.mjs';
import { origin, login, material, request, sale, sql } from './fixtures.mjs';

async function openAdmin(page, session) {
  await page.send('Page.navigate', { url: origin + '/admin/' });
  await page.until('document.readyState === "complete"');
  await page.evaluate(`localStorage.setItem('tcgo-admin', ${JSON.stringify(JSON.stringify(session))})`);
  await page.send('Page.reload');
  await page.click('Anuncios');
}

test('editar y eliminar una imagen sin ventas desde el asistente', { timeout: 90000 }, async t => {
  const page = await browser();
  t.after(() => page.close());
  const session = await login();
  await openAdmin(page, session);
  const campaign = await material(page, session);
  await page.click('Nueva venta');
  await page.fill('Empresa anunciante', 'Editor aislado');
  await page.fill('Nombre de esta publicidad', 'Venta de edición');
  await page.click('Apariciones del anuncio');
  await page.fill('Meta contratada', 1);
  await page.click('Siguiente');
  await page.click('Elegir una imagen guardada');
  await page.fill('Buscar imágenes', campaign.name);
  await page.click('Usar esta imagen');
  await page.click('Editar imagen');
  await page.until(`[...document.querySelectorAll('.guided-form input')].some(x=>x.value===${JSON.stringify(campaign.name)}&&x.getClientRects().length)`);
  const name = `Imagen editada ${crypto.randomUUID()}`;
  for (const [label, value] of [['Nombre de la imagen', name], ['Descripción de la imagen', 'Imagen comercial editada']]) {
    await page.evaluate(`(() => {const input=[...document.querySelectorAll('label')].find(x=>x.textContent.startsWith(${JSON.stringify(label)})&&x.getClientRects().length).querySelector('input');input.focus();input.setSelectionRange(0,input.value.length)})()`);
    await page.send('Input.insertText', { text: value });
    assert.equal(await page.evaluate(`(() => [...document.querySelectorAll('label')].find(x=>x.textContent.startsWith(${JSON.stringify(label)})&&x.getClientRects().length).querySelector('input').value)()`), value, `${label} aceptó texto del teclado`);
  }
  assert.equal(await page.evaluate(`(() => [...document.querySelectorAll('label')].find(x=>x.textContent.startsWith('Nombre de la imagen')&&x.getClientRects().length).querySelector('input').value)()`), name);
  assert.equal(await page.evaluate(`[...document.querySelectorAll('input[type="datetime-local"]')].filter(x=>x.getClientRects().length).length`), 0);
  await page.click('Guardar imagen y volver');
  await page.until(`document.body.innerText.includes('Paso 2 de 4') && ![...document.querySelectorAll('.guided-form')].some(x=>x.getClientRects().length)`);
  assert.equal(sql(`SELECT name FROM ad_campaigns WHERE id='${campaign.id}'`), name, 'la imagen editada se guardó en PostgreSQL');
  const saved = (await request('/v1/admin/search/campaigns?' + new URLSearchParams({ id: campaign.id, limit: '1' }), { token: session.token })).items[0];
  assert.equal(saved.name, name);
  assert.equal(saved.alt_text, 'Imagen comercial editada');
  assert.equal(saved.asset_id, campaign.asset_id);
  assert.equal(saved.starts_at, null);
  assert.equal(saved.ends_at, null);
  await page.click('Editar imagen');
  await page.until(`[...document.querySelectorAll('.guided-form input')].some(x=>x.value===${JSON.stringify(name)}&&x.getClientRects().length)`);
  await page.click('Eliminar publicidad');
  await page.until(`document.body.innerText.includes('Eliminar material definitivamente')`);
  await page.click('Sí, eliminar material');
  await page.until(`document.body.innerText.includes('Material eliminado definitivamente')`);
  const found = await request('/v1/admin/search/campaigns?' + new URLSearchParams({ id: campaign.id, limit: '1' }), { token: session.token });
  assert.equal(found.items.length, 0);
  assert.deepEqual(page.exceptions, []);
});

test('una venta vinculada protege la imagen frente a eliminación definitiva', { timeout: 90000 }, async t => {
  const page = await browser();
  t.after(() => page.close());
  const session = await login();
  await openAdmin(page, session);
  const campaign = await material(page, session);
  const order = await request('/v1/admin/ads/orders', { token: session.token, method: 'POST', body: sale(campaign, 'IMPRESSIONS') });
  assert.ok(order.id);
  const blocked = await request(`/v1/admin/ads/${campaign.id}/permanent`, { token: session.token, method: 'DELETE', status: 409 });
  assert.equal(blocked.error.code, 'CAMPAIGN_HAS_ORDERS');
  const intact = await request('/v1/admin/search/campaigns?' + new URLSearchParams({ id: campaign.id, limit: '1' }), { token: session.token });
  assert.equal(intact.items.length, 1);
});
