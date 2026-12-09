import { spawnSync } from 'node:child_process';
import { fileURLToPath } from 'node:url';
import assert from 'node:assert/strict';

// Deliberadamente fijo: este ejecutor nunca usa la web ni la base del negocio.
export const origin = 'http://127.0.0.1:18088';
export const credentials = { username: 'ads-e2e', password: 'isolated-test-only' };
export const compose = fileURLToPath(new URL('./compose.yaml', import.meta.url));
export function sql(statement) {
  const result = spawnSync('docker', ['compose', '-f', compose, 'exec', '-T', 'postgres', 'psql', '-U', 'postgres', '-d', 'ads_e2e', '-v', 'ON_ERROR_STOP=1', '-At'], { input: statement, encoding: 'utf8' });
  assert.equal(result.status, 0, result.stderr);
  return result.stdout.trim();
}
export async function request(path, { token, method = 'GET', body, status = 200, headers = {} } = {}) {
  const response = await fetch(origin + path, { method, headers: { ...(token ? { Authorization: `Bearer ${token}` } : {}), ...(body ? { 'Content-Type': 'application/json' } : {}), ...headers }, body: body ? JSON.stringify(body) : undefined });
  const text = await response.text();
  assert.equal(response.status, status, `${method} ${path}: ${text}`);
  return text ? JSON.parse(text) : null;
}
export async function login() {
  const auth = await request('/v1/admin/auth/login', { method: 'POST', body: credentials });
  return { token: auth.access_token, username: auth.admin.username, role: auth.admin.role };
}
export async function material(page, session) {
  const encoded = await page.evaluate(`(() => {const canvas = document.createElement('canvas'); canvas.width = 1920; canvas.height = 135; const ctx = canvas.getContext('2d');ctx.fillStyle='#04334e';ctx.fillRect(0,0,1920,135);ctx.fillStyle='white';ctx.font='48px sans-serif';ctx.fillText('Publicidad de prueba aislada',60,85);return canvas.toDataURL('image/png').split(',')[1]})()`);
  const form = new FormData();
  form.append('banner', new Blob([Buffer.from(encoded, 'base64')], { type: 'image/png' }), 'banner.png');
  const upload = await fetch(origin + '/v1/admin/ad-assets', { method: 'POST', headers: { Authorization: `Bearer ${session.token}` }, body: form });
  const asset = await upload.json();
  assert.equal(upload.status, 201, JSON.stringify(asset));
  return request('/v1/admin/ads', { token: session.token, method: 'POST', status: 201, body: {
    name: `Publicidad aislada ${crypto.randomUUID()}`, asset_id: asset.asset_id,
    alt_text: 'Promoción de prueba', published: true, placements: ['PLAYBACK'], targets: [{ type: 'GLOBAL' }],
    priority: 0, maturity_level: 0, height_fraction: 0.125, timezone: 'America/Lima', active_days: [],
    daily_start_minute: 0, daily_end_minute: 1440, display_seconds: 10, repeat_after_seconds: 3600,
  } });
}
export function sale(campaign, mode, times = {}) {
  const now = Date.now();
  return {
    request_id: crypto.randomUUID(), campaign_id: campaign.id, name: `Venta ${mode} ${crypto.randomUUID()}`,
    advertiser: 'Empresa de pruebas', mode, goal: mode === 'SHARE' ? 0 : 1, status: 'DRAFT',
    starts_at: new Date(now - 60000).toISOString(), ends_at: new Date(now + 86400000).toISOString(),
    pace: 'ASAP', per_profile_cap: 1, price_minor: 10000, currency: 'PEN', ...times,
  };
}
export function updateSale(order, changes = {}) {
  const fields = ['campaign_id', 'name', 'advertiser', 'mode', 'goal', 'status', 'starts_at', 'ends_at', 'allowed_hours', 'pace', 'per_profile_cap', 'price_minor', 'currency'];
  return { ...Object.fromEntries(fields.map(key => [key, order[key]])), expected_version: order.version, ...changes };
}

export async function reviewOrder(order, token) {
  const review = await request('/v1/admin/ads/orders/check', { token, method:'POST', body:order });
  return { ...order, review_signature:review.review_signature, acknowledged_risks:review.risk_codes };
}

export async function scheduleRange(page, from, to) {
  if (await page.evaluate(`[...document.querySelectorAll('button')].some(x=>x.textContent.trim()==='Reemplazar horario guardado'&&x.getClientRects().length)`)) await page.click('Reemplazar horario guardado');
  const local = date => new Date(+date-5*3600000).toISOString();
  const start=local(from), end=local(new Date(+to-1));
  const first=start.slice(0,10), last=end.slice(0,10);
  if(first===last && await page.evaluate(`[...document.querySelectorAll('label')].some(x=>x.textContent.trim()==='Solo este día'&&!x.querySelector('input')?.checked&&x.getClientRects().length)`)) {
    await page.evaluate(`[...document.querySelectorAll('label')].find(x=>x.textContent.trim()==='Solo este día'&&x.getClientRects().length).querySelector('input').click()`);
  }
  if(first!==last && await page.evaluate(`[...document.querySelectorAll('label')].some(x=>x.textContent.trim()==='Solo este día'&&x.querySelector('input')?.checked&&x.getClientRects().length)`)) {
    await page.evaluate(`[...document.querySelectorAll('label')].find(x=>x.textContent.trim()==='Solo este día'&&x.getClientRects().length).querySelector('input').click()`);
  }
  const same=await page.evaluate(`[...document.querySelectorAll('label')].some(x=>x.textContent.startsWith('Fecha de publicación')&&x.getClientRects().length)`);
  await page.fill(same?'Fecha de publicación':'Primer día',first);
  if(first!==last) await page.fill('Último día incluido',last);
  const startHour=Number(start.slice(11,13));
  const endHour=+to-+from<86400000?Number(local(to).slice(11,13))||24:startHour+1;
  await page.fill('Inicio de franja 1',startHour);
  await page.fill('Fin de franja 1',endHour);
  await page.until(`document.body.innerText.includes('Horario por día')&&!document.body.innerText.includes('Calculando las horas seleccionadas')`);
}

export async function activateReviewed(page) {
  await page.click('Preparar revisión');
  await page.until(`(() => {const input=[...document.querySelectorAll('.ad-review-acceptance input')].find(x=>x.getClientRects().length);if(!input||input.matches(':disabled'))return false;if(!input.checked)input.click();return true})()`);
  try { await page.click('Activar publicidad'); }
  catch(cause) { throw new Error(String(cause) + '\nEstado de revisión: ' + await page.evaluate(`JSON.stringify({checked:document.querySelector('.ad-review-acceptance input')?.checked,body:document.body.innerText.slice(-6500)})`)); }
}
