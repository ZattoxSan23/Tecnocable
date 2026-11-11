import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { browser } from './browser.mjs';
import { origin, login, request } from './fixtures.mjs';

const gif = readFileSync(new URL('./banner-animated.gif', import.meta.url));

async function selectGif(page, name: string, bytes: Buffer) {
  const base64 = bytes.toString('base64');
  await page.evaluate(`(() => {
    const bytes = Uint8Array.from(atob(${JSON.stringify(base64)}), character => character.charCodeAt(0));
    const transfer = new DataTransfer();
    transfer.items.add(new File([bytes], ${JSON.stringify(name)}, { type: 'image/gif' }));
    const input = document.querySelector('.guided-form input[type="file"]');
    if (!input) throw Error('No se encontró el selector de banner');
    input.files = transfer.files;
    input.dispatchEvent(new Event('change', { bubbles: true }));
  })()`);
}

test('GIF conserva movimiento, MIME y confirmación visible desde la web', { timeout: 120000 }, async t => {
  const page = await browser();
  t.after(() => page.close());
  const session = await login();
  const name = `GIF aislado ${crypto.randomUUID()}`;
  await page.send('Page.navigate', { url: origin + '/admin/' });
  await page.until('document.readyState === "complete"');
  await page.evaluate(`localStorage.setItem('tcgo-admin', ${JSON.stringify(JSON.stringify(session))})`);
  await page.send('Page.reload');
  await page.click('Anuncios');
  await page.click('Nueva venta');
  await page.fill('Empresa anunciante', 'Empresa GIF aislada');
  await page.fill('Nombre de esta publicidad', name);
  await page.click('Apariciones del anuncio');
  await page.fill('Meta contratada', 1);
  await page.click('Siguiente');
  await page.click('Subir imagen y recortar');
  await page.until(`document.querySelector('.guided-form')?.getClientRects().length && document.body.innerText.includes('Nueva imagen')`);
  assert.equal(await page.evaluate(`document.querySelector('.guided-form input[autofocus]')?.getClientRects().length ?? 0`), 0, 'el nombre viene de la publicidad');
  await page.fill('Descripción de la imagen', 'Prueba animada sin sonido');

  await selectGif(page, 'banner-animated.gif', gif);
  await page.until(`document.body.innerText.includes('GIF animado listo:')`);
  assert.ok(await page.evaluate(`document.querySelector('.ad-player-preview img')?.src.startsWith('blob:')`));

  await selectGif(page, 'corrupto.gif', Buffer.from('not a gif'));
  await page.until(`document.body.innerText.includes('El archivo no es un GIF válido')`);
  assert.equal(await page.evaluate(`!![...document.querySelectorAll('button')].find(x => x.textContent.trim() === 'Subir GIF animado' && x.getClientRects().length)`), false);

  await selectGif(page, 'banner-animated.gif', gif);
  await page.click('Subir GIF animado');
  await page.until(`document.body.innerText.includes('GIF animado cargado')`);
  const assetPath = await page.evaluate(`document.querySelector('.ad-player-preview img')?.getAttribute('src')`);
  assert.match(assetPath, /^\/assets\/ads\/[^/]+\.gif$/);
  const asset = await fetch(origin + assetPath);
  assert.equal(asset.status, 200);
  assert.match(asset.headers.get('content-type') ?? '', /^image\/gif/);
  assert.deepEqual(Buffer.from(await asset.arrayBuffer()), gif);

  await page.send('Emulation.setEmulatedMedia', { features: [{ name: 'prefers-reduced-motion', value: 'reduce' }] });
  await page.until(`document.querySelector('.ad-player-preview figcaption')?.innerText.includes('Vista fija')`);
  await page.until(`document.querySelector('.ad-player-preview img')?.src.startsWith('data:image/png')`);
  await page.send('Emulation.setDeviceMetricsOverride', { width: 390, height: 844, deviceScaleFactor: 1, mobile: true });
  assert.ok(await page.evaluate(`document.querySelector('.ad-player-preview')?.getBoundingClientRect().width <= innerWidth`));

  await page.click('Guardar imagen y volver');
  let saved;
  for (let attempt = 0; attempt < 40; attempt++) {
    const results = await request('/v1/admin/search/campaigns?' + new URLSearchParams({ q: name, limit: '25' }), { token: session.token });
    saved = results.items.find(item => item.name === name);
    if (saved) break;
    await new Promise(resolve => setTimeout(resolve, 100));
  }
  assert.ok(saved, 'la campaña se guardó desde el editor');
  assert.equal(saved.asset_url, assetPath);
  assert.deepEqual(page.exceptions, []);
});
