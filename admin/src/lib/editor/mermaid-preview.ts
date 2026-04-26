import mermaidScriptURL from "mermaid/dist/mermaid.min.js?url";

let mermaidInitialized = false;
let mermaidLoadPromise: Promise<any> | null = null;

declare global {
  interface Window {
    mermaid?: {
      initialize: (config: Record<string, unknown>) => void;
      render: (id: string, code: string) => Promise<{ svg: string; bindFunctions?: (element: Element) => void }>;
    };
  }
}

async function loadMermaid() {
  if (typeof window === "undefined") {
    throw new Error("Mermaid preview is only available in the browser.");
  }

  if (window.mermaid) {
    return window.mermaid;
  }

  if (!mermaidLoadPromise) {
    mermaidLoadPromise = new Promise((resolve, reject) => {
      const existing = document.querySelector<HTMLScriptElement>('script[data-dhi-mermaid-runtime="true"]');
      if (existing) {
        existing.addEventListener("load", () => resolve(window.mermaid), { once: true });
        existing.addEventListener("error", () => reject(new Error("Failed to load Mermaid runtime.")), { once: true });
        return;
      }

      const script = document.createElement("script");
      script.src = mermaidScriptURL;
      script.async = true;
      script.dataset.dhiMermaidRuntime = "true";
      script.onload = () => resolve(window.mermaid);
      script.onerror = () => reject(new Error("Failed to load Mermaid runtime."));
      document.head.appendChild(script);
    });
  }

  const mermaid = await mermaidLoadPromise;
  if (!mermaid) {
    throw new Error("Mermaid runtime did not become available.");
  }
  return mermaid;
}

async function ensureMermaid() {
  const mermaid = await loadMermaid();
  if (!mermaidInitialized) {
    mermaid.initialize({
      startOnLoad: false,
      securityLevel: "strict",
      theme: "neutral",
    });
    mermaidInitialized = true;
  }
  return mermaid;
}

function nextMermaidID() {
  return `dhi-mermaid-${Math.random().toString(36).slice(2, 10)}`;
}

export async function renderMermaidCode(
  container: HTMLElement,
  code: string,
  options: { emptyLabel?: string } = {},
) {
  const normalized = code.trim();
  if (!normalized) {
    container.classList.remove("is-error");
    container.innerHTML = `<div class="dhi-mermaid__empty">${escapeHtml(options.emptyLabel ?? "Add Mermaid diagram source.")}</div>`;
    return;
  }

  const mermaid = await ensureMermaid();

  try {
    const renderTarget = document.createElement("div");
    const { svg, bindFunctions } = await mermaid.render(nextMermaidID(), normalized);
    renderTarget.className = "dhi-mermaid__diagram";
    renderTarget.innerHTML = svg;
    bindFunctions?.(renderTarget);
    container.classList.remove("is-error");
    container.replaceChildren(renderTarget);
  } catch (error) {
    container.classList.add("is-error");
    container.innerHTML = `<pre class="dhi-mermaid__error">${escapeHtml(
      error instanceof Error ? error.message : String(error),
    )}</pre>`;
  }
}

export function enhanceMermaidHtml(node: HTMLElement, _value?: unknown) {
  let disposed = false;

  async function apply() {
    const blocks = Array.from(
      node.querySelectorAll<HTMLElement>('[data-block-type="mermaid"][data-mermaid-code]'),
    );
    for (const block of blocks) {
      if (disposed) return;
      const code = block.getAttribute("data-mermaid-code") ?? "";
      const renderSlot =
        block.querySelector<HTMLElement>("[data-mermaid-render]") ?? block;
      await renderMermaidCode(renderSlot, code, { emptyLabel: "Add Mermaid diagram source." });
    }
  }

  queueMicrotask(() => {
    void apply();
  });

  return {
    update() {
      queueMicrotask(() => {
        void apply();
      });
    },
    destroy() {
      disposed = true;
    },
  };
}

function escapeHtml(value: string): string {
  return value
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;");
}
