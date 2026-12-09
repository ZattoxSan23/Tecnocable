import { readFile, writeFile } from 'node:fs/promises';
import { resolve } from 'node:path';
import { loadEnv } from 'vite';

const mode = process.argv[2] ?? 'production';
const env = loadEnv(mode, process.cwd(), 'VITE_');
const apiBaseUrl = env.VITE_API_BASE_URL?.trim();
if (!apiBaseUrl) throw new Error('VITE_API_BASE_URL es obligatorio para declarar los destinos de red de Tizen');
if (mode === 'production' && !env.VITE_TIZEN_ALLOWED_ORIGINS?.trim()) {
  throw new Error('Define VITE_TIZEN_ALLOWED_ORIGINS con todos los orígenes de API y medios usados por el catálogo');
}

function originOf(value, label) {
  let url;
  try { url = new URL(value.trim()); }
  catch { throw new Error(`${label} debe ser una URL absoluta HTTP o HTTPS`); }
  if (!['http:', 'https:'].includes(url.protocol) || url.username || url.password ||
      url.search || url.hash || !['', '/'].includes(url.pathname)) {
    throw new Error(`${label} debe ser un origen HTTP(S), sin credenciales, ruta, consulta ni fragmento`);
  }
  if (mode === 'production' && url.protocol !== 'https:') {
    throw new Error(`${label} debe usar HTTPS en builds de producción`);
  }
  return url.origin;
}

const origins = new Set([originOf(apiBaseUrl, 'VITE_API_BASE_URL')]);
for (const item of (env.VITE_TIZEN_ALLOWED_ORIGINS ?? '').split(',').map((value) => value.trim()).filter(Boolean)) {
  origins.add(originOf(item, 'VITE_TIZEN_ALLOWED_ORIGINS'));
}

const configPath = resolve(process.cwd(), 'dist/config.xml');
const xml = await readFile(configPath, 'utf8');
const marker = '<!-- TIZEN_ACCESS_ALLOWLIST -->';
if (!xml.includes(marker) || xml.indexOf(marker) !== xml.lastIndexOf(marker)) {
  throw new Error('No se encontró el marcador único TIZEN_ACCESS_ALLOWLIST en dist/config.xml');
}
const entries = [...origins].map((origin) => `  <access origin="${origin}" subdomains="false"/>`).join('\n');
await writeFile(configPath, xml.replace(marker, entries), 'utf8');
console.log(`Lista de red Tizen: ${origins.size} origen(es) explícitos`);
