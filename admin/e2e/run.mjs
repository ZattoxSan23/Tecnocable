import { spawn } from 'node:child_process';
import { fileURLToPath } from 'node:url';
import { compose, origin } from './fixtures.mjs';

function run(command, args) {
  return new Promise((resolve, reject) => {
    const child = spawn(command, args, { stdio: 'inherit' });
    child.once('error', reject);
    child.once('exit', code => code === 0 ? resolve() : reject(new Error(`${command} terminó con código ${code}`)));
  });
}
if (!process.env.CHROME_BIN) throw new Error('Define CHROME_BIN con la ruta de Chrome/Chromium antes de ejecutar npm run test:e2e.');
try {
  await run('docker', ['compose', '-f', compose, 'down', '--volumes']);
  await run('docker', ['compose', '-f', compose, 'up', '-d', '--build']);
  let ready = false;
  for (let i = 0; i < 60; i++) {
    try { ready = (await fetch(origin + '/health/ready')).ok; } catch { /* El servidor sigue iniciando. */ }
    if (ready) break;
    await new Promise(resolve => setTimeout(resolve, 1000));
  }
  if (!ready) throw new Error('El entorno aislado no respondió a la comprobación de disponibilidad.');
  const suites = process.argv.slice(2).length ? process.argv.slice(2) : ['wizard.spec.ts', 'advertising.spec.ts', 'campaign-edit.spec.ts', 'material-simple.spec.ts', 'gif-banner.spec.ts', 'ad-window-scenarios.spec.ts', 'ad-settings-draft.spec.ts', 'ad-schedule-flow.spec.ts', 'ad-commercial-options.spec.ts', 'ad-production-regression.spec.ts', 'ad-paused-edit.spec.ts'];
  await run(process.execPath, ['--experimental-strip-types', '--test', '--test-concurrency=1', ...suites.map(name => fileURLToPath(new URL(name, import.meta.url)))]);
} finally {
  await run('docker', ['compose', '-f', compose, 'down', '--volumes']);
}
