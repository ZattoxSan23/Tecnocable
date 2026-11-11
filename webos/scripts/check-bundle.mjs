import { readFileSync, readdirSync, existsSync } from 'node:fs';
import { resolve } from 'node:path';

const root = resolve(import.meta.dirname, '../dist');
const html = readFileSync(resolve(root, 'index.html'), 'utf8');
const info = JSON.parse(readFileSync(resolve(root, 'appinfo.json'), 'utf8'));
for (const name of ['index.html', info.main, info.icon, info.largeIcon, 'webOSTVjs-1.2.13/webOSTV.js']) {
  if (!existsSync(resolve(root, name))) throw new Error(`Falta recurso del paquete: ${name}`);
}
if (/<script[^>]+type=["']module["']/.test(html)) throw new Error('webOS file:// requiere script clásico, no type=module');
if (!html.includes('src="./webOSTVjs-1.2.13/webOSTV.js"')) throw new Error('Falta cargar webOSTV.js en el HTML');
if (/localhost|127\.0\.0\.1|10\.0\.2\.2/.test(html)) throw new Error('El bundle contiene una URL de desarrollo');
const scripts = readdirSync(resolve(root, 'assets')).filter((name) => name.endsWith('.js'));
if (scripts.length !== 1) throw new Error(`Se esperaba un único bundle JS, hay ${scripts.length}`);
console.log(`Bundle webOS válido: ${scripts[0]}`);
