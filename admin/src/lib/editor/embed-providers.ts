export type SupportedEmbedProvider = "codepen" | "github_gist";

export type NormalizedEmbed = {
  provider: SupportedEmbedProvider;
  url: string;
  title: string;
  height: number;
};

export type EmbedRenderPayload = {
  title: string;
  height: number;
  src?: string;
  srcdoc?: string;
  allow?: string;
  sandbox?: string;
};

const CODEPEN_RE =
  /^https?:\/\/(?:www\.)?codepen\.io\//i;
const GITHUB_GIST_RE =
  /^https?:\/\/(?:www\.)?gist\.github\.com\/([^/]+)\/([a-z0-9]+)(?:\/?(?:\?file=([^#]+))?)?/i;

export function supportedEmbedProviders(): SupportedEmbedProvider[] {
  return ["codepen", "github_gist"];
}

export function supportedEmbedProviderLabel(provider: SupportedEmbedProvider): string {
  switch (provider) {
    case "codepen":
      return "CodePen";
    case "github_gist":
      return "GitHub Gist";
  }
}

export function supportedEmbedProviderExample(provider: SupportedEmbedProvider): string {
  switch (provider) {
    case "codepen":
      return "https://codepen.io/team/codepen/pen/PNaGbb";
    case "github_gist":
      return "https://gist.github.com/octocat/9257657?file=hello_world.rb";
  }
}

export function normalizeEmbedInput(input: string): NormalizedEmbed | null {
  const url = input.trim();
  if (!url) return null;

  const codepen = normalizeCodePen(url);
  if (codepen) return codepen;

  const gist = normalizeGitHubGist(url);
  if (gist) return gist;

  return null;
}

export function normalizeEmbedAttrs(attrs: Record<string, unknown> | undefined): NormalizedEmbed | null {
  const provider = String(attrs?.provider ?? "").trim().toLowerCase() as SupportedEmbedProvider | "";
  const url = String(attrs?.url ?? "").trim();
  if (!url) return null;

  if (provider === "codepen") return normalizeCodePen(url);
  if (provider === "github_gist") return normalizeGitHubGist(url);

  return normalizeEmbedInput(url);
}

export function buildEmbedRenderPayload(embed: NormalizedEmbed): EmbedRenderPayload {
  switch (embed.provider) {
    case "codepen":
      return {
        title: embed.title,
        height: embed.height,
        src: buildCodePenEmbedSrc(embed.url),
        allow:
          "accelerometer; autoplay; camera; clipboard-write; encrypted-media; fullscreen; geolocation; gyroscope; microphone; midi; payment; picture-in-picture; xr-spatial-tracking",
        sandbox:
          "allow-forms allow-modals allow-pointer-lock allow-popups allow-popups-to-escape-sandbox allow-presentation allow-same-origin allow-scripts",
      };
    case "github_gist":
      return {
        title: embed.title,
        height: embed.height,
        srcdoc: buildGitHubGistSrcDoc(embed.url),
        sandbox: "allow-popups allow-popups-to-escape-sandbox allow-scripts",
      };
  }
}

function normalizeCodePen(url: string): NormalizedEmbed | null {
  const parsed = parseCodePen(url);
  if (!parsed) return null;
  return {
    provider: "codepen",
    url: parsed.canonicalURL,
    title: "CodePen embed",
    height: 420,
  };
}

function normalizeGitHubGist(url: string): NormalizedEmbed | null {
  const match = url.match(GITHUB_GIST_RE);
  if (!match) return null;
  const [, user, gistID, fileName] = match;
  const normalized = fileName
    ? `https://gist.github.com/${user}/${gistID}?file=${encodeURIComponent(fileName)}`
    : `https://gist.github.com/${user}/${gistID}`;
  return {
    provider: "github_gist",
    url: normalized,
    title: "GitHub Gist embed",
    height: 380,
  };
}

function buildCodePenEmbedSrc(url: string): string {
  const parsed = parseCodePen(url);
  if (!parsed) return url;
  return `https://codepen.io/${parsed.accountPath}/embed/${parsed.penID}?default-tab=result`;
}

function parseCodePen(url: string): { accountPath: string; penID: string; canonicalURL: string } | null {
  if (!CODEPEN_RE.test(url)) return null;
  let parsed: URL;
  try {
    parsed = new URL(url);
  } catch {
    return null;
  }
  if (!/^(?:www\.)?codepen\.io$/i.test(parsed.hostname)) return null;
  const parts = parsed.pathname.split("/").filter(Boolean);
  if (parts.length < 3) return null;

  if (parts[0] === "team" && parts.length >= 4) {
    const [teamKeyword, teamName, mode, penID] = parts;
    if (!["pen", "full", "details", "embed", "debug"].includes(mode)) return null;
    const accountPath = `${teamKeyword}/${teamName}`;
    return {
      accountPath,
      penID,
      canonicalURL: `https://codepen.io/${accountPath}/pen/${penID}`,
    };
  }

  const [user, mode, penID] = parts;
  if (!["pen", "full", "details", "embed", "debug"].includes(mode)) return null;
  return {
    accountPath: user,
    penID,
    canonicalURL: `https://codepen.io/${user}/pen/${penID}`,
  };
}

function buildGitHubGistSrcDoc(url: string): string {
  const match = url.match(GITHUB_GIST_RE);
  if (!match) return "";
  const [, user, gistID, fileName] = match;
  const fileQuery = fileName ? `?file=${encodeURIComponent(fileName)}` : "";
  const scriptURL = `https://gist.github.com/${user}/${gistID}.js${fileQuery}`;
  return `<!doctype html><html><head><meta charset="utf-8"><base target="_blank"><style>html,body{margin:0;padding:0;background:transparent;color:inherit;font:14px/1.6 system-ui,-apple-system,BlinkMacSystemFont,"Segoe UI",sans-serif}.gist,.gist-file,.gist-data,.gist-meta{margin:0!important}.gist .gist-file{border:0!important;border-radius:0!important}</style></head><body><script src="${scriptURL}"></script></body></html>`;
}
