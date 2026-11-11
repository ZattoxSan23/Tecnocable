import { spawnSync } from 'node:child_process';
import { resolve } from 'node:path';

const profile = process.env.TIZEN_CERT_PROFILE;
if (!profile) throw new Error('Configura TIZEN_CERT_PROFILE con el perfil de certificado Samsung');
const command = process.env.TIZEN_CLI || 'tizen';
const result = spawnSync(command, ['package', '-t', 'wgt', '-s', profile, '--', resolve(import.meta.dirname, '../dist')], { stdio: 'inherit' });
if (result.error) throw new Error(`No se pudo ejecutar ${command}: ${result.error.message}`);
if (result.status !== 0) process.exit(result.status || 1);
