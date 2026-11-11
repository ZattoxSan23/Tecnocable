import test from 'node:test';
import assert from 'node:assert/strict';
import { writeFile } from 'node:fs/promises';
import { browser } from './browser.mjs';
import { origin, login, request, material, sql, scheduleRange } from './fixtures.mjs';

async function openAdmin(page, session) {
  await page.send('Page.navigate', { url: origin + '/admin/' });
  await page.until('document.readyState === "complete"');
  await page.evaluate(`localStorage.setItem('tcgo-admin',${JSON.stringify(JSON.stringify(session))})`);
  await page.send('Page.reload');
  await page.click('Anuncios');
}
async function startSale(page, campaign, mode, name) {
  await page.click('Nueva venta');
  await page.fill('Empresa anunciante', 'Empresa de opciones claras');
  await page.fill('Nombre de esta publicidad', name);
  await page.click(mode);
  if (mode !== 'Participación en un horario') await page.fill('Meta contratada', 100);
  await page.click('Siguiente');
  await page.click('Elegir una imagen guardada');
  await page.fill('Buscar imágenes', campaign.name);
  await page.click('Usar esta imagen');
  await page.click('Siguiente');
  await page.until(`document.body.innerText.includes('Paso 3 de 4')`);
}

test('biblioteca muestra un archivo una vez y reutilizarlo no sube otra imagen', { timeout: 90000 }, async t => {
  const page = await browser(); t.after(() => page.close());
  const session = await login(); await openAdmin(page, session);
  const campaign = await material(page, session);
  const prefix = 'Biblioteca ' + crypto.randomUUID();
  const copy = await request('/v1/admin/ads', { token: session.token, method: 'POST', status: 201, body: { ...campaign, name: prefix, published: false } });
  await request('/v1/admin/ads', { token: session.token, method: 'POST', status: 201, body: { ...campaign, name: prefix + ' otra venta', published: false } });
  const assetsBefore = sql('SELECT count(*) FROM assets');
  await page.click('Imágenes'); await page.fill('Buscar imágenes', prefix);
  await page.until(`document.querySelectorAll('.ad-image-library .ad-image-tile').length === 1`);
  assert.equal(await page.evaluate(`document.querySelectorAll('.ad-image-library .ad-image-tile img').length`), 1);
  assert.ok(await page.evaluate(`document.body.innerText.includes('Cada archivo aparece una sola vez')`));
  for (const [width, height] of [[390,844],[1024,768],[1440,1000]]) {
    await page.send('Emulation.setDeviceMetricsOverride', { width, height, deviceScaleFactor: 1, mobile: false });
    await page.until('document.documentElement.scrollWidth <= innerWidth + 1');
    const image = await page.send('Page.captureScreenshot', { format: 'png' });
    await writeFile('/tmp/tcgo-ads-images-' + width + '.png', Buffer.from(image.data, 'base64'));
  }
  await page.click('Usar esta imagen');
  await page.fill('Empresa anunciante', 'Empresa biblioteca');
  await page.fill('Nombre de esta publicidad', 'Reutilización sin subir archivo');
  await page.click('Apariciones del anuncio'); await page.fill('Meta contratada', 1);
  await page.click('Siguiente');
  await page.until(`!![...document.querySelectorAll('.sale-material img')].find(x=>x.getClientRects().length)`);
  assert.equal(sql('SELECT count(*) FROM assets'), assetsBefore);
  assert.ok(copy.asset_id === campaign.asset_id);
  assert.deepEqual(page.exceptions, []);
});

test('participaciones guarda precio total y repetición antes de reservar', { timeout: 90000 }, async t => {
  const page = await browser(); t.after(() => page.close());
  const session = await login(); await openAdmin(page, session);
  const campaign = await material(page, session);
  const name = 'Condiciones SHARE ' + crypto.randomUUID();
  await startSale(page, campaign, 'Participación en un horario', name);
  const day = new Date(Date.now() + 15*86400000).toISOString().slice(0,10);
  await scheduleRange(page, new Date(day + 'T11:00:00-05:00'), new Date(new Date(day + 'T12:00:00-05:00').getTime()+86400000));
  assert.equal(await page.evaluate(`document.querySelectorAll('[name="sale-pace"]').length`), 0);
  await page.fill('Precio total acordado', 200);
  await page.fill('Máximo de apariciones por perfil en toda esta venta', 'once');
  await page.until(`document.body.innerText.includes('no volverá a verlo durante las demás horas o días')`);
  assert.ok(await page.evaluate(`(() => {const a=document.querySelector('.ad-commercial-options');const b=[...document.querySelectorAll('button')].find(x=>x.textContent.trim()==='Guardar borrador y reservar');return !!(a.compareDocumentPosition(b)&Node.DOCUMENT_POSITION_FOLLOWING)})()`));
  const capture = await page.send('Page.captureScreenshot', { format: 'png', captureBeyondViewport: true });
  await writeFile('/tmp/tcgo-ads-commercial-share.png', Buffer.from(capture.data, 'base64'));
  await page.click('Guardar borrador y reservar');
  await page.until(`document.body.innerText.includes('Borrador guardado y lote reservado')`);
  const orders = await request('/v1/admin/search/orders?' + new URLSearchParams({ q: name, limit: '25' }), { token: session.token });
  assert.equal(orders.items.length, 1);
  assert.equal(orders.items[0].price_minor, 20000);
  assert.equal(orders.items[0].per_profile_cap, 1);
  assert.equal(orders.items[0].pace, 'ASAP');
  assert.equal(orders.items[0].allowed_hours.length, 2);
  assert.equal(sql(`SELECT count(*) FROM ad_inventory_slots WHERE order_id='${orders.items[0].id}'`), '2');
  await page.send('Page.reload'); await page.click('Anuncios'); await page.click('Ventas');
  await page.fill('Buscar nombre o empresa', name); await page.click('Abrir detalle');
  await page.until(`document.body.innerText.includes('Una vez en toda la venta')`);
  assert.deepEqual(page.exceptions, []);
});

test('cambiar modalidad muestra solo ritmo o repetición que realmente aplica', { timeout: 90000 }, async t => {
  const page = await browser(); t.after(() => page.close());
  const session = await login(); await openAdmin(page, session);
  const campaign = await material(page, session);
  await startSale(page, campaign, 'Apariciones del anuncio', 'Prueba de modalidades');
  await page.fill('Máximo de apariciones por perfil en toda esta venta', 'n');
  await page.fill('Veces por perfil en toda la venta', 3);
  await page.evaluate(`document.querySelector('.ad-commercial-pace').open=true`);
  await page.fill('Entrega de la meta', 'EVEN');
  await page.click('Anterior'); await page.click('Anterior');
  await page.click('Perfiles diferentes'); await page.fill('Meta contratada', 100);
  await page.click('Siguiente'); await page.click('Siguiente');
  assert.equal(await page.evaluate(`document.querySelectorAll('[name="sale-cap"]').length`), 0);
  assert.ok(await page.evaluate(`document.body.innerText.includes('Cada perfil participa una vez')`));
  assert.equal(await page.evaluate(`document.querySelector('[name="sale-pace"]').value`), 'ASAP');
  await page.click('Anterior'); await page.click('Anterior'); await page.click('Participación en un horario');
  await page.click('Siguiente'); await page.click('Siguiente');
  assert.equal(await page.evaluate(`document.querySelectorAll('[name="sale-pace"]').length`), 0);
  assert.equal(await page.evaluate(`document.querySelector('[name="sale-cap"]').value`), 'none');
  assert.deepEqual(page.exceptions, []);
});
