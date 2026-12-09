export function browserPreviewURL(url: string, browserHost = typeof window === "undefined" ? "localhost" : window.location.hostname): string {
  try {
    const source = new URL(url);
    const host = source.hostname;
    const localAddress = host === "localhost" || host === "0.0.0.0" || host === "127.0.0.1" ||
      /^10\./.test(host) || /^192\.168\./.test(host) ||
      /^172\.(1[6-9]|2\d|3[01])\./.test(host);
    if (source.protocol !== "http:" || source.port !== "8081" || !localAddress) return url;
    source.hostname = browserHost || "localhost";
    return source.href;
  } catch {
    return url;
  }
}
