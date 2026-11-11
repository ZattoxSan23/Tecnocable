import test from 'node:test';
import assert from 'node:assert/strict';
import { writeFile } from 'node:fs/promises';
import { browser } from './browser.mjs';
import { origin,login,request,material,sale,updateSale,reviewOrder,scheduleRange } from './fixtures.mjs';

async function openAdmin(page, session) {
  await page.send('Page.navigate',{url:origin+'/admin/'});
  await page.until('document.readyState === "complete"');
  await page.evaluate(`localStorage.setItem('tcgo-admin',${JSON.stringify(JSON.stringify(session))})`);
  await page.send('Page.reload');
  await page.click('Anuncios');
}

test('una fecha y una franja generan las horas exactas sin pedir la hora dos veces', {timeout:60000},async t=>{
  const page=await browser();t.after(()=>page.close());
  const session=await login();await openAdmin(page,session);
  const campaign=await material(page,session);
  await page.click('Nueva venta');
  await page.fill('Empresa anunciante','Calendario comprensible');
  await page.fill('Nombre de esta publicidad','Una fecha y una franja');
  await page.click('Participación en un horario');await page.click('Siguiente');
  await page.click('Elegir una imagen guardada');await page.fill('Buscar imágenes',campaign.name);await page.click('Usar esta imagen');await page.click('Siguiente');
  const date=new Date(Date.now()+12*86400000).toISOString().slice(0,10);
  await scheduleRange(page,new Date(date+'T08:00:00-05:00'),new Date(date+'T09:00:00-05:00'));
  await page.until(`document.body.innerText.includes('1 hora seleccionada')`);
  assert.equal(await page.evaluate(`document.querySelectorAll('.ad-schedule-fields input[type="datetime-local"]').length`),0);
  await page.fill('Inicio de franja 1',23);await page.fill('Fin de franja 1',1);
  await page.until(`document.body.innerText.includes('2 horas seleccionadas')&&document.body.innerText.includes('termina al día siguiente')`);
  for (const [width,height] of [[390,844],[1024,768],[1440,1000]]) {
    await page.send('Emulation.setDeviceMetricsOverride',{width,height,deviceScaleFactor:1,mobile:false});
    await page.until('document.documentElement.scrollWidth <= innerWidth+1');
    try {await page.until(`(() => {const rect=document.querySelector('.ad-schedule-fields input[type="date"]').getBoundingClientRect();return rect.top>=0&&rect.bottom<innerHeight})()`);}
    catch(cause) {
      const capture=await page.send('Page.captureScreenshot',{format:'png'});await writeFile('/tmp/tcgo-ads-layout-failure.png',Buffer.from(capture.data,'base64'));
      throw new Error(String(cause)+' '+await page.evaluate(`JSON.stringify({width:innerWidth,height:innerHeight,scroll:scrollY,date:document.querySelector('.ad-schedule-fields input[type="date"]').getBoundingClientRect().toJSON(),summary:document.querySelector('.ad-sale-summary').open})`));
    }
    const capture=await page.send('Page.captureScreenshot',{format:'png'});
    await writeFile('/tmp/tcgo-ads-schedule-'+width+'.png',Buffer.from(capture.data,'base64'));
  }
  assert.deepEqual(page.exceptions,[]);
});

test('capacidades incompletas explican el problema y permiten consultar ventas', {timeout:60000},async t=>{
  const page=await browser();t.after(()=>page.close());
  const session=await login();
  await page.send('Page.addScriptToEvaluateOnNewDocument',{source:`(() => {const original=window.fetch;window.fetch=async(...args)=>{const response=await original(...args);if(String(args[0]).endsWith('/ads/capabilities')){const value=await response.json();delete value.playback.max_interval_seconds;delete value.playback.interval_step_seconds;return new Response(JSON.stringify(value),{status:200,headers:{'content-type':'application/json'}})}return response}})()`});
  await openAdmin(page,session);
  await page.click('Configuración');
  await page.until(`document.body.innerText.includes('La configuración de anuncios necesita actualizar la API')`);
  assert.equal(await page.evaluate(`[...document.querySelectorAll('button')].find(x=>x.textContent.trim()==='Guardar reglas'&&x.getClientRects().length)?.disabled`),true);
  assert.equal(await page.evaluate(`document.body.innerText.includes('pasos de 0 s')`),false);
  await page.click('Ventas');
  assert.deepEqual(page.exceptions,[]);
});

test('una revisión de política anterior se rechaza y la revisión nueva permite activar', {timeout:60000},async ()=>{
  const session=await login();const page=await browser();
  try {
    await openAdmin(page,session);const campaign=await material(page,session);
    const order=await request('/v1/admin/ads/orders',{token:session.token,method:'POST',body:sale(campaign,'IMPRESSIONS')});
    const candidate=await reviewOrder({...updateSale(order,{status:'ACTIVE'}),id:order.id},session.token);
    const p=await request('/v1/admin/ads/delivery-policy',{token:session.token});
    await request('/v1/admin/ads/delivery-policy',{token:session.token,method:'PUT',body:{...p,expected_version:p.version,interval_seconds:p.interval_seconds===1800?3600:1800}});
    const rejected=await request('/v1/admin/ads/orders/'+order.id,{token:session.token,method:'PATCH',body:candidate,status:409});
    assert.equal(rejected.error.code,'REVIEW_CHANGED');
    const refreshed=await reviewOrder({...updateSale(order,{status:'ACTIVE'}),id:order.id},session.token);
    const active=await request('/v1/admin/ads/orders/'+order.id,{token:session.token,method:'PATCH',body:refreshed});
    assert.equal(active.status,'ACTIVE');
    assert.ok(active.delivery_terms.acknowledged_risks.includes('UNRESERVED_VOLUME'));
    await request('/v1/admin/ads/orders/'+active.id,{token:session.token,method:'PATCH',body:updateSale(active,{status:'PAUSED'})});
  } finally {await page.close();}
});
