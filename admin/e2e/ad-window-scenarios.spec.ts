import test from 'node:test';
import assert from 'node:assert/strict';
import { browser } from './browser.mjs';
import { origin, login, material, request, sql } from './fixtures.mjs';

test('La franja vendida y el consumo previo se simulan sin crear entregas', { timeout: 90000 }, async () => {
  const page = await browser();
  try {
    const session = await login();
    await page.send('Page.navigate', { url: origin + '/admin/' });
    await page.until('document.readyState === "complete"');
    await page.evaluate(`localStorage.setItem('tcgo-admin', ${JSON.stringify(JSON.stringify(session))})`);
    await page.send('Page.reload');
    const campaign = await material(page, session);
    const admin = (path, options = {}) => request('/v1/admin/ads' + path, { token: session.token, ...options });
    const policy = await admin('/delivery-policy');
    const hour = '2026-10-15T19:00:00-05:00';
    const end = '2026-10-15T20:00:00-05:00';
    const body = {
      order: { campaign_id: campaign.id, starts_at: hour, ends_at: end, allowed_hours: [hour] },
      prior_cycle_seconds: 1200,
      segments: [{ playback_key: 'tv', starts_at: '2026-10-15T19:40:00-05:00', ends_at: '2026-10-15T21:00:00-05:00', state: 'PLAYING', foreground: true }],
    };
    const before = Number(sql('SELECT count(*) FROM ad_delivery_opportunities;'));
    try {
      let current = policy;
      if (current.interval_seconds !== 3600) current = await admin('/delivery-policy', { method: 'PUT', body: { ...current, expected_version: current.version, interval_seconds: 3600 } });
      const late = await admin('/simulate', { method: 'POST', body });
      assert.equal(late.within_sold_window, false);
      assert.equal(late.reason, 'FREQUENCY_AFTER_SOLD_WINDOW');
      assert.equal(Date.parse(late.frequency_due_at), Date.parse('2026-10-16T01:20:00Z'));
      current = await admin('/delivery-policy', { method: 'PUT', body: { ...current, expected_version: current.version, interval_seconds: 1800 } });
      const earlier = await admin('/simulate', { method: 'POST', body });
      assert.equal(earlier.within_sold_window, true);
      assert.equal(Date.parse(earlier.earliest_presentation_at), Date.parse('2026-10-16T00:50:00Z'));
      await admin('/simulate', { method: 'POST', status: 400, body: { ...body, segments: [body.segments[0], body.segments[0]] } });
    } finally {
      const current = await admin('/delivery-policy');
      if (current.interval_seconds !== policy.interval_seconds) await admin('/delivery-policy', { method: 'PUT', body: { ...current, expected_version: current.version, interval_seconds: policy.interval_seconds } });
    }
    assert.equal(Number(sql('SELECT count(*) FROM ad_delivery_opportunities;')), before);
  } finally {
    await page.close();
  }
});
