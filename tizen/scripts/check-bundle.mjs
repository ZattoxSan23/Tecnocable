import { existsSync, readFileSync, readdirSync } from 'node:fs';
import { resolve } from 'node:path';

const root = resolve(import.meta.dirname, '../dist');
const html = readFileSync(resolve(root, 'index.html'), 'utf8');
for (const name of ['index.html', 'config.xml', 'icon.png']) {
  if (!existsSync(resolve(root, name))) throw new Error(`Falta recurso Tizen: ${name}`);
}
if (/<script[^>]+type=["']module["']/.test(html)) throw new Error('Tizen requiere script clásico local');
if (!html.includes('$WEBAPIS/webapis/webapis.js')) throw new Error('Falta AVPlay en index.html');
const scripts = readdirSync(resolve(root, 'assets')).filter((name) => name.endsWith('.js'));
if (scripts.length !== 1) throw new Error(`Se esperaba un bundle JS, hay ${scripts.length}`);
const code = readFileSync(resolve(root, 'assets', scripts[0]), 'utf8');
if (/https?:\/\/(?:localhost|127\.0\.0\.1|10\.0\.2\.2)(?::|\/)/.test(code)) throw new Error('El bundle contiene una URL de desarrollo');
console.log(`Bundle Tizen válido: ${scripts[0]}`);
