import mermaid from "mermaid";

let mermaidInitialized = false;

function ensureMermaid() {
  if (mermaidInitialized) return;
  mermaid.initialize({
    startOnLoad: false,
    securityLevel: "strict",
    theme: "neutral",
  });
  mermaidInitialized = true;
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

  ensureMermaid();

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
