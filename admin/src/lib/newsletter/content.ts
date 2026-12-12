export function htmlToPlainText(html: string): string {
  const document = new DOMParser().parseFromString(html, "text/html");
  document.querySelectorAll("script,style,template,noscript").forEach((node) => node.remove());
  document.querySelectorAll("br").forEach((node) => node.replaceWith("\n"));
  document
    .querySelectorAll("p,div,h1,h2,h3,h4,h5,h6,li,tr,blockquote")
    .forEach((node) => node.append("\n"));
  return (document.body.textContent ?? "")
    .replace(/[ \t]+/g, " ")
    .replace(/ *\n */g, "\n")
    .replace(/\n{3,}/g, "\n\n")
    .trim();
}

export function newsletterFromEntry(
  data: Record<string, unknown>,
  fallbackTitle: string,
  renderDocument: (value: unknown) => string,
) {
  const title = [data.title, data.name, fallbackTitle].find(
    (value) => typeof value === "string" && value.trim(),
  ) as string;
  let content = "";
  for (const value of [data.body, data.content, data.excerpt]) {
    if (typeof value === "string" && value.trim()) {
      content = value;
      break;
    }
    if (value && typeof value === "object" && "type" in value && value.type === "doc") {
      content = renderDocument(value);
      if (content) break;
    }
  }
  const heading = title
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;");
  return { subject: title, html: `<h1>${heading}</h1>\n${content}` };
}

export function newsletterPreview(html: string): string {
  return `<!doctype html><html><head><meta charset="utf-8"><meta http-equiv="Content-Security-Policy" content="default-src 'none'; img-src https: data:; style-src 'unsafe-inline'; base-uri 'none'; form-action 'none'"><meta name="viewport" content="width=device-width, initial-scale=1"><style>body{margin:0;padding:20px;font:14px/1.6 system-ui,sans-serif;overflow-wrap:anywhere;color:#171717;background:white}img,table,video{max-width:100%}pre{white-space:pre-wrap}*{box-sizing:border-box}</style></head><body>${html}</body></html>`;
}
