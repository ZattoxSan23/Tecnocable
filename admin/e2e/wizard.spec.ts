import test from 'node:test';
import assert from 'node:assert/strict';
import { writeFile } from 'node:fs/promises';
import { browser } from './browser.mjs';
import { origin, credentials, login, material, request, sale, sql, scheduleRange, activateReviewed } from './fixtures.mjs';

const localHour = (date: Date) => new Date(+date - 5 * 3600000).toISOString().slice(0, 16);

async function reviewSavedSale(page, name: string) {
  await page.until(`document.body.innerText.includes('Paso 3 de 4') && document.body.innerText.includes(${JSON.stringify(name)})`);
  await page.click('Siguiente');
  await page.until(`document.body.innerText.includes('Paso 4 de 4') && document.body.innerText.includes(${JSON.stringify(name)})`);
}

test('Operador: crea y retoma publicidad desde la web', { timeout: 240000 }, async t => {
  const page = await browser();
  t.after(() => page.close());
  const session = await login();
  const initialPolicy = await request('/v1/admin/ads/delivery-policy', { token: session.token });
  if (initialPolicy.interval_seconds !== 3600) {
    await request('/v1/admin/ads/delivery-policy', { token: session.token, method: 'PUT', body: { ...initialPolicy, expected_version: initialPolicy.version, interval_seconds: 3600 } });
  }
  await page.send('Page.navigate', { url: origin + '/admin/' });
  await page.until('document.readyState === "complete"');
  await page.evaluate(`localStorage.setItem('tcgo-admin', ${JSON.stringify(JSON.stringify(session))})`);
  await page.send('Page.reload');
  await page.click('Anuncios');
  const campaign = await material(page, session);
  const name = `Recorrido web ${crypto.randomUUID()}`;
  const advertiser = `Empresa web ${crypto.randomUUID()}`;
  const materialName = `Material web ${crypto.randomUUID()}`;
  let shareName = '';
  const from = new Date(Math.ceil(Date.now() / 3600000) * 3600000 + 5 * 86400000);
  const to = new Date(+from + 2 * 86400000);

  await t.test('pasos comprensibles, navegación conserva el borrador y meta explícita', async () => {
    for (const title of ['Resumen', 'Ventas', 'Calendario', 'Imágenes', 'Resultados', 'Configuración']) {
      await page.until(`[...document.querySelectorAll('nav[aria-label="Publicidad"] button')].some(x => x.textContent.trim() === ${JSON.stringify(title)})`);
    }
    await page.click('Nueva venta');
    await page.fill('Empresa anunciante', advertiser);
    await page.fill('Nombre de esta publicidad', name);
    const dialogsBefore = page.dialogs.length;
    await page.click('Ventas');
    page.queueDialogAnswer(false);
    await page.click('Nueva venta');
    assert.equal(page.dialogs.length, dialogsBefore + 1, 'Abrir otra venta requiere decidir sobre el borrador');
    assert.match(page.dialogs.at(-1).message, /cambios sin guardar/i);
    assert.ok(await page.evaluate(`[...document.querySelectorAll('input')].some(x=>x.value===${JSON.stringify(name)}&&x.getClientRects().length)`));
    await page.click('Calendario');
    await page.click('Volver al borrador');
    await page.click('Apariciones del anuncio');
    await page.fill('Meta contratada', 10);
    assert.ok(await page.evaluate(`[...document.querySelectorAll('input')].some(x => x.value === ${JSON.stringify(name)} && x.getClientRects().length)`));
    await page.click('Siguiente');
    await page.until(`document.activeElement?.matches('h1,h2,h3,h4,[role="heading"]')`);
    await page.click('Elegir una imagen guardada');
    await page.fill('Buscar imágenes', campaign.name);
    await page.click('Usar esta imagen');
    await page.click('Reemplazar imagen y recortar');

    await page.fill('Descripción de la imagen', 'Promoción de prueba del asistente');
    await page.evaluate(`(async () => {
      const canvas=document.createElement('canvas');canvas.width=1920;canvas.height=135;
      const ctx=canvas.getContext('2d');ctx.fillStyle='#04334e';ctx.fillRect(0,0,1920,135);ctx.fillStyle='white';ctx.font='48px sans-serif';ctx.fillText('Prueba de creación desde la web',60,85);
      const blob=await new Promise(resolve=>canvas.toBlob(resolve,'image/png'));
      const transfer=new DataTransfer();transfer.items.add(new File([blob],'publicidad-web.png',{type:'image/png'}));
      const input=[...document.querySelectorAll('input[type="file"]')].find(x=>x.getClientRects().length);
      input.files=transfer.files;input.dispatchEvent(new Event('change',{bubbles:true}));
      const original=window.fetch;window.fetch=async(...args)=>{if(String(args[0]).endsWith('/admin/ad-assets')){window.fetch=original;throw new TypeError('Subida interrumpida de prueba')}return original(...args)};
    })()`);
    await page.click('Volver al asistente');
    await page.click('Reemplazar imagen y recortar');
    assert.ok(await page.evaluate(`document.querySelector('.guided-form')?.getClientRects().length`), 'Volver y reabrir conserva el material sin guardar');
    await page.click('Aplicar recorte y subir banner');
    await page.until(`document.body.innerText.includes('Subida interrumpida de prueba')`);
    assert.ok(await page.evaluate(`document.querySelector('.guided-form')?.getClientRects().length`));
    await page.click('Aplicar recorte y subir banner');
    await page.until(`document.body.innerText.includes('Banner recortado y cargado')`);
    await page.click('Guardar imagen y volver');
    await page.until(`document.body.innerText.includes(${JSON.stringify(name)}) && document.body.innerText.includes('Paso 2 de 4')`);
    assert.equal(sql(`SELECT published FROM ad_campaigns WHERE name='${name}'`), 'f', 'Guardar la imagen no publica antes de revisar la venta');
    await page.click('Siguiente');
    await scheduleRange(page, from, to);
    await page.evaluate(`document.querySelector('.ad-commercial-options').open=true`);
    await page.fill('Precio total acordado · S/', 25);
    await page.click('Siguiente');
    await page.until(`document.body.innerText.includes(${JSON.stringify(advertiser)}) && document.body.innerText.includes('10')`);
  });

  await t.test('doble clic y respuesta perdida conservan una sola venta', async () => {
    await page.loseNextResponse('/v1/admin/ads/orders');
    await page.evaluate(`(() => {const button = [...document.querySelectorAll('button')].find(x => x.textContent.trim() === 'Guardar borrador' && x.getClientRects().length && !x.disabled);if(!button)throw new Error('No hay acción de guardar');button.click();button.click()})()`);
    await page.until(`document.body.innerText.includes('Reintentar guardado pendiente')`);
    assert.equal(sql(`SELECT count(*) FROM ad_orders WHERE name='${name}'`), '1', 'La respuesta se perdió después de guardar realmente');
    await page.click('Ventas');
    await page.click('Nueva venta');
    await page.until(`document.body.innerText.includes('Primero recupera el guardado pendiente')`);
    await page.click('Reintentar guardado pendiente');
    await page.until(`document.body.innerText.includes('Guardado pendiente recuperado')`);
    const response = await request('/v1/admin/search/orders?' + new URLSearchParams({ q: name, limit: '10' }), { token: session.token });
    assert.equal(response.items.length, 1);
    assert.equal(response.items[0].advertiser, advertiser);
    assert.equal(response.items[0].goal, 10);
    assert.equal(response.items[0].price_minor, 2500);
    assert.equal(sql(`SELECT count(*) FROM ad_orders WHERE name='${name}'`), '1');
  });

  await t.test('la búsqueda encuentra el borrador y permite retomarlo después de recargar', async () => {
    await page.send('Page.reload');
    await page.click('Anuncios');
    await page.click('Ventas');
    await page.until(`[...document.querySelectorAll('input[type="search"]')].some(x=>x.getClientRects().length)`);
    const searchLabel = await page.evaluate(`[...document.querySelectorAll('input[type="search"]')].find(x=>x.getClientRects().length).closest('label').textContent.trim()`);
    assert.ok(searchLabel);
    await page.fill(searchLabel, name);
    await page.until(`document.body.innerText.includes(${JSON.stringify(name)}) && [...document.querySelectorAll('button')].filter(x=>x.textContent.trim()==='Abrir detalle'&&x.getClientRects().length).length===1`);
    await page.click('Abrir detalle');
    await page.click('Editar acuerdo');
    await reviewSavedSale(page, name);
    assert.ok(await page.evaluate(`document.body.innerText.includes(${JSON.stringify(advertiser)})`));
    await page.click('Cambiar meta');
    const restoredGoal = await page.evaluate(`(() => {const label=[...document.querySelectorAll('label')].find(x=>x.textContent.includes('Meta contratada')&&x.getClientRects().length);return label?.querySelector('input')?.value})()`);
    assert.equal(restoredGoal, '10');
  });

  await t.test('una venta guardada sin entregas cambia modalidad y fechas desde el asistente', async () => {
    await page.click('Perfiles diferentes');
    assert.equal(await page.evaluate(`document.querySelector('input[name="sale-mode"]:checked')?.getAttribute('aria-label')`), 'Perfiles diferentes');
    await page.fill('Meta contratada', 4);
    await page.click('Siguiente');
    await page.click('Siguiente');
    assert.ok(await page.evaluate(`document.body.innerText.includes('Horario guardado:')`));
    const beforeMove = (await request('/v1/admin/search/orders?' + new URLSearchParams({ q: name, limit: '10' }), { token: session.token })).items[0];
    const movedStart = new Date(Date.parse(`${localHour(new Date(beforeMove.ends_at)).slice(0, 10)}T12:00:00-05:00`) + 86400000);
    const movedEnd = new Date(+movedStart + 4 * 3600000);
    await scheduleRange(page, movedStart, movedEnd);
    assert.ok(await page.evaluate(`document.body.innerText.includes('horas conservadas')`));
    await page.click('Siguiente');
    await page.click('Guardar borrador');
    await page.until(`document.body.innerText.includes('Borrador guardado en el servidor')`);
    const changed = (await request('/v1/admin/search/orders?' + new URLSearchParams({ q: name, limit: '10' }), { token: session.token })).items[0];
    assert.equal(changed.mode, 'REACH');
    assert.equal(changed.goal, 4);
    assert.ok(changed.allowed_hours.every(h => Date.parse(h) >= Date.parse(changed.starts_at)));
    await page.click('Cambiar meta');
    await page.click('Apariciones del anuncio');
    await page.fill('Meta contratada', 10);
  });

  await t.test('la revisión final activa la venta guardada', async () => {
    await page.click('Siguiente');
    await page.click('Siguiente');
    await page.click('Siguiente');
    await activateReviewed(page);
    await page.until(`document.body.innerText.includes('Publicidad activada')`);
    assert.equal(sql(`SELECT status FROM ad_orders WHERE name='${name}'`), 'ACTIVE');
    assert.equal(sql(`SELECT count(*) FROM ad_orders WHERE name='${name}'`), '1');
    assert.equal(sql(`SELECT published FROM ad_campaigns WHERE name='${name}'`), 't', 'La activación explícita publica el material revisado');
  });

  await t.test('exclusividad de cuatro y seis partes se reserva y revisa antes de activar', async () => {
    shareName = `Exclusividad web ${crypto.randomUUID()}`;
    let shareFrom = new Date(+from + 3 * 86400000);
    let inventory;
    for (let attempt = 0; attempt < 12; attempt++) {
      inventory = await request('/v1/admin/ads/inventory?' + new URLSearchParams({ from: shareFrom.toISOString(), to: new Date(+shareFrom + 7200000).toISOString() }), { token: session.token });
      if (inventory.items.every(item => !item.order_id)) break;
      shareFrom = new Date(+shareFrom + 86400000);
    }
    assert.ok(inventory.items.every(item => !item.order_id), 'Se necesitan dos horas libres en la base de prueba');
    for (let i = 0; i < 2; i++) {
      const hour = new Date(+shareFrom + i * 3600000).toISOString();
      const slot = inventory.items.find(item => Date.parse(item.hour) === Date.parse(hour));
      await request('/v1/admin/ads/inventory/capacity', { token: session.token, method: 'PUT', body: { hour, capacity_parts: i === 0 ? 4 : 6, expected_version: slot.version } });
    }
    await page.click('Ventas');
    await page.click('Nueva venta');
    await page.fill('Empresa anunciante', advertiser);
    await page.fill('Nombre de esta publicidad', shareName);
    await page.click('Participación en un horario');
    await page.click('Siguiente');
    await page.click('Elegir una imagen guardada');
    await page.fill('Buscar imágenes', campaign.name);
    await page.click('Usar esta imagen');
    await page.until(`[...document.querySelectorAll('.sale-material img')].some(x=>x.getClientRects().length && x.complete && x.naturalWidth>0)`);
    await page.click('Siguiente');
    await scheduleRange(page, shareFrom, new Date(+shareFrom + 7200000));
    await page.until(`[...document.querySelectorAll('label')].some(x=>x.textContent.includes('Reservar todas las partes disponibles')&&x.getClientRects().length)`);
    await page.evaluate(`(() => {const label=[...document.querySelectorAll('label')].find(x=>x.textContent.includes('Reservar todas las partes disponibles')&&x.getClientRects().length);label.querySelector('input').click()})()`);
    await page.click('Guardar borrador y reservar');
    await page.until(`document.body.innerText.includes('lote reservado')`);
    assert.equal(sql(`SELECT status FROM ad_orders WHERE name='${shareName}'`), 'DRAFT', 'Reservar no activa automáticamente');
    assert.equal(sql(`SELECT count(*) FROM ad_inventory_slots s JOIN ad_orders o ON o.id=s.order_id WHERE o.name='${shareName}'`), '10');
    await page.click('Siguiente');
    await page.until(`/100(?:[.,]0)?\\s*%/.test(document.body.innerText)`);
    await activateReviewed(page);
    await page.until(`document.body.innerText.includes('Publicidad activada')`);
    assert.equal(sql(`SELECT status FROM ad_orders WHERE name='${shareName}'`), 'ACTIVE');
  });

  await t.test('rechazo definitivo de reserva pendiente permite corregir horario y volver a reservar', async () => {
    const starts = new Date(+from + 15 * 86400000);
    const ends = new Date(+starts + 3600000);
    const retryName = `Reserva corregible ${crypto.randomUUID()}`;
    await page.click('Ventas');
    await page.click('Nueva venta');
    await page.fill('Empresa anunciante', advertiser);
    await page.fill('Nombre de esta publicidad', retryName);
    await page.click('Participación en un horario');
    await page.click('Siguiente');
    await page.click('Elegir una imagen guardada');
    await page.fill('Buscar imágenes', campaign.name);
    await page.click('Usar esta imagen');
    await page.click('Siguiente');
    await scheduleRange(page, starts, ends);
    await page.fill('Total final de partes por hora', 1);
    await page.until(`[...document.querySelectorAll('label')].some(x=>x.textContent.includes('Reservar todas las partes disponibles')&&x.getClientRects().length)`);
    await page.evaluate(`(() => {const label=[...document.querySelectorAll('label')].find(x=>x.textContent.includes('Reservar todas las partes disponibles')&&x.getClientRects().length);const input=label.querySelector('input');if(input.checked)input.click()})()`);
    await page.evaluate(`(() => {const original=window.fetch;window.fetch=(...args)=>{
      if(String(args[0]).endsWith('/admin/ads/bookings')&&args[1]?.method==='POST'){
        window.fetch=original;return Promise.reject(new TypeError('Solicitud no enviada de prueba'));
      }return original(...args);
    }})()`);
    await page.click('Guardar borrador y reservar');
    await page.until(`document.body.innerText.includes('Reintentar guardado pendiente')`);
    assert.equal(sql(`SELECT count(*) FROM ad_inventory_slots s JOIN ad_orders o ON o.id=s.order_id WHERE o.name='${retryName}'`), '0');
    const competing = await request('/v1/admin/ads/orders', { token: session.token, method: 'POST', body: sale(campaign, 'SHARE', {
      starts_at: starts.toISOString(), ends_at: ends.toISOString(),
    }) });
    await request('/v1/admin/ads/bookings', { token: session.token, method: 'POST', body: {
      request_id: crypto.randomUUID(), order_id: competing.id, hours: [starts.toISOString()], slots: 0, exclusive: true,
    } });
    await page.click('Reintentar guardado pendiente');
    await page.until(`!document.body.innerText.includes('Reintentar guardado pendiente') && [...document.querySelectorAll('[role="alert"]')].some(x=>x.getClientRects().length)`);
    await scheduleRange(page, new Date(+starts + 86400000), new Date(+ends + 86400000));
    await page.click('Guardar horario y reservas');
    await page.until(`document.body.innerText.includes('Fechas y reservas guardadas')`);
    assert.equal(sql(`SELECT count(*) FROM ad_orders WHERE name='${retryName}'`), '1');
    assert.equal(sql(`SELECT count(*) FROM ad_inventory_slots s JOIN ad_orders o ON o.id=s.order_id WHERE o.name='${retryName}'`), '1', 'Una nueva intención válida reserva después del 409');
  });

  await t.test('una reserva pendiente del calendario se recupera al volver a la sección', async () => {
    const day = localHour(new Date(+from + 20 * 86400000)).slice(0, 10);
    const starts = new Date(`${day}T00:00:00-05:00`);
    const calendarOrder = await request('/v1/admin/ads/orders', { token: session.token, method: 'POST', body: sale(campaign, 'SHARE', {
      starts_at: starts.toISOString(), ends_at: new Date(+starts + 86400000).toISOString(),
    }) });
    await page.click('Calendario');
    await page.fill('Día · Perú', day);
    await page.click('Buscar publicidad a reservar');
    await page.fill('Buscar publicidad a reservar', calendarOrder.name);
    await page.click(`${calendarOrder.name} · ${calendarOrder.advertiser}`);
    await page.until(`(() => {const input=[...document.querySelectorAll('input[type="checkbox"][aria-label^="Seleccionar"]')].find(x=>x.getClientRects().length&&!x.disabled);if(!input)return false;input.click();return true})()`);
    await page.loseNextResponse('/v1/admin/ads/bookings');
    await page.click('Reservar horas seleccionadas');
    await page.until(`document.body.innerText.includes('La respuesta anterior no llegó')`);
    assert.equal(sql(`SELECT count(*) FROM ad_inventory_slots WHERE order_id='${calendarOrder.id}'`), '1');
    await page.click('Audiencia y consumo');
    await page.until(`!!document.querySelector('nav[aria-label="Publicidad"]')`);
    await page.click('Resumen');
    await page.click('Calendario');
    await page.click('Reintentar reserva pendiente');
    await page.until(`document.body.innerText.includes('Participaciones reservadas') && !document.body.innerText.includes('La respuesta anterior no llegó')`);
    assert.equal(sql(`SELECT count(*) FROM ad_inventory_slots WHERE order_id='${calendarOrder.id}'`), '1', 'Recuperar no añade otra parte');
    await page.until(`(() => {const input=[...document.querySelectorAll('input[type="checkbox"][aria-label^="Seleccionar"]')].find(x=>x.getClientRects().length&&!x.disabled);if(!input)return false;if(!input.checked)input.click();return true})()`);
    await page.loseNextResponse('/v1/admin/ads/bookings', 'DELETE');
    await page.click('Liberar partes seleccionadas');
    assert.match(page.dialogs.at(-1)?.message ?? '', /liberar.*parte/i, 'Liberar capacidad pide una revisión explícita');
    await page.until(`document.body.innerText.includes('La respuesta anterior no llegó')`);
    assert.equal(sql(`SELECT count(*) FROM ad_inventory_slots WHERE order_id='${calendarOrder.id}'`), '0');
    await page.click('Resumen');
    await page.click('Calendario');
    await page.click('Reintentar liberación pendiente');
    await page.until(`document.body.innerText.includes('Participaciones liberadas') && !document.body.innerText.includes('La respuesta anterior no llegó')`);
    assert.equal(sql(`SELECT count(*) FROM ad_inventory_slots WHERE order_id='${calendarOrder.id}'`), '0', 'Recuperar DELETE no vuelve a liberar ni informa una reserva');
  });

  await t.test('resultados y CSV comparten el corte; un fallo de red conserva la última respuesta', async () => {
    const reportAdvertiser = `Informe web ${crypto.randomUUID()}`;
    const order = await request('/v1/admin/ads/orders', { token: session.token, method: 'POST', body: sale(campaign, 'IMPRESSIONS', {
      advertiser: reportAdvertiser, goal: 10, starts_at: new Date(Date.now() - 2 * 86400000).toISOString(),
    }) });
    const profile = crypto.randomUUID();
    for (let i = 1; i <= 3; i++) {
      const created = new Date(Date.now() - i * 3600000).toISOString();
      sql(`INSERT INTO ad_delivery_opportunities(cycle_id,profile_id,customer_ref,playback_id,order_id,campaign_id,state,created_at,expires_at,authorized_at,confirmed_at,display_seconds,asset_url,alt_text,height_fraction)
        VALUES('${crypto.randomUUID()}','${profile}','report-web-fixture','${crypto.randomUUID()}','${order.id}','${campaign.id}','CONFIRMED','${created}','${created}'::timestamptz+interval '30 seconds','${created}','${created}'::timestamptz+interval '2 seconds',10,'https://example.invalid/test.png','Fixture aislado',0.125);`);
    }
    sql(`UPDATE ad_orders SET confirmed=3 WHERE id='${order.id}';`);
    await page.evaluate(`(() => {const original=window.fetch;window.__reportRequests=0;window.fetch=async(...args)=>{const response=await original(...args);if(String(args[0]).includes('/ads/analytics')&&response.ok){window.__reportRequests++;window.__lastAdReport=await response.clone().json()}return response}})()`);
    await page.click('Resultados');
    await page.fill('Empresa anunciante · nombre exacto', reportAdvertiser);
    const metric = (label: string) => `(() => {const term=[...document.querySelectorAll('dt')].find(x=>x.textContent.trim()===${JSON.stringify(label)}&&x.getClientRects().length);return term?.nextElementSibling?.textContent.trim()})()`;
    await page.until(`${metric('Apariciones confirmadas')} === '3' && ${metric('Perfiles diferentes')} === '1'`);
    const slowAdvertiser = `${reportAdvertiser} sin coincidencias`;
    await page.evaluate(`(() => {const original=window.fetch;window.__slowReportReady=false;window.fetch=async(...args)=>{
      const url=new URL(String(args[0]),location.origin);
      if(url.pathname.endsWith('/ads/analytics')&&url.searchParams.get('advertiser')===${JSON.stringify(slowAdvertiser)}){
        window.fetch=original;
        const response=await original(args[0],{...args[1],signal:undefined});const body=await response.text();
        window.__slowReportReady=true;await new Promise(resolve=>window.__releaseSlowReport=resolve);
        return new Response(body,{status:response.status,headers:response.headers});
      }return original(...args);
    }})()`);
    await page.fill('Empresa anunciante · nombre exacto', slowAdvertiser);
    await page.until('window.__slowReportReady');
    await page.fill('Empresa anunciante · nombre exacto', reportAdvertiser);
    await page.until(`${metric('Apariciones confirmadas')} === '3' && ${metric('Perfiles diferentes')} === '1'`);
    await page.until(`window.__lastAdReport?.filters.advertiser === ${JSON.stringify(reportAdvertiser.toLowerCase())} && !document.body.innerText.includes('Actualizando resultados')`);
    await page.evaluate('window.__releaseSlowReport(); new Promise(requestAnimationFrame)');
    assert.equal(await page.evaluate(metric('Apariciones confirmadas')), '3', 'La consulta anterior tardía no reemplaza el filtro actual con cero');
    const report = await page.evaluate('window.__lastAdReport');
    const reportRequests = await page.evaluate('window.__reportRequests');
    await page.evaluate(`(() => {const original=URL.createObjectURL;URL.createObjectURL=blob=>{window.__exportedCSV=blob.text();return original.call(URL,blob)}})()`);
    await page.click('Exportar CSV de este corte');
    const csv = await page.evaluate('window.__exportedCSV');
    assert.ok(csv.includes(reportAdvertiser.toLowerCase()), 'CSV conserva el filtro efectivo');
    assert.ok(csv.includes('"TOTAL","3","1","3","0","0","0"'), 'CSV conserva apariciones, únicos y estados');
    assert.ok(csv.includes(report.as_of), 'CSV conserva el instante de lectura');
    assert.equal(await page.evaluate('window.__reportRequests'), reportRequests, 'Exportar no consulta cifras nuevas');
    const before = await page.evaluate(metric('Apariciones confirmadas'));
    await page.send('Network.enable');
    await page.send('Network.emulateNetworkConditions', { offline: true, latency: 0, downloadThroughput: -1, uploadThroughput: -1 });
    await page.click('Actualizar resultados');
    await page.until(`[...document.querySelectorAll('[role="alert"]')].some(x=>x.getClientRects().length)`);
    assert.equal(await page.evaluate(metric('Apariciones confirmadas')), before, 'El fallo no convierte datos previos en cero');
    await page.send('Network.emulateNetworkConditions', { offline: false, latency: 0, downloadThroughput: -1, uploadThroughput: -1 });
    await page.click('Actualizar resultados');
    await page.until(`![...document.querySelectorAll('[aria-label="Informe de resultados publicitarios"] [role="alert"]')].some(x=>x.getClientRects().length)`);
  });

  await t.test('pantalla estrecha, ampliación y teclado mantienen controles utilizables', async () => {
    for (const [width, height, scale, label] of [[1440, 1050, 1, 'desktop'], [720, 525, 2, '200-percent'], [390, 844, 1, 'mobile']] as const) {
      await page.send('Emulation.setDeviceMetricsOverride', { width, height, deviceScaleFactor: scale, mobile: false });
      await page.until('document.documentElement.scrollWidth <= innerWidth + 1');
      const capture = await page.send('Page.captureScreenshot', { format: 'png' });
      await writeFile(`/tmp/tcgo-ads-results-${label}.png`, Buffer.from(capture.data, 'base64'));
    }
    await page.send('Input.dispatchKeyEvent', { type: 'keyDown', key: 'Tab', code: 'Tab', windowsVirtualKeyCode: 9 });
    await page.send('Input.dispatchKeyEvent', { type: 'keyUp', key: 'Tab', code: 'Tab', windowsVirtualKeyCode: 9 });
    assert.ok(await page.evaluate(`document.activeElement !== document.body && document.activeElement?.getClientRects().length > 0`));
  });

  await t.test('configuración de producción y resolución explícita de cambios simultáneos', async () => {
    const before = sql('SELECT count(*) FROM ad_delivery_opportunities');
    const policyBefore = await request('/v1/admin/ads/delivery-policy', { token: session.token });
    await page.click('Configuración');
    const overview = await request('/v1/admin/ads/overview', { token: session.token });
    await page.until(`document.body.innerText.includes(${JSON.stringify(`${overview.affected_active_orders} ventas activas afectadas por la pausa global.`)})`);
    assert.equal(await page.evaluate(`document.body.innerText.includes('Simular configuración') || document.body.innerText.includes('Comprobar un caso de espectador')`), false, 'La configuración de producción no ofrece ensayos locales');
    assert.equal(sql('SELECT count(*) FROM ad_delivery_opportunities'), before);
    assert.deepEqual(await request('/v1/admin/ads/delivery-policy', { token: session.token }), policyBefore);

    const daypartName = `Franja pendiente ${crypto.randomUUID().slice(0, 8)}`;
    const packageName = `Paquete prueba ${crypto.randomUUID().slice(0, 8)}`;
    await page.fill('Nombre de franja', daypartName);
    await page.click('Agregar paquete sugerido');
    await page.fill('Nombre del paquete', packageName);
    await page.fill('Precio sugerido · S/', '19.99');

    // Otro administrador guarda mientras esta pestaña conserva su versión.
    await request('/v1/admin/ads/delivery-policy', { token: session.token, method: 'PUT', body: { ...policyBefore, expected_version: policyBefore.version } });
    await page.fill('Tiempo de reproducción entre oportunidades', 120);
    await page.click('Guardar reglas');
    assert.match(page.dialogs.at(-1)?.message ?? '', /toda la plataforma/i, 'El cambio global pide revisión explícita');
    await page.until(`document.body.innerText.includes('Conservar mis cambios y usar versión actual')`);
    assert.equal((await request('/v1/admin/ads/delivery-policy', { token: session.token })).interval_seconds, 3600, 'La versión obsoleta no sobrescribe el servidor');
    await page.click('Conservar mis cambios y usar versión actual');
    await page.click('Guardar reglas');
    await page.until(`document.body.innerText.includes('Configuración guardada')`);
    assert.equal((await request('/v1/admin/ads/delivery-policy', { token: session.token })).interval_seconds, 7200, 'La decisión explícita conserva el cambio del operador');
    await page.until(`[...document.querySelectorAll('input')].some(x=>x.value===${JSON.stringify(daypartName)}&&x.getClientRects().length)`);
    assert.ok(!(await request('/v1/admin/ads/business-settings', { token: session.token })).dayparts.some(item => item.name === daypartName), 'Guardar reglas conserva las plantillas pendientes sin guardarlas por accidente');
    await page.fill('Tiempo de reproducción entre oportunidades', 180);
    await page.click('Guardar plantillas');
    let savedBusiness;
    for (let i = 0; i < 50; i++) {
      savedBusiness = await request('/v1/admin/ads/business-settings', { token: session.token });
      if (savedBusiness.suggested_packages.some(item => item.name === packageName)) break;
      await new Promise(resolve => setTimeout(resolve, 100));
    }
    assert.equal(savedBusiness.suggested_packages.find(item => item.name === packageName)?.price_minor, 1999, 'S/ 19.99 se guarda como 1999 céntimos enteros');
    const pendingInterval = await page.evaluate(`(() => {const label=[...document.querySelectorAll('label')].find(x=>x.textContent.includes('Tiempo de reproducción entre oportunidades')&&x.getClientRects().length);return label?.querySelector('input')?.value})()`);
    assert.equal(pendingInterval, '180', 'Guardar plantillas conserva el cambio de intervalo aún sin guardar');
    assert.equal((await request('/v1/admin/ads/delivery-policy', { token: session.token })).interval_seconds, 7200, 'Guardar plantillas mantiene las reglas pendientes sin enviarlas');
    await page.click('Resultados');
    await page.click('Ver Audiencia y consumo');
    await page.until(`document.body.innerText.includes('Audiencia y consumo') && !document.querySelector('nav[aria-label="Publicidad"]')`);
  });
  await t.test('una sesión vencida durante creación explica el acceso y permite retomar el borrador', async () => {
    const draft = await request('/v1/admin/ads/orders', { token: session.token, method: 'POST', body: sale(campaign, 'IMPRESSIONS', { goal: 5 }) });
    const before = sql('SELECT count(*) FROM ad_orders');
    await page.click('Anuncios');
    await page.click('Ventas');
    const searchLabel = await page.evaluate(`[...document.querySelectorAll('input[type="search"]')].find(x=>x.getClientRects().length).closest('label').textContent.trim()`);
    await page.fill(searchLabel, draft.name);
    await page.until(`[...document.querySelectorAll('button')].filter(x=>x.textContent.trim()==='Abrir detalle'&&x.getClientRects().length).length===1`);
    await page.click('Abrir detalle');
    await page.click('Editar acuerdo');
    await reviewSavedSale(page, draft.name);
    await page.click('Cambiar meta');
    await page.fill('Meta contratada', 6);
    await page.click('Siguiente');
    await page.click('Siguiente');
    await page.click('Siguiente');
    await page.evaluate(`(() => {const original=window.fetch;window.fetch=(url,options)=>{
      if(String(url).includes('/admin/ads/orders/')&&options?.method==='PATCH'){
        window.fetch=original;return original(url,{...options,headers:{...options.headers,Authorization:'Bearer expired-test-token'}});
      }return original(url,options);
    }})()`);
    await page.click('Guardar borrador');
    await page.until(`document.body.innerText.includes('Administración de contenido') && !!document.querySelector('input[type="password"]')`);
    assert.ok(await page.evaluate(`/sesi[oó]n.*(?:venci|expir)|vuelve a (?:ingresar|iniciar)/i.test(document.body.innerText)`), 'El acceso explica por qué debe identificarse de nuevo');
    assert.equal(await page.evaluate(`localStorage.getItem('tcgo-admin')`), null);
    assert.equal(sql('SELECT count(*) FROM ad_orders'), before);
    await page.fill('Usuario', credentials.username);
    await page.fill('Contraseña', credentials.password);
    await page.click('Ingresar');
    await page.click('Anuncios');
    await page.click('Ventas');
    await page.fill(searchLabel, draft.name);
    await page.until(`[...document.querySelectorAll('button')].filter(x=>x.textContent.trim()==='Abrir detalle'&&x.getClientRects().length).length===1`);
    await page.click('Abrir detalle');
    await page.click('Editar acuerdo');
    await reviewSavedSale(page, draft.name);
    await page.click('Cambiar meta');
    assert.equal(await page.evaluate(`(() => {const label=[...document.querySelectorAll('label')].find(x=>x.textContent.includes('Meta contratada')&&x.getClientRects().length);return label.querySelector('input').value})()`), '5', 'Reabre los datos guardados y no inventa que el cambio local se conservó');
    assert.equal(sql(`SELECT count(*) FROM ad_orders WHERE id='${draft.id}'`), '1');
  });
  await t.test('una venta con reservas ofrece iniciar otra sin alterar el contrato original', async () => {
    await page.click('Ventas');
    const searchLabel = await page.evaluate(`[...document.querySelectorAll('input[type="search"]')].find(x=>x.getClientRects().length).closest('label').textContent.trim()`);
    await page.fill(searchLabel, shareName);
    await page.until(`[...document.querySelectorAll('button')].filter(x=>x.textContent.trim()==='Abrir detalle'&&x.getClientRects().length).length===1`);
    await page.click('Abrir detalle');
    await page.click('Editar acuerdo');
    await reviewSavedSale(page, shareName);
    await page.click('Cambiar meta');
    await page.click('Empezar otra venta con estos datos');
    assert.ok(await page.evaluate(`document.body.innerText.includes('Borrador en esta pestaña')`));
    assert.equal(sql(`SELECT status || ':' || mode FROM ad_orders WHERE name='${shareName}'`), 'ACTIVE:SHARE');
  });
  assert.deepEqual(page.exceptions, [], 'Sin excepciones JavaScript en el asistente');
});
