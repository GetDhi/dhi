(function (config) {
  const publication = new URL(config.siteURL);
  function isSearch(form) {
    return form instanceof HTMLFormElement && (
      form.classList.contains("search-form") ||
      new URL(form.getAttribute("action") || "", publication).pathname === config.searchURL
    );
  }
  function navigate(url) {
    const internal = url.origin === publication.origin &&
      (url.pathname === config.basePath || url.pathname.startsWith(config.basePath + "/"));
    const download = /\/(rss\.xml|sitemap\.xml|robots\.txt)$/.test(url.pathname) ||
      url.pathname.includes("/_themes/");
    window.parent.postMessage(internal && !download
      ? { type: "dhi:preview:navigate", path: url.pathname + url.search + url.hash }
      : { type: "dhi:preview:external", url: url.href }, "*");
  }
  function search(form) {
    const url = new URL(form.getAttribute("action") || config.searchURL, publication);
    url.search = new URLSearchParams(new FormData(form)).toString();
    navigate(url);
  }
  document.addEventListener("keydown", event => {
    const form = event.target instanceof Element ? event.target.closest("form") : null;
    if (event.key === "Enter" && !event.isComposing && isSearch(form)) {
      event.preventDefault(); event.stopImmediatePropagation(); search(form);
    } else if (event.key === "Escape" &&
      document.querySelector("[data-menu-toggle]")?.getAttribute("aria-expanded") !== "true" &&
      !document.querySelector("[data-language-switcher][open]")) {
      event.preventDefault(); event.stopImmediatePropagation();
      window.parent.postMessage({ type: "dhi:preview:escape" }, "*");
    }
  }, true);
  document.addEventListener("click", event => {
    const target = event.target instanceof Element ? event.target : null;
    const submit = target?.closest('button,input[type="submit"]');
    if (submit?.type === "submit" && submit.form) {
      event.preventDefault(); event.stopImmediatePropagation();
      if (isSearch(submit.form)) search(submit.form);
      return;
    }
    const link = target?.closest("a[href]");
    if (!link) return;
    const url = new URL(link.getAttribute("href"), publication.origin + config.currentPath);
    event.preventDefault(); event.stopImmediatePropagation();
    if (url.pathname === config.currentPath && !url.search && url.hash) {
      try { document.getElementById(decodeURIComponent(url.hash.slice(1)))?.scrollIntoView(); } catch {}
    } else navigate(url);
  }, true);
  // The iframe intentionally has no allow-forms permission. Search is handled
  // through clicks/Enter before the browser's native submission algorithm.
  document.addEventListener("submit", event => {
    event.preventDefault(); event.stopImmediatePropagation();
    if (isSearch(event.target)) search(event.target);
  }, true);
  document.querySelectorAll("form").forEach(form => {
    if (isSearch(form)) return;
    form.querySelectorAll('button[type="submit"],button:not([type]),input[type="submit"]').forEach(button => {
      button.disabled = true;
      button.title = "Submissions are disabled in preview";
    });
  });
  if (config.anchor) document.getElementById(config.anchor)?.scrollIntoView();
})(DHI_PREVIEW_CONFIG);
