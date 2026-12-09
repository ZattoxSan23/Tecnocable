import test from 'node:test';
import assert from 'node:assert/strict';
import { browser } from './browser.mjs';
import { origin, login, request, material, sale, updateSale, sql, reviewOrder } from './fixtures.mjs';

test('Publicidad: navegador y contratos contra servicios aislados', { timeout: 180000 }, async t => {
  const page = await browser();
  t.after(() => page.close());
  const session = await login();
  const admin = (path, options = {}) => request('/v1/admin/ads' + path, { token: session.token, ...options });
  await page.send('Page.navigate', { url: origin + '/admin/' });
  await page.until('document.readyState === "complete"');
  await page.evaluate(`localStorage.setItem('tcgo-admin', ${JSON.stringify(JSON.stringify(session))})`);
  await page.send('Page.reload');
  await page.click('Anuncios');
  const campaign = await material(page, session);

  await t.test('reglas mínimas, cambios simultáneos y rechazo sin permiso', async () => {
    const capabilities = await admin('/capabilities');
    assert.equal(capabilities.playback.min_interval_seconds, 300);
    assert.equal(capabilities.playback.interval_step_seconds, 300);
    let policy = await admin('/delivery-policy');
    const body = { ...policy, expected_version: policy.version };
    policy = await admin('/delivery-policy', { method: 'PUT', body });
    assert.ok(policy.version > body.expected_version);
    const short = await admin('/delivery-policy', { method: 'PUT', body: { ...policy, expected_version: policy.version, interval_seconds: 600 } });
    assert.equal(short.interval_seconds, 600);
    policy = await admin('/delivery-policy', { method: 'PUT', body: { ...short, expected_version: short.version, interval_seconds: 3600 } });
    await admin('/delivery-policy', { method: 'PUT', body, status: 409 });
    await admin('/delivery-policy', { method: 'PUT', body: { ...policy, expected_version: policy.version, interval_seconds: 3599 }, status: 400 });
    const settings = await admin('/business-settings');
    const settingsBody = { ...settings, expected_version: settings.version };
    const savedSettings = await admin('/business-settings', { method: 'PUT', body: settingsBody });
    assert.equal(savedSettings.version, settings.version + 1);
    const staleSettings = await admin('/business-settings', { method: 'PUT', body: settingsBody, status: 409 });
    assert.equal(staleSettings.current.version, savedSettings.version);
    assert.ok(capabilities.business_settings.max_dayparts >= settings.dayparts.length);
    await request('/v1/admin/ads/orders', { status: 401 });
    for (const role of ['CONTENT_MANAGER', 'SUPPORT']) {
      const credentials = { username: `test-${role.toLowerCase()}-${Date.now()}`, password: 'isolated-test-only' };
      await request('/v1/admin/administrators', { token: session.token, method: 'POST', body: { ...credentials, role }, status: 201 });
      const auth = await request('/v1/admin/auth/login', { method: 'POST', body: credentials });
      await request('/v1/admin/ads/orders', { token: auth.access_token, status: role === 'CONTENT_MANAGER' ? 200 : 403 });
      await request('/v1/admin/ads/business-settings', { token: auth.access_token, status: role === 'CONTENT_MANAGER' ? 200 : 403 });
      await request('/v1/admin/ads/business-settings', { token: auth.access_token, method: 'PUT', body: { ...savedSettings, expected_version: savedSettings.version }, status: 403 });
      await request('/v1/admin/ads/delivery-policy', { token: auth.access_token, method: 'PUT', body: { ...policy, expected_version: policy.version }, status: 403 });
    }
  });

  await t.test('reservas reintentadas, cuatro empresas y exclusividad', async () => {
    const from = new Date(Math.ceil(Date.now() / 3600000) * 3600000 + 86400000);
    const to = new Date(+from + 3600000);
    const hours = { starts_at: from.toISOString(), ends_at: new Date(+from + 7200000).toISOString() };
    const created = [];
    for (let i = 0; i < 4; i++) {
      const input = sale(campaign, 'SHARE', hours);
      const order = await admin('/orders', { method: 'POST', body: input });
      const replay = await admin('/orders', { method: 'POST', body: input });
      assert.equal(replay.id, order.id, 'Reintentar no crea una venta duplicada');
      created.push(order);
      const booking = { request_id: crypto.randomUUID(), order_id: order.id, from: from.toISOString(), to: to.toISOString(), slots: 1 };
      await admin('/bookings', { method: 'POST', body: booking });
      await admin('/bookings', { method: 'POST', body: booking });
      await admin('/bookings', { method: 'POST', body: { ...booking, slots: 2 }, status: 409 });
      const check = await admin('/orders/check', { method: 'POST', body: { ...updateSale(order), id: order.id, status: 'ACTIVE' } });
      assert.equal(check.can_activate, true, JSON.stringify(check));
      await admin('/orders/' + order.id, { method: 'PATCH', body: await reviewOrder({ ...updateSale(order, { status: 'ACTIVE' }), id:order.id }, session.token) });
    }
    const fifth = await admin('/orders', { method: 'POST', body: sale(campaign, 'SHARE', hours) });
    await admin('/bookings', { method: 'POST', body: { request_id: crypto.randomUUID(), order_id: fifth.id, from: from.toISOString(), to: to.toISOString(), slots: 1 }, status: 409 });
    const inventory = await admin('/inventory?' + new URLSearchParams({ from: from.toISOString(), to: to.toISOString() }));
    assert.equal(inventory.items.length, 4);
    assert.equal(new Set(inventory.items.map(item => item.order_id)).size, 4);
    assert.ok(inventory.items.every(item => item.capacity_parts === 4 && item.order_id));
    await admin('/bookings', { method: 'POST', body: { request_id: crypto.randomUUID(), order_id: fifth.id, from: to.toISOString(), to: new Date(+to + 3600000).toISOString(), slots: 4 } });
    const exclusive = await admin('/inventory?' + new URLSearchParams({ from: to.toISOString(), to: new Date(+to + 3600000).toISOString() }));
    assert.ok(exclusive.items.every(item => item.order_id === fifth.id));
  });

  await t.test('calendario usa la versión publicada y devuelve las horas en conflicto', async () => {
    const from = new Date(Math.ceil(Date.now() / 3600000) * 3600000 + 3 * 86400000);
    const to = new Date(+from + 3600000);
    const query = '/inventory?' + new URLSearchParams({ from: from.toISOString(), to: to.toISOString() });
    const before = await admin(query);
    const changed = await admin('/inventory/capacity', { method: 'PUT', body: { hour: from.toISOString(), capacity_parts: 6, expected_version: before.items[0].version } });
    assert.equal(changed.capacity_parts, 6);
    const after = await admin(query);
    assert.equal(after.items.length, 6);
    assert.ok(after.items.every(item => item.capacity_parts === 6));
    const hours = { starts_at: from.toISOString(), ends_at: to.toISOString() };
    const exclusive = await admin('/orders', { method: 'POST', body: sale(campaign, 'SHARE', hours) });
    const another = await admin('/orders', { method: 'POST', body: sale(campaign, 'SHARE', hours) });
    await admin('/bookings', { method: 'POST', body: { request_id: crypto.randomUUID(), order_id: exclusive.id, hours: [from.toISOString()], slots: 6 } });
    const conflict = await admin('/bookings', { method: 'POST', body: { request_id: crypto.randomUUID(), order_id: another.id, hours: [from.toISOString()], slots: 1 }, status: 409 });
    assert.equal(new Date(conflict.conflicts[0].hour).toISOString(), from.toISOString());
    assert.equal(conflict.conflicts[0].capacity_parts, 6);
    assert.equal(conflict.conflicts[0].free_parts, 0);
    assert.equal(conflict.conflicts[0].requested_parts, 1);
  });

  await t.test('apariciones y perfiles: 59:59 no entrega, una hora permite y la meta cierra una vez', async () => {
    const customer = await request('/v1/auth/login', { method: 'POST', body: { dni: '12345678', password: '123456' } });
    for (const mode of ['IMPRESSIONS', 'REACH']) {
      const order = await admin('/orders', { method: 'POST', body: sale(campaign, mode) });
      await admin('/orders/' + order.id, { method: 'PATCH', body: await reviewOrder({ ...updateSale(order, { status: 'ACTIVE' }), id:order.id }, session.token) });
      const profile = crypto.randomUUID();
      const playback = crypto.randomUUID();
      // Solo la base ads_e2e: adelantar el reloj acumulado, sin bajar el mínimo del producto.
      sql(`INSERT INTO profiles(id,customer_ref,name,profile_type) VALUES('${profile}','sim-customer-12345678','Prueba','ADULT');
        INSERT INTO audience_profile_clock(profile_id,customer_ref,watched_seconds) VALUES('${profile}','sim-customer-12345678',3599);
        INSERT INTO audience_sessions(session_id,customer_ref,profile_id,content_type,content_id,state,foreground,continuous_playing_seconds,updated_at,lease_expires_at)
        VALUES('${playback}','sim-customer-12345678','${profile}','MOVIE','${crypto.randomUUID()}','PLAYING',true,3600,now(),now()+interval '90 seconds');`);
      const client = (path, body) => request('/v1/ads/opportunities' + path, { token: customer.access_token, method: 'POST', headers: { 'X-Profile-ID': profile }, body });
      assert.equal((await client('', { playback_id: playback })).item, null);
      sql(`UPDATE audience_profile_clock SET watched_seconds=3600 WHERE profile_id='${profile}';`);
      const offer = (await client('', { playback_id: playback })).item;
      assert.equal(offer.order_id, order.id);
      await client('/' + offer.id + '/authorize');
      await new Promise(resolve => setTimeout(resolve, 2100));
      const confirmation = { visible_ms: 2000, observed_at: new Date().toISOString() };
      await client('/' + offer.id + '/confirm', confirmation);
      await client('/' + offer.id + '/confirm', confirmation);
      const orders = await admin('/orders');
      const complete = orders.items.find(item => item.id === order.id);
      assert.equal(complete.confirmed, 1);
      assert.equal(complete.status, 'COMPLETED');
      assert.equal(complete.reserved, 0);
      await client('/' + offer.id + '/finish');
      assert.equal((await client('', { playback_id: playback })).item, null);
    }
  });

  await t.test('resultados agrupan perfiles repetidos entre horas y ventas de una empresa', async () => {
    const advertiser = `Empresa informe ${crypto.randomUUID()}`;
    const times = { starts_at: new Date(Date.now() - 2 * 86400000).toISOString(), ends_at: new Date(Date.now() + 86400000).toISOString() };
    const orders = [];
    for (let i = 0; i < 2; i++) {
      const storedAdvertiser = i === 0 ? advertiser : advertiser.replaceAll(' ', '\u00a0');
      orders.push(await admin('/orders', { method: 'POST', body: sale(campaign, 'IMPRESSIONS', { ...times, advertiser: storedAdvertiser, goal: 10 }) }));
    }
    const profile = crypto.randomUUID();
    for (let i = 0; i < 3; i++) {
      // Cohorte histórica aislada: un mismo perfil en tres horas y dos ventas.
      const created = new Date(Date.now() - (i + 1) * 3600000).toISOString();
      sql(`INSERT INTO ad_delivery_opportunities(cycle_id,profile_id,customer_ref,playback_id,order_id,campaign_id,state,created_at,expires_at,authorized_at,confirmed_at,display_seconds,asset_url,alt_text,height_fraction)
        VALUES('${crypto.randomUUID()}','${profile}','analytics-fixture','${crypto.randomUUID()}','${orders[i % 2].id}','${campaign.id}','CONFIRMED','${created}','${created}'::timestamptz+interval '30 seconds','${created}','${created}'::timestamptz+interval '2 seconds',10,'https://example.invalid/test.png','Fixture aislado',0.125);`);
    }
    sql(`UPDATE ad_orders SET confirmed=2 WHERE id='${orders[0].id}'; UPDATE ad_orders SET confirmed=1 WHERE id='${orders[1].id}';`);
    const query = new URLSearchParams({ from: times.starts_at, to: new Date().toISOString(), advertiser });
    const result = await admin('/analytics?' + query);
    assert.equal(result.totals.impressions, 3);
    assert.equal(result.totals.unique_profiles, 1, 'Los únicos no se suman entre horas ni ventas');
    assert.equal(result.totals.billable_confirmed, 3);
    query.set('order_id', orders[0].id);
    const filtered = await admin('/analytics?' + query);
    assert.equal(filtered.totals.impressions, 2);
    assert.equal(filtered.totals.unique_profiles, 1);
    query.set('advertiser', 'Empresa inexistente');
    assert.equal((await admin('/analytics?' + query)).totals.impressions, 0);
  });

  assert.deepEqual(page.exceptions, [], 'Sin excepciones de JavaScript');
});
