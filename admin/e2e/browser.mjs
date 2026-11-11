import { spawn } from 'node:child_process';
import { mkdtemp, rm } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { join } from 'node:path';

export async function browser() {
  if (!process.env.CHROME_BIN) throw new Error('Define CHROME_BIN con la ruta de Chromium o Chrome.');
  const directory = await mkdtemp(join(tmpdir(), 'tcgo-ads-e2e-'));
  const child = spawn(process.env.CHROME_BIN, ['--headless=new', '--no-sandbox', '--disable-dev-shm-usage', '--remote-debugging-port=0', `--user-data-dir=${directory}`, 'about:blank'], { stdio: ['ignore', 'ignore', 'pipe'] });
  let socket;
  const pending = new Map();
  let sequence = 0;
  const exceptions = [];
  const dialogs = [];
  const dialogAnswers = [];
  const close = async () => {
    socket?.close();
    if (child.pid && child.exitCode === null) {
      const exited = new Promise(resolve => child.once('exit', resolve));
      child.kill();
      await exited;
    }
    await rm(directory, { recursive: true, force: true, maxRetries: 5, retryDelay: 100 });
  };
  try {
    const endpoint = await new Promise((resolve, reject) => {
      let output = '';
      const timeout = setTimeout(() => reject(new Error('Chromium no inició en 15 segundos')), 15000);
      child.once('error', error => { clearTimeout(timeout); reject(error); });
      child.once('exit', () => { clearTimeout(timeout); reject(new Error('Chromium terminó durante el inicio')); });
      child.stderr.on('data', chunk => {
        output += chunk;
        const match = output.match(/DevTools listening on (ws:\/\/[^\s]+)/);
        if (match) { clearTimeout(timeout); resolve(match[1]); }
      });
    });
    const origin = new URL(endpoint);
    let pageTarget;
    const targetDeadline = Date.now() + 10000;
    while (!pageTarget) {
      const tabs = await (await fetch(`http://${origin.host}/json/list`)).json();
      pageTarget = tabs.find(tab => tab.type === 'page' && tab.webSocketDebuggerUrl);
      if (pageTarget) break;
      if (Date.now() >= targetDeadline) throw new Error('Chromium no creó la pestaña de prueba en 10 segundos');
      await new Promise(resolve => setTimeout(resolve, 100));
    }
    socket = new WebSocket(pageTarget.webSocketDebuggerUrl);
    await new Promise((resolve, reject) => {
      socket.addEventListener('open', resolve, { once: true });
      socket.addEventListener('error', reject, { once: true });
    });
    socket.addEventListener('message', event => {
      const message = JSON.parse(event.data);
      if (message.id) {
        const job = pending.get(message.id);
        if (!job) return;
        pending.delete(message.id);
        clearTimeout(job.timeout);
        if (message.error) job.reject(new Error(JSON.stringify(message.error))); else job.resolve(message.result);
      } else if (message.method === 'Runtime.exceptionThrown') {
        exceptions.push(message.params.exceptionDetails.exception?.description ?? message.params.exceptionDetails.text);
      } else if (message.method === 'Page.javascriptDialogOpening') {
        dialogs.push({ type: message.params.type, message: message.params.message });
        // Tests can exercise cancellation; affirmative is the default path.
        void send('Page.handleJavaScriptDialog', { accept: dialogAnswers.shift() ?? true }).catch(error => exceptions.push(error.message));
      }
    });
    const send = (method, params = {}) => new Promise((resolve, reject) => {
      const id = ++sequence;
      const timeout = setTimeout(() => { pending.delete(id); reject(new Error(`Tiempo agotado: ${method}`)); }, 15000);
      pending.set(id, { resolve, reject, timeout });
      socket.send(JSON.stringify({ id, method, params }));
    });
    const evaluate = async expression => {
      const result = await send('Runtime.evaluate', { expression, awaitPromise: true, returnByValue: true });
      if (result.exceptionDetails) throw new Error(result.exceptionDetails.exception?.description ?? result.exceptionDetails.text);
      return result.result.value;
    };
    const until = async (expression, timeoutMs = 12000) => {
      const deadline = Date.now() + timeoutMs;
      while (Date.now() < deadline) {
        if (await evaluate(expression)) return;
        await new Promise(resolve => setTimeout(resolve, 100));
      }
      throw new Error(`No se cumplió: ${expression}`);
    };
    const click = async label => {
      const expression = `(() => {const button = [...document.querySelectorAll('button,[role="radio"],input[type="radio"]')].find(x => (x.getAttribute('aria-label') || x.textContent.trim()) === ${JSON.stringify(label)} && x.getClientRects().length && !x.disabled); if (!button) return false; button.click(); return true})()`;
      await until(expression);
    };
    const fill = async (label, value) => {
      await until(`(() => {
        const label = [...document.querySelectorAll('label')].find(x => x.textContent.trim().startsWith(${JSON.stringify(label)}) && x.getClientRects().length);
        const input = label?.querySelector('input,select,textarea') ?? (label?.htmlFor ? document.getElementById(label.htmlFor) : null);
        if (!input || input.disabled) return false;
        const setter = Object.getOwnPropertyDescriptor(Object.getPrototypeOf(input), 'value').set;
        setter.call(input, ${JSON.stringify(String(value))});
        input.dispatchEvent(new Event('input', {bubbles:true})); input.dispatchEvent(new Event('change', {bubbles:true}));
        return true;
      })()`);
    };
    // Server commits normally; the caller loses exactly one response. This is
    // stronger than rejecting fetch before a request reaches the server.
    const loseNextResponse = async (path, method = 'POST') => evaluate(`(() => {
      const original = window.fetch;
      window.fetch = async (...args) => {
        const response = await original(...args);
        if (String(args[0]).endsWith(${JSON.stringify(path)}) && args[1]?.method === ${JSON.stringify(method)} && response.ok) {
          window.fetch = original;
          throw new TypeError('Respuesta perdida durante la prueba');
        }
        return response;
      };
    })()`);
    await send('Runtime.enable');
    await send('Page.enable');
    await send('Emulation.setDeviceMetricsOverride', { width: 1440, height: 1050, deviceScaleFactor: 1, mobile: false });
    return { send, evaluate, until, click, fill, loseNextResponse, exceptions, dialogs, queueDialogAnswer: accept => dialogAnswers.push(accept), close };
  } catch (error) {
    await close();
    throw error;
  }
}
