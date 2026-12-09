// Only a public HTTPS origin may be embedded in a release TV client.
// This checks configuration, not DNS/TLS reachability or store readiness.
export function rejectTVClientSecrets(env) {
  const secretKeys = Object.keys(env).filter((key) => /(TOKEN|SECRET|PASSWORD|CREDENTIAL|PRIVATE_KEY|API_KEY)/i.test(key));
  if (secretKeys.length) {
    throw new Error(`No pongas secretos en variables VITE_ del cliente TV: ${secretKeys.join(', ')}`);
  }
}

export function validateTVApiURL(value) {
  let url;
  try { url = new URL(value); } catch { throw new Error('Configura el origen HTTPS de la API'); }
  const hostname = url.hostname.toLowerCase();
  if (url.protocol !== 'https:' || !hostname || url.username || url.password || url.search || url.hash ||
      url.pathname !== '/' || hostname === 'localhost' || hostname.endsWith('.localhost') ||
      hostname.endsWith('.invalid') || hostname.endsWith('.test') || hostname.endsWith('.example') ||
      hostname.endsWith('.local') || hostname.startsWith('[') ||
      /^\d+\.\d+\.\d+\.\d+$/.test(hostname)) {
    throw new Error('La API del cliente release debe ser un origen HTTPS público, sin ruta ni credenciales');
  }
  return url.href;
}
