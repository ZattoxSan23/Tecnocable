import test from 'node:test';
import assert from 'node:assert/strict';
import { writeFile } from 'node:fs/promises';
import { fileURLToPath } from 'node:url';
import { createServer } from 'vite';
import { browser } from './browser.mjs';
import { origin, login, request, material, sale, updateSale, reviewOrder, sql, scheduleRange } from './fixtures.mjs';

async function openAdmin(page, session) {
  await page.send('Page.navigate', { url: origin + '/admin/' });
  await page.until('document.readyState === "complete"');
  await page.evaluate(`localStorage.setItem('tcgo-admin', ${JSON.stringify(JSON.stringify(session))})`);
  await page.send('Page.reload'); await page.click('Anuncios');
}
async function editOrder(page, name) {
  await page.click('Ventas'); await page.fill('Buscar nombre o empresa', name);
  await page.until(`[...document.querySelectorAll('button')].filter(x=>x.getClientRects().length&&x.textContent.trim()==='Abrir detalle').length===1`);
  await page.click('Abrir detalle'); await page.click('Editar acuerdo');
  await page.until(`document.body.innerText.includes('Paso 3 de 4')`);
}
async function saveReviewed(page) {
  await page.click('Preparar revisión');
  await page.until(`(() => {const x=document.querySelector('.ad-review-acceptance input');if(!x||x.disabled)return false;if(!x.checked)x.click();return true})()`);
  await page.click('Guardar cambios revisados');
  await page.until(`document.body.innerText.includes('Cambios revisados y guardados')`);
}

test('ampliar 12–13 a 12–15 conserva las partes propias aunque la hora original esté llena', { timeout: 120000 }, async t => {
  const page = await browser(); t.after(() => page.close());
  const session = await login(); await openAdmin(page, session);
  const campaign = await material(page, session);
  const admin = (path, opts = {}) => request('/v1/admin/ads' + path, { token: session.token, ...opts });
  const date = new Date(Date.now()+18*86400000).toISOString().slice(0,10);
  const from = new Date(date+'T12:00:00-05:00'), to = new Date(date+'T15:00:00-05:00');
  const hours = [0,1,2].map(i => new Date(+from+i*3600000).toISOString());
  const own = await admin('/orders', { method:'POST', body:sale(campaign,'SHARE',{starts_at:hours[0],ends_at:hours[1],allowed_hours:[hours[0]],per_profile_cap:0}) });
  const other = await admin('/orders', { method:'POST', body:sale(campaign,'SHARE',{starts_at:hours[0],ends_at:to.toISOString(),allowed_hours:hours}) });
  await admin('/bookings',{method:'POST',body:{request_id:crypto.randomUUID(),order_id:own.id,hours:[hours[0]],slots:1}});
  await admin('/bookings',{method:'POST',body:{request_id:crypto.randomUUID(),order_id:other.id,hours:[hours[0]],slots:3}});
  let current = await admin('/orders/'+own.id,{method:'PATCH',body:await reviewOrder({...updateSale(own,{status:'ACTIVE'}),id:own.id},session.token)});
  const originalSlots = sql(`SELECT string_agg(slot::text,',' ORDER BY slot) FROM ad_inventory_slots WHERE order_id='${own.id}' AND hour='${hours[0]}'`);
  await editOrder(page,current.name); await scheduleRange(page,from,to);
  await page.until(`document.body.innerText.includes('Capacidad suficiente al momento de esta consulta')`);
  assert.equal(await page.evaluate(`document.body.innerText.includes('Comprobar un caso de espectador') || document.body.innerText.includes('Cambiar frecuencia global')`),false);
  await page.click('Guardar horario y reservas'); await saveReviewed(page);
  current = (await admin('/orders')).items.find(x=>x.id===own.id);
  assert.equal(current.allowed_hours.length,3);
  assert.equal(sql(`SELECT count(*) FROM ad_inventory_slots WHERE order_id='${own.id}'`),'3');
  assert.equal(sql(`SELECT string_agg(slot::text,',' ORDER BY slot) FROM ad_inventory_slots WHERE order_id='${own.id}' AND hour='${hours[0]}'`),originalSlots);
  assert.equal(sql(`SELECT count(*) FROM ad_inventory_slots WHERE order_id='${other.id}'`),'3');
  await page.click('Anterior');
  await page.until(`(() => {const rows=[...document.querySelectorAll('.ad-wizard table tbody tr')];return rows.length===3&&rows.every(x=>x.innerText.includes('1/4'))})()`);
  const capture=await page.send('Page.captureScreenshot',{format:'png',captureBeyondViewport:true});
  await writeFile('/tmp/tcgo-ads-extended-production.png',Buffer.from(capture.data,'base64'));

  // A competing reservation in a newly added hour is a real conflict.
  const fourth = new Date(+to+3600000);
  const occupied = await admin('/orders',{method:'POST',body:sale(campaign,'SHARE',{starts_at:to.toISOString(),ends_at:fourth.toISOString(),allowed_hours:[to.toISOString()]})});
  await admin('/bookings',{method:'POST',body:{request_id:crypto.randomUUID(),order_id:occupied.id,hours:[to.toISOString()],slots:4}});
  await scheduleRange(page,from,fourth);
  await page.until(`document.body.innerText.includes('horas sin capacidad suficiente')`);
  const unchanged=(await admin('/orders')).items.find(x=>x.id===own.id);
  assert.equal(unchanged.version,current.version); assert.equal(unchanged.allowed_hours.length,3);
  assert.equal(sql(`SELECT count(*) FROM ad_inventory_slots WHERE order_id='${own.id}'`),'3');
  assert.deepEqual(page.exceptions,[]);
});

test('editar apariciones y perfiles amplía el mismo contrato y conserva sus metas', { timeout:120000 }, async t=>{
  const page=await browser(); t.after(()=>page.close());
  const session=await login(); await openAdmin(page,session); const campaign=await material(page,session);
  const date=new Date(Date.now()+19*86400000).toISOString().slice(0,10);
  const from=new Date(date+'T12:00:00-05:00'), to=new Date(date+'T15:00:00-05:00');
  for(const mode of ['IMPRESSIONS','REACH']) {
    const order=await request('/v1/admin/ads/orders',{token:session.token,method:'POST',body:sale(campaign,mode,{goal:100,starts_at:from.toISOString(),ends_at:new Date(+from+3600000).toISOString(),allowed_hours:[from.toISOString()],price_minor:25000})});
    const active=await request('/v1/admin/ads/orders/'+order.id,{token:session.token,method:'PATCH',body:await reviewOrder({...updateSale(order,{status:'ACTIVE'}),id:order.id},session.token)});
    await editOrder(page,active.name); await scheduleRange(page,from,to);
    await page.click('Siguiente'); await saveReviewed(page);
    const saved=(await request('/v1/admin/ads/orders',{token:session.token})).items.find(x=>x.id===active.id);
    assert.equal(saved.goal,100); assert.equal(saved.mode,mode); assert.equal(saved.price_minor,25000); assert.equal(saved.allowed_hours.length,3);
    assert.equal(saved.confirmed,0); assert.equal(saved.reserved,0);
    await request('/v1/admin/ads/orders/'+saved.id,{token:session.token,method:'PATCH',body:updateSale(saved,{status:'CANCELED'})});
  }
  await page.click('Configuración');
  assert.equal(await page.evaluate(`document.body.innerText.includes('Simular configuración')`),false);
  assert.deepEqual(page.exceptions,[]);
});

function viewer(customer, profile = crypto.randomUUID()) {
  const playback = crypto.randomUUID();
  sql(`INSERT INTO profiles(id,customer_ref,name,profile_type) VALUES('${profile}','${customer}','Prueba de entrega','ADULT') ON CONFLICT DO NOTHING;
    INSERT INTO audience_profile_clock(profile_id,customer_ref,watched_seconds,last_credit_at) VALUES('${profile}','${customer}',3600,now()) ON CONFLICT DO NOTHING;
    INSERT INTO audience_sessions(session_id,customer_ref,profile_id,content_type,content_id,state,foreground,watched_seconds,continuous_playing_seconds,updated_at,lease_expires_at)
    VALUES('${playback}','${customer}','${profile}','MOVIE','${crypto.randomUUID()}','PLAYING',true,3600,3600,now(),now()+interval '90 seconds');`);
  return {profile,playback};
}

test('los banners se muestran en el host real de TV y los contadores respetan cada modalidad', {timeout:300000}, async t=>{
  const server=await createServer({
    configFile:false,root:fileURLToPath(new URL('./tv-ad-host/',import.meta.url)),
    resolve:{dedupe:['react','react-dom']},
    esbuild:{jsx:'automatic'},
    define:{'import.meta.env.VITE_API_BASE_URL':JSON.stringify('http://127.0.0.1:18089')},
    server:{host:'127.0.0.1',port:18089,strictPort:true,fs:{allow:[fileURLToPath(new URL('../../',import.meta.url))]},proxy:{'/v1':origin,'/assets':origin}},
  });
  await server.listen(); t.after(()=>server.close());
  const page=await browser(); t.after(()=>page.close());
  const session=await login(); await openAdmin(page,session);
  const campaign=await material(page,session);
  const admin=(path,opts={})=>request('/v1/admin/ads'+path,{token:session.token,...opts});
  let policy=await admin('/delivery-policy');
  if(policy.interval_seconds!==3600) policy=await admin('/delivery-policy',{method:'PUT',body:{...policy,expected_version:policy.version,interval_seconds:3600}});
  const auth=await request('/v1/auth/login',{method:'POST',body:{dni:'12345678',password:'123456'}});
  const customer=auth.customer.customer_ref;
  const currentHour=new Date(Math.floor(Date.now()/3600000)*3600000);
  const nextHour=new Date(+currentHour+3600000), end=new Date(+currentHour+7200000);
  const ownedOrders=[];
  const getOrder=async id=>(await admin('/orders')).items.find(x=>x.id===id);
  const activate=async input=>{
    const order=await admin('/orders',{method:'POST',body:input});
    const active=await admin('/orders/'+order.id,{method:'PATCH',body:await reviewOrder({...updateSale(order,{status:'ACTIVE'}),id:order.id},session.token)});
    ownedOrders.push(active.id); return active;
  };
  t.after(async()=>{for(const id of ownedOrders){const o=await getOrder(id);if(o&&o.status!=='CANCELED'&&o.status!=='COMPLETED')await admin('/orders/'+id,{method:'PATCH',body:updateSale(o,{status:'CANCELED'})});}});
  const shares=[];
  for(let i=0;i<4;i++) {
    const draft=await admin('/orders',{method:'POST',body:sale(campaign,'SHARE',{name:'Empresa '+(i+1)+' '+crypto.randomUUID(),per_profile_cap:0,starts_at:currentHour.toISOString(),ends_at:end.toISOString(),allowed_hours:[currentHour.toISOString(),nextHour.toISOString()]})});
    await admin('/bookings',{method:'POST',body:{request_id:crypto.randomUUID(),order_id:draft.id,hours:[currentHour.toISOString(),nextHour.toISOString()],slots:1}});
    const active=await admin('/orders/'+draft.id,{method:'PATCH',body:await reviewOrder({...updateSale(draft,{status:'ACTIVE'}),id:draft.id},session.token)});
    shares.push(active); ownedOrders.push(active.id);
  }
  await page.send('Page.navigate',{url:'http://127.0.0.1:18089/'});
  await page.until(`typeof window.mountAds==='function' && !document.querySelector('video').paused`);
  const mount=async clients=>page.evaluate(`window.mountAds(${JSON.stringify(auth)},${JSON.stringify(clients)})`);
  const watch=async(count,label)=>{
    try { await page.until(`document.querySelectorAll('.playback-banner img').length===${count}`,45000); }
    catch(error) {
      throw new Error(String(error)+'\n'+sql(`SELECT json_agg(x) FROM (SELECT o.mode,o.status,o.confirmed,o.reserved,p.state,p.finished_at,p.authorized_at FROM ad_orders o LEFT JOIN ad_delivery_opportunities p ON p.order_id=o.id WHERE o.id IN (${ownedOrders.map(id=>"'"+id+"'").join(',')})) x`));
    }
    assert.ok(await page.evaluate(`[...document.querySelectorAll('.playback-banner img')].every(x=>x.complete&&x.naturalWidth>0)`));
    assert.ok(await page.evaluate(`document.querySelector('video').currentTime>1&&!document.querySelector('video').paused`));
    const capture=await page.send('Page.captureScreenshot',{format:'png'});await writeFile('/tmp/tcgo-ads-visible-'+label+'.png',Buffer.from(capture.data,'base64'));
    await page.until(`document.querySelectorAll('.playback-banner').length===0`,15000);
    // The DOM disappears before the durable finish request has been flushed.
    // Credit the next cycle only after the server has closed the previous one.
    const deadline=Date.now()+5000;
    while(sql(`SELECT count(*) FROM ad_delivery_opportunities WHERE order_id IN (${ownedOrders.map(id=>"'"+id+"'").join(',')}) AND authorized_at IS NOT NULL AND finished_at IS NULL`)!=='0') {
      assert.ok(Date.now()<deadline,'La TV debe confirmar el cierre del anuncio');
      await new Promise(resolve=>setTimeout(resolve,100));
    }
  };
  const sharedViewers=[0,1,2,3].map(()=>viewer(customer));
  await mount(sharedViewers); await watch(4,'share');
  for(const o of shares) {
    const current=await getOrder(o.id); assert.equal(current.confirmed,1); assert.equal(current.impressions,1); assert.equal(current.reach,1);
    await admin('/orders/'+o.id,{method:'PATCH',body:updateSale(current,{status:'CANCELED'})});
  }
  await mount([]);

  const impressions=await activate(sale(campaign,'IMPRESSIONS',{goal:3,per_profile_cap:0}));
  const first=viewer(customer), second=viewer(customer,first.profile);
  await mount([first,second]); await watch(1,'impressions');
  let delivered=await getOrder(impressions.id); assert.equal(delivered.confirmed,1); assert.equal(delivered.reach,1);
  // Credit another real cycle in the isolated DB; do not change the global frequency.
  sql(`UPDATE audience_profile_clock SET watched_seconds=7400,last_credit_at=now() WHERE profile_id='${first.profile}';
    UPDATE audience_sessions SET updated_at=now(),lease_expires_at=now()+interval '90 seconds' WHERE profile_id='${first.profile}';`);
  await watch(1,'impressions-repeat');
  delivered=await getOrder(impressions.id); assert.equal(delivered.confirmed,2); assert.equal(delivered.impressions,2); assert.equal(delivered.reach,1);
  await admin('/orders/'+delivered.id,{method:'PATCH',body:updateSale(delivered,{status:'CANCELED'})}); await mount([]);

  const reach=await activate(sale(campaign,'REACH',{goal:3,per_profile_cap:0}));
  const unique=viewer(customer), sameProfile=viewer(customer,unique.profile), another=viewer(customer);
  await mount([unique,sameProfile,another]); await watch(2,'reach');
  delivered=await getOrder(reach.id); assert.equal(delivered.confirmed,2); assert.equal(delivered.reach,2);
  sql(`UPDATE audience_profile_clock SET watched_seconds=7400,last_credit_at=now() WHERE profile_id IN ('${unique.profile}','${another.profile}');
    UPDATE audience_sessions SET updated_at=now(),lease_expires_at=now()+interval '90 seconds' WHERE profile_id IN ('${unique.profile}','${another.profile}');`);
  for(const client of [unique,sameProfile,another]) {
    const offer=await request('/v1/ads/opportunities',{token:auth.access_token,method:'POST',headers:{'X-Profile-ID':client.profile},body:{playback_id:client.playback}});
    assert.equal(offer.item,null,'Un perfil ya alcanzado no aporta otro perfil a la meta');
  }
  assert.equal((await getOrder(reach.id)).confirmed,2);
  delivered=await getOrder(reach.id);
  await admin('/orders/'+reach.id,{method:'PATCH',body:updateSale(delivered,{status:'CANCELED'})});
  await mount([]);

  // An image that fails to load must release the reservation without a view.
  const missing=await material(page,session);
  sql(`UPDATE assets SET object_key='ads/missing-${crypto.randomUUID()}.png' WHERE id='${missing.asset_id}'`);
  const broken=await activate(sale(missing,'IMPRESSIONS',{goal:1}));
  await mount([viewer(customer)]);
  const report='/v1/admin/ads/analytics?'+new URLSearchParams({order_id:broken.id,from:new Date(Date.now()-60000).toISOString()});
  await page.until(`(async()=>{const url=new URL(${JSON.stringify(report)},location.origin);url.searchParams.set('to',new Date().toISOString());const response=await fetch(url,{headers:{Authorization:${JSON.stringify('Bearer '+session.token)}}});if(!response.ok)throw Error('Informe de prueba: '+response.status+' '+await response.text());const r=await response.json();return r.totals.assigned>=1&&r.totals.reserved===0&&r.totals.impressions===0})()`,45000);
  delivered=await getOrder(broken.id);
  assert.equal(delivered.confirmed,0); assert.equal(delivered.reserved,0); assert.equal(delivered.impressions,0);
  assert.equal(await page.evaluate(`document.querySelectorAll('.playback-banner').length`),0);
  await page.evaluate(`document.querySelector('video').pause()`);
  assert.equal(await page.evaluate(`document.querySelectorAll('.playback-banner').length`),0);
  assert.deepEqual(page.exceptions,[]);
});
