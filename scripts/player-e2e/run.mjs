import assert from 'node:assert/strict';
import { createServer } from 'vite';
import react from '@vitejs/plugin-react';
import { browser } from '../../admin/e2e/browser.mjs';
import { mkdtemp, mkdir, writeFile, readFile, rm } from 'node:fs/promises';
import { spawnSync } from 'node:child_process';
import { tmpdir } from 'node:os';
import { join, resolve } from 'node:path';

const root = resolve(import.meta.dirname, '../..');
const fixtures = await mkdtemp(join(tmpdir(), 'tcgo-player-e2e-'));
const captures = process.env.PLAYER_CAPTURES || join(fixtures, 'captures');
await mkdir(captures, { recursive: true });
let server, page;
const ffmpeg = args => {
  const result = spawnSync('ffmpeg', ['-hide_banner', '-loglevel', 'error', ...args], { encoding: 'utf8' });
  assert.equal(result.status, 0, result.stderr);
};
try {
  ffmpeg(['-f', 'lavfi', '-i', 'testsrc2=size=640x360:rate=6', '-t', '120', '-c:v', 'libx264', '-preset', 'ultrafast', '-pix_fmt', 'yuv420p', '-an', join(fixtures, 'video.mp4')]);
  ffmpeg(['-i', join(fixtures, 'video.mp4'), '-vf', 'fps=1/10,scale=320:180,tile=4x3', '-frames:v', '1', join(fixtures, 'sprite.jpg')]);
  const clock = value => `00:${String(Math.floor(value / 60)).padStart(2, '0')}:${String(value % 60).padStart(2, '0')}.000`;
  await writeFile(join(fixtures, 'index.vtt'), 'WEBVTT\n\n' + Array.from({ length: 12 }, (_, index) => `${clock(index * 10)} --> ${clock((index + 1) * 10)}\nsprite.jpg#xywh=${index % 4 * 320},${Math.floor(index / 4) * 180},320,180\n`).join('\n'));
  server = await createServer({ configFile: false, root, plugins: [react(), { name: 'isolated-media', configureServer(target) {
    target.middlewares.use('/__fixture', async (request, response) => {
    const name = request.url?.split('?')[0].slice(1);
    if (!['video.mp4', 'sprite.jpg', 'index.vtt'].includes(name)) { response.writeHead(404).end(); return; }
    const bytes = await readFile(join(fixtures, name));
    const type = name.endsWith('mp4') ? 'video/mp4' : name.endsWith('jpg') ? 'image/jpeg' : 'text/vtt';
    const range = /^bytes=(\d+)-(\d*)$/.exec(request.headers.range || '');
    if (range) {
      const start = Number(range[1]), end = Math.min(bytes.length - 1, range[2] ? Number(range[2]) : bytes.length - 1);
      response.writeHead(206, { 'Content-Type': type, 'Content-Range': `bytes ${start}-${end}/${bytes.length}`, 'Accept-Ranges': 'bytes', 'Content-Length': end - start + 1 });
      response.end(bytes.subarray(start, end + 1));
    } else { response.writeHead(200, { 'Content-Type': type, 'Content-Length': bytes.length }); response.end(bytes); }
  });
  } }], server: { host: '127.0.0.1', port: 0 }, define: { 'import.meta.env.VITE_API_BASE_URL': JSON.stringify('http://127.0.0.1/') } });
  await server.listen();
  const origin = `http://127.0.0.1:${server.httpServer.address().port}`;
  page = await browser();
  const key = async (code, value) => {
    await page.send('Input.dispatchKeyEvent', { type: 'keyDown', windowsVirtualKeyCode: code, nativeVirtualKeyCode: code, key: value });
    await page.send('Input.dispatchKeyEvent', { type: 'keyUp', windowsVirtualKeyCode: code, nativeVirtualKeyCode: code, key: value });
  };
  const screenshot = async name => { const shot = await page.send('Page.captureScreenshot', { format: 'png' }); await writeFile(join(captures, `${name}.png`), Buffer.from(shot.data, 'base64')); };
  for (const [width, height] of [[1280, 720], [1920, 1080]]) {
    for (const platform of ['webos', 'tizen']) for (const type of ['MOVIE', 'EPISODE']) {
      await page.send('Emulation.setDeviceMetricsOverride', { width, height, deviceScaleFactor: 1, mobile: false });
      await page.send('Page.navigate', { url: `${origin}/scripts/player-e2e/index.html?platform=${platform}&type=${type}` });
      if (platform === 'webos') {
        await page.until(`document.querySelector('video')?.readyState >= 2`);
        if (await page.evaluate(`document.querySelector('video').paused`)) {
          await page.evaluate(`document.querySelector('.player-main-play').focus()`);
          await key(13, 'Enter');
        }
      }
      await page.until(`!!document.querySelector('button[aria-label="Pausar"]')`);
      await screenshot(`${platform}-${type}-${width}-play`);
      await page.click('Avanzar 10 segundos');
      await page.until(`!!document.querySelector('.sprite-frame img')?.complete`);
      assert.equal(await page.evaluate(`!!document.querySelector('.player-transport,.player-secondary-actions,.player-marker-actions')`), false, 'Competing controls during preview');
      const geometry = await page.evaluate(`(() => { const r=document.querySelector('.scrub-message').getBoundingClientRect(), p=document.querySelector('.player-progress').getBoundingClientRect(); return {top:r.top,bottom:r.bottom,left:r.left,right:r.right,progress:p.top} })()`);
      assert(geometry.top >= 0 && geometry.left >= 0 && geometry.right <= width && geometry.bottom < geometry.progress, JSON.stringify(geometry));
      const target = await page.evaluate(`document.querySelector('.scrub-message strong').textContent`);
      await key(39, 'ArrowRight');
      assert.notEqual(await page.evaluate(`document.querySelector('.scrub-message strong').textContent`), target);
      await screenshot(`${platform}-${type}-${width}-seek`);
      await key(461, 'BrowserBack');
      await page.until(`!document.querySelector('.scrub-message') && document.activeElement?.classList.contains('player-main-play')`);
      await page.click('Audio y subtítulos');
      await page.until(`!!document.querySelector('[role="dialog"]')`);
      await key(39, 'ArrowRight');
      assert.equal(await page.evaluate(`!!document.querySelector('.scrub-message')`), false);
      await screenshot(`${platform}-${type}-${width}-options`);
      await key(461, 'BrowserBack');
      await page.until(`!document.querySelector('[role="dialog"]') && document.activeElement?.textContent.includes('Audio y subtítulos')`);
      await key(461, 'BrowserBack');
      assert.equal(await page.evaluate(`!!document.querySelector('.player-transport')`), false);
      await key(39, 'ArrowRight');
      await page.until(`!!document.querySelector('.scrub-message')`);
      await key(13, 'Enter');
      await page.until(`!document.querySelector('.scrub-message') && window.fixturePosition() >= 9`);
      await page.click('Pausar');
      await page.until(`!!document.querySelector('button[aria-label="Reproducir"]')`);
      await page.click('Avanzar 10 segundos');
      await page.click('Cancelar');
      await page.until(`!!document.querySelector('button[aria-label="Reproducir"]') && !document.querySelector('.scrub-message')`);
      console.log(`PASS ${platform} ${type} ${width}×${height}: preview, focus, cancel, confirm, options, paused state`);
    }
  }
  assert.deepEqual(page.exceptions, []);
  console.log(`Capturas: ${captures}`);
} catch (error) {
  if (page) {
    console.error('Browser diagnostics:', await page.evaluate(`({body:document.body.innerText,video:document.querySelector('video')&&{error:document.querySelector('video').error?.message,paused:document.querySelector('video').paused,ready:document.querySelector('video').readyState}})`), page.exceptions);
    const shot = await page.send('Page.captureScreenshot', { format: 'png' });
    await writeFile(join(captures, 'failure.png'), Buffer.from(shot.data, 'base64'));
  }
  throw error;
} finally {
  await page?.close();
  await server?.close();
  // Captures are kept when requested; generated media always stays temporary.
  if (process.env.PLAYER_CAPTURES) await rm(fixtures, { recursive: true, force: true });
}
