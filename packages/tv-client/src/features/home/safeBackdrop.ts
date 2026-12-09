export function safeBackdrop(source: string | null | undefined): string | null {
  const value = source?.trim();
  if (!value || /["'\\()\u0000-\u001f]/.test(value)) return null;
  if (value.startsWith('/') && !value.startsWith('//') || value.startsWith('./')) return value;
  try {
    const url = new URL(value);
    return (url.protocol === 'https:' || url.protocol === 'http:') && url.hostname ? value : null;
  } catch { return null; }
}
