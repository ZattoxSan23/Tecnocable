import { spawnSync } from 'node:child_process';
import { basename, dirname, resolve } from 'node:path';

const archive = process.env.TIZEN_WGT;
const serial = process.env.TIZEN_SERIAL;
const target = process.env.TIZEN_TARGET;
if (!archive || (!serial && !target)) throw new Error('Configura TIZEN_WGT y TIZEN_SERIAL o TIZEN_TARGET antes de instalar');
const command = process.env.TIZEN_CLI || 'tizen';
const file = resolve(archive);
const destination = serial ? ['-s', serial] : ['-t', target];
const result = spawnSync(command, ['install', ...destination, '--name', basename(file), '--', dirname(file)], { stdio: 'inherit' });
if (result.error) throw new Error(`No se pudo ejecutar ${command}: ${result.error.message}`);
if (result.status !== 0) process.exit(result.status || 1);
