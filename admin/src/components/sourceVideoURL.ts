export function browserPreviewURL(url: string): string {
  return url.replace("://10.0.2.2:8081/", "://localhost:8081/");
}