<script lang="ts">
  import { untrack } from "svelte";
  import { app } from "$lib/stores/app.svelte";
  import { api } from "$lib/api/client";
  import { spacesApi, type SiteSettings } from "$lib/api/spaces";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  import { Switch } from "$lib/components/ui/switch";
  import * as Dialog from "$lib/components/ui/dialog";
  import AssetPicker from "$lib/components/media/AssetPicker.svelte";
  import { toast } from "$lib/stores/toast.svelte";
 import { navigate } from "$lib/router";
  import { Loader2, Plus, X, ArrowUp, ArrowDown, RotateCcw, Eye } from "@lucide/svelte";

  let { key }: { key: string } = $props();
  type Field = { name: string; label: string; type: string; default: unknown; group: string; scope: "theme" | "brand" | "publication"; options?: string[]; min?: number; max?: number; when?: string };
  type Manifest = { key: string; name: string; settings_version: number; capabilities: string[]; settings: Field[] };
  let manifests = $state<Manifest[]>([]);
  let site = $state<SiteSettings | null>(null);
  let baseline = $state("");
  let loading = $state(true), saving = $state(false), error = $state(""), saved = $state(false);
  let selectedGroup = $state("Layout");
  let previewOpen = $state(false), previewHTML = $state(""), previewError = $state(""), previewLoading = $state(false);
  let previewWidth = $state<"desktop" | "mobile">("desktop");
  let previewState = $state("");
  let previewFrame = $state<HTMLIFrameElement>();
  let previewPath = $state("/");
  let previewRequestedPath = $state("/");
  let previewHistory = $state<string[]>([]);
  let previewSamples = $state(false);
  let previewExternalURL = $state("");
  let sampleDialogOpen = $state(false), addingSamples = $state(false), sampleError = $state("");
  let sampleStatus = $state<"draft" | "published">("draft");
  let samplesMessage = $state("");
  const canAddSamples = $derived(!!app.currentSpace?.capabilities?.manage_collections && !!app.currentSpace?.capabilities?.manage_entries && !!app.currentSpace?.capabilities?.manage_assets);
  $effect(() => {
    const handleMessage=(event: MessageEvent)=>{
      if(!previewOpen || !previewFrame || event.source!==previewFrame.contentWindow)return;
      if(event.data?.type==="dhi:preview:escape"){previewRequest++;previewOpen=false;return;}
      if(event.data?.type==="dhi:preview:navigate" && typeof event.data.path==="string" && event.data.path.startsWith("/") && event.data.path.length<=2048)void loadPreview(event.data.path,true);
      if(event.data?.type==="dhi:preview:external" && typeof event.data.url==="string") {try{const url=new URL(event.data.url);if(["http:","https:","mailto:","tel:"].includes(url.protocol))previewExternalURL=url.href;}catch{}}
    };
    window.addEventListener("message",handleMessage);return()=>window.removeEventListener("message",handleMessage);
  });
  let previewContainer = $state<HTMLDivElement>();
  let previewBounds = $state({width: 1280, height: 700});
  const previewTargetWidth = $derived(previewWidth === "mobile" ? 390 : 1280);
  const previewScale = $derived(Math.min(1, previewBounds.width / previewTargetWidth));
  $effect(() => {const container=previewContainer;if(!container)return;const observer=new ResizeObserver(([entry])=>{previewBounds={width:entry.contentRect.width,height:entry.contentRect.height};});observer.observe(container);return()=>observer.disconnect();});
  let pickerField = $state<Field | null>(null);
  let upgrading = $state(false);
  let loadRequest = 0, previewRequest = 0;
  const manifest = $derived(manifests.find(m => m.key === site?.theme.key));
  const fields = $derived([...(manifest?.settings ?? []), ...(manifest?.settings ?? []).filter(f => f.scope === "brand").map(f => ({ ...f, name: `override_${f.name}`, scope: "theme" as const, group: "Theme overrides", when: "use_brand_overrides", default: site?.brand?.[f.name] ?? f.default }))]);
  const groups = $derived([...new Set(fields.map(f => f.group)), "Navigation", "Blog setup"]);
  const dirty = $derived(!!site && JSON.stringify(site) !== baseline);
  const previewStale = $derived(!!previewHTML && JSON.stringify(site) !== previewState);
  $effect(() => {if(manifest && !groups.includes(selectedGroup))selectedGroup=groups[0]??"Navigation";});
  const palettes = [
    { name: "Paper", values: ["#faf9f6", "#20211f", "#646660", "#315b4c", "#d9dbd4"] },
    { name: "Ink", values: ["#ffffff", "#161b22", "#59636e", "#244fc0", "#d9dee5"] },
    { name: "Night", values: ["#191d24", "#f3f0e9", "#adb5bf", "#a8cfb3", "#3b424c"] },
  ];
  const colorKeys = ["background_color", "text_color", "muted_color", "accent_color", "border_color"];
  function values(field: Field): Record<string, unknown> {
    if (!site) return {};
    if (field.scope === "theme") return site.theme.settings;
    return field.scope === "brand" ? (site.brand ??= {}) : (site.publication ??= {});
  }
  function value(field: Field): unknown {
    if (!site) return field.default;
    const map = field.scope === "theme" ? site.theme.settings : field.scope === "brand" ? site.brand : site.publication;
    return map?.[field.name] ?? field.default;
  }
  function set(field: Field, next: unknown) { values(field)[field.name] = next; saved = false; }
  function reset(field: Field) { if((field.scope === "theme" && field.name.startsWith("override_")) || ["intro_title", "intro_text"].includes(field.name)) {set(field,null);} else set(field, field.default); }
  function switchTheme(next: string) {
    if (!site || next === site.theme.key) return;
    site.theme.presets ??= {};
    site.theme.presets[site.theme.key] = structuredClone($state.snapshot(site.theme.settings));
    site.theme.key = next;
    site.theme.settings = structuredClone($state.snapshot(site.theme.presets[next] ?? {}));
    site.theme.settings_version = site.theme.preset_versions?.[next] ?? manifests.find(m => m.key === next)?.settings_version;
    saved = false;
  }
  async function load() {
    const request = ++loadRequest;
    loading = true; error = "";
    try {
      const [definition, current] = await Promise.all([api.get<{ themes: Manifest[] }>(`/spaces/${key}/appearance`), spacesApi.get(key)]);
      if (request !== loadRequest) return;
      manifests = definition.themes;
      if (!current.space.site) throw new Error("Publication settings are unavailable");
      const next = structuredClone(current.space.site);
      next.brand ??= {}; next.publication ??= {};
      // Read legacy shared settings without discarding extension-defined values.
      for (const field of manifests.find(m => m.key === next.theme.key)?.settings ?? []) {
        const map = field.scope === "brand" ? next.brand : field.scope === "publication" ? next.publication : next.theme.settings;
        if (!(field.name in map) && field.name in next.theme.settings) map[field.name] = next.theme.settings[field.name];
      }
      next.footer_navigation ??= []; next.social_links ??= [];
      site = next; baseline = JSON.stringify(next); saved = false;
    } catch (err) { if (request === loadRequest) error = err instanceof Error ? err.message : "Unable to load appearance"; }
    finally { if (request === loadRequest) loading = false; }
  }
  $effect(() => {const warn=(event: BeforeUnloadEvent)=>{if(dirty){event.preventDefault();event.returnValue="";}};window.addEventListener("beforeunload",warn);return()=>window.removeEventListener("beforeunload",warn);});
  $effect(() => { key; untrack(() => { previewRequest++; previewHTML = ""; previewOpen = false; previewPath="/";previewHistory=[];previewSamples=false;sampleDialogOpen=false;samplesMessage=""; void load(); }); });
  function contrast(a: string, b: string) {
    function luminance(hex: string) {
      if (!/^#[0-9a-f]{6}$/i.test(hex)) return NaN;
      const rgb = [1, 3, 5].map(i => parseInt(hex.slice(i, i + 2), 16) / 255).map(v => v <= .04045 ? v / 12.92 : ((v + .055) / 1.055) ** 2.4);
      return rgb[0] * .2126 + rgb[1] * .7152 + rgb[2] * .0722;
    }
    const x = luminance(a), y = luminance(b); return (Math.max(x, y) + .05) / (Math.min(x, y) + .05);
  }
  function contrastWarning(field: Field) {
    if (field.type !== "color" || !["text_color", "muted_color", "accent_color"].includes(field.name.replace("override_", ""))) return "";
    const bg = fields.find(f => f.name === (field.name.startsWith("override_") ? "override_background_color" : "background_color"));
    const ratio = contrast(String(value(field)), String(bg ? value(bg) : "#faf9f6"));
    return ratio < 4.5 ? `Low text contrast (${ratio.toFixed(1)}:1). Aim for 4.5:1.` : "";
  }
  function applyPalette(colors: string[]) {
    manifest?.settings.filter(f => f.scope === "brand" && colorKeys.includes(f.name)).forEach(f => set(f, colors[colorKeys.indexOf(f.name)]));
  }
  async function save(event: SubmitEvent) {
    event.preventDefault(); if (!site || saving) return;
    saving = true; error = ""; saved = false;
    const slug = key;
    try {
      const { space } = await spacesApi.updateSite(slug, {
        theme: site.theme, publication: site.publication, brand: site.brand,
        navigation: site.navigation, footer_navigation: site.footer_navigation, social_links: site.social_links,
      });
      if (key !== slug) return;
      if (!space.site) throw new Error("The server did not return the saved appearance");
      app.updateSpaceSite(space);
      // Keep the complete local draft; successful server validation is the save boundary.
      site = { ...site, theme: space.site.theme, publication: space.site.publication, brand: space.site.brand };
      baseline = JSON.stringify(site); saved = true; toast.success("Appearance saved");
    } catch (err) { if (key === slug) error = err instanceof Error ? err.message : "Unable to save appearance"; }
    finally { saving = false; }
  }
  async function preview() { await loadPreview(previewPath); }
  async function loadPreview(path: string, navigation = false) {
    if (!site) return;
    const request = ++previewRequest, snapshot = JSON.stringify(site);
    previewRequestedPath=path;previewOpen = true; previewLoading = true; previewError = ""; previewExternalURL = "";
    try {
      const response = await fetch(`/api/v1/spaces/${key}/appearance/preview`, { method: "POST", headers: { "Content-Type": "application/json" }, credentials: "same-origin", body: JSON.stringify({ site, path, sample_content: previewSamples }) });
      if (!response.ok) { const failure = await response.json().catch(() => ({})); throw new Error(failure.error || "Unable to load preview"); }
      const html = await response.text(); if (request !== previewRequest) return;
      const resolvedPath=response.headers.get("X-Dhi-Preview-Path") || path;
      if(!previewHistory.length)previewHistory=[resolvedPath];
      else if(navigation && resolvedPath!==previewHistory.at(-1))previewHistory=[...previewHistory,resolvedPath];
      previewPath=resolvedPath;previewHTML = html; previewState = snapshot;
    } catch (err) { if (request === previewRequest) previewError = err instanceof Error ? err.message : "Unable to load preview"; }
    finally { if (request === previewRequest) previewLoading = false; }
  }
  function previewBack() {if(previewHistory.length<2)return;previewHistory=previewHistory.slice(0,-1);void loadPreview(previewHistory.at(-1)!);}
  function changePreviewSource(samples: boolean) {previewSamples=samples;previewPath="/";previewHistory=[];void loadPreview("/");}
  function openSampleDialog() {sampleStatus="draft";sampleError="";sampleDialogOpen=true;}
  async function addSamples(event: SubmitEvent) {
    event.preventDefault();if(addingSamples)return;addingSamples=true;sampleError="";
    const slug=key;
    try {
      const {result}=await api.post<{result:{added:number;existing:number;posts:number;status:string}}>(`/spaces/${slug}/blog/samples`,{status:sampleStatus});
      if(key!==slug)return;
      await app.loadCollections();sampleDialogOpen=false;
      const count=result.posts||result.added;
      const noun=result.posts ? (count===1 ? "post" : "posts") : (count===1 ? "entry" : "entries");
      samplesMessage=result.added ? `${count} sample ${noun} added${result.status==="draft" ? (count===1 ? " as a draft" : " as drafts") : " and published"}.` : "Samples already exist. Their content and status were preserved.";
      toast.success(samplesMessage);
    } catch(err){if(key===slug)sampleError=err instanceof Error?err.message:"Unable to add sample content";}
    finally{addingSamples=false;}
  }
  type LinkGroup = "navigation" | "footer_navigation" | "social_links";
  function move(group: LinkGroup, index: number, direction: number) {
    if (!site) return;
    const items = [...(site[group] ?? [])]; [items[index], items[index + direction]] = [items[index + direction], items[index]]; site[group] = items;
  }
  async function upgrade() {
    upgrading = true; error = "";
    try { await api.post(`/spaces/${key}/blog/upgrade`); await app.loadCollections(); toast.success("Blog fields are ready"); }
    catch (err) { error = err instanceof Error ? err.message : "Unable to update blog fields"; }
    finally { upgrading = false; }
  }
</script>

{#if loading}
  <div class="flex min-h-48 items-center justify-center gap-2 text-sm text-muted-foreground" role="status"><Loader2 class="size-4 animate-spin" /> Loading appearance…</div>
{:else if !site || !manifest}
  <div role="alert" class="py-6 space-y-3"><p class="text-sm text-destructive">{error || "This theme is unavailable."}</p><Button variant="outline" onclick={load}>Try again</Button></div>
{:else}
  <form onsubmit={save} class="min-w-0">
    <div class="sticky top-0 z-10 flex flex-wrap items-center justify-between gap-3 border-b bg-background py-4">
      <div><h2 class="text-sm font-semibold">Public appearance</h2>{#if manifests.length > 1}<select aria-label="Public theme" class="appearance-select mt-1 max-w-56" value={site.theme.key} onchange={e => switchTheme(e.currentTarget.value)}>{#each manifests as theme}<option value={theme.key}>{theme.name}</option>{/each}</select>{:else}<p class="text-xs text-muted-foreground">{manifest.name}</p>{/if}</div>
      <div class="flex items-center gap-2"><Button variant="outline" size="sm" onclick={preview}><Eye class="size-4" />Preview</Button><Button type="submit" size="sm" disabled={saving || !dirty}>{#if saving}<Loader2 class="size-4 animate-spin" />{/if}{saving ? "Saving…" : "Save appearance"}</Button></div>
    </div>
    {#if error}<p role="alert" class="py-3 text-sm text-destructive">{error}</p>{/if}
    <fieldset disabled={saving} class="min-w-0">
      <div class="appearance-workspace">
        <label class="mobile-section-picker"><span class="sr-only">Appearance section</span><select aria-label="Appearance section" class="appearance-select" bind:value={selectedGroup}>{#each groups as group}<option value={group}>{group}</option>{/each}</select></label>
        <nav class="appearance-sections" aria-label="Appearance sections">{#each groups as group}<button type="button" class:active={selectedGroup === group} aria-current={selectedGroup === group ? "true" : undefined} onclick={() => selectedGroup = group}>{group}</button>{/each}</nav>
        <section class="min-w-0 py-5" aria-label={selectedGroup}>
          <div class="mb-5 flex items-center justify-between gap-3"><h3 class="text-sm font-semibold">{selectedGroup}</h3>{#if selectedGroup === "Palette" || selectedGroup === "Typography"}<Button size="sm" variant="ghost" onclick={() => fields.filter(f => f.group === selectedGroup).forEach(reset)}><RotateCcw class="size-3.5" />Reset {selectedGroup.toLowerCase()}</Button>{/if}</div>
          {#if (selectedGroup === "Layout" || selectedGroup === groups[0]) && ["introduction", "newsletter", "comments", "footer_navigation", "social_links"].some(capability => !manifest.capabilities.includes(capability))}<p class="mb-5 text-xs text-muted-foreground">This theme does not display: {["introduction", "newsletter", "comments", "footer_navigation", "social_links"].filter(capability => !manifest.capabilities.includes(capability)).map(label => label.replaceAll("_", " ")).join(", ")}. Those settings stay saved.</p>{/if}
          {#if selectedGroup === "Palette"}<div class="mb-6 flex flex-wrap gap-2">{#each palettes as palette}<Button variant="outline" size="sm" onclick={() => applyPalette(palette.values)}><span class="flex -space-x-1" aria-hidden="true">{#each palette.values.slice(0, 4) as color}<span class="size-3 rounded-full border" style:background={color}></span>{/each}</span>{palette.name}</Button>{/each}</div>{/if}
          <div class="space-y-5">
            {#each fields.filter(f => f.group === selectedGroup) as field (field.name)}
              {#if !field.when || (fields.find(f => f.name === field.when) && value(fields.find(f => f.name === field.when)!))}
                <div class="space-y-2">
                  <div class="flex items-center justify-between gap-3"><label for={`appearance-${field.name}`} class="text-sm font-medium">{field.label}</label>{#if field.type === "boolean"}<Switch id={`appearance-${field.name}`} checked={value(field) === true} onCheckedChange={next => set(field, next)} />{:else}<Button variant="ghost" size="icon-sm" aria-label={`Reset ${field.label.toLowerCase()}`} onclick={() => reset(field)}><RotateCcw class="size-3.5" /></Button>{/if}</div>
                  {#if field.type === "select" || field.type === "font"}<select id={`appearance-${field.name}`} class="appearance-select" value={String(value(field))} onchange={e => set(field, e.currentTarget.value)}>{#each field.options ?? [] as option}<option value={option}>{option.charAt(0).toUpperCase() + option.slice(1)}</option>{/each}</select>
                  {:else if field.type === "color"}<div class="flex items-center gap-2"><input type="color" aria-label={`${field.label} picker`} value={String(value(field))} oninput={e => set(field, e.currentTarget.value)} class="h-9 w-10 cursor-pointer rounded border bg-transparent p-1" /><Input id={`appearance-${field.name}`} class="max-w-40 font-mono" value={String(value(field))} pattern="#[0-9a-fA-F]{6}" required oninput={e => set(field, e.currentTarget.value)} /> </div>{#if contrastWarning(field)}<p class="text-xs text-amber-700 dark:text-amber-400">{contrastWarning(field)}</p>{/if}
                  {:else if field.type === "textarea"}<textarea id={`appearance-${field.name}`} class="appearance-select min-h-24 resize-y" placeholder={field.name === "intro_text" && site.publication?.intro_text == null ? site.tagline : undefined} value={String(value(field))} oninput={e => set(field, e.currentTarget.value)}></textarea>
                  {:else if field.type === "image"}<div class="flex flex-wrap gap-2"><Input id={`appearance-${field.name}`} class="min-w-0 flex-1" value={String(value(field))} placeholder="Image URL" oninput={e => set(field, e.currentTarget.value)} /><Button variant="outline" onclick={() => pickerField = field}>Choose image</Button></div>{#if value(field)}<img class="max-h-40 max-w-full object-contain" src={String(value(field))} alt="Selected introduction" />{/if}
                  {:else if field.type === "number"}<Input id={`appearance-${field.name}`} type="number" step="any" min={field.min} max={field.max} value={Number(value(field))} oninput={e => set(field, Number(e.currentTarget.value))} />
                  {:else if field.type !== "boolean"}<Input id={`appearance-${field.name}`} value={String(value(field))} placeholder={field.name === "intro_title" && site.publication?.intro_title == null ? site.site_name : undefined} oninput={e => set(field, e.currentTarget.value)} />{/if}
                </div>
              {/if}
            {/each}
          </div>
          {#if selectedGroup === "Navigation"}
            <div class="space-y-8">{#each [{ key: "navigation", label: "Primary navigation" }, { key: "footer_navigation", label: "Footer navigation" }, { key: "social_links", label: "Social links" }] as section}
              {@const group = section.key as LinkGroup}
              <div><h4 class="mb-3 text-sm font-medium">{section.label}</h4><div class="space-y-3">{#each site[group] ?? [] as item, index}
                <div class="link-editor-row"><Input aria-label={`${section.label} ${index + 1} label`} placeholder="Label" required bind:value={item.label} /><Input aria-label={`${section.label} ${index + 1} URL`} placeholder="/about or https://…" required bind:value={item.url} /><div class="flex justify-end"><Button variant="ghost" size="icon-sm" aria-label={`Move ${section.label} link ${index + 1} up`} disabled={index === 0} onclick={() => move(group, index, -1)}><ArrowUp class="size-4" /></Button><Button variant="ghost" size="icon-sm" aria-label={`Move ${section.label} link ${index + 1} down`} disabled={index === (site![group]?.length ?? 0) - 1} onclick={() => move(group, index, 1)}><ArrowDown class="size-4" /></Button><Button variant="ghost" size="icon-sm" aria-label={`Remove ${section.label} link ${index + 1}`} onclick={() => site![group] = (site![group] ?? []).filter((_, i) => i !== index)}><X class="size-4" /></Button></div></div>
              {:else}<p class="py-2 text-xs text-muted-foreground">No links.</p>{/each}</div><Button class="mt-3" variant="outline" size="sm" onclick={() => (site![group] ??= []).push({ label: "", url: "" })}><Plus class="size-4" />Add link</Button></div>
            {/each}</div>
          {:else if selectedGroup === "Blog setup"}
            <p class="mb-4 text-sm text-muted-foreground">Add author profiles, topics, featured images, and SEO fields to an existing blog. Existing content and custom fields are preserved.</p>
            {#if app.currentSpace?.capabilities?.manage_collections}<Button variant="outline" disabled={upgrading} onclick={upgrade}>{#if upgrading}<Loader2 class="size-4 animate-spin" />{/if}{upgrading ? "Updating…" : "Update blog fields"}</Button>{/if}
            <div class="mt-8 border-t pt-5"><h4 class="mb-2 text-sm font-semibold">Sample content</h4><p class="mb-4 text-sm text-muted-foreground">Five posts, two authors, two topics, and a page, including examples of article formatting.</p><div class="flex flex-wrap gap-2"><Button variant="outline" onclick={() => changePreviewSource(true)}>Preview sample content</Button>{#if canAddSamples}<Button variant="outline" onclick={openSampleDialog}>Add sample content</Button>{/if}</div>{#if samplesMessage}<p class="mt-3 text-sm" role="status">{samplesMessage}</p><Button class="mt-2" variant="ghost" size="sm" onclick={() => navigate(`/content/${site!.collections.posts}`)}>View posts</Button>{/if}</div>
          {/if}
        </section>
      </div>
    </fieldset>
    <div class="flex min-h-12 flex-wrap items-center justify-between gap-3 border-t py-3" aria-live="polite"><span class="text-xs text-muted-foreground">{dirty ? "Unsaved changes" : saved ? "Appearance saved" : ""}</span></div>
  </form>
{/if}
<AssetPicker open={!!pickerField} filter="image" onopenchange={open => { if (!open) pickerField = null; }} onselect={asset => { if (pickerField) set(pickerField, asset.url); pickerField = null; }} />
<Dialog.Root bind:open={previewOpen}><Dialog.Content class="flex h-[90dvh] w-[96vw] max-w-[1440px] flex-col gap-3 p-4 sm:max-w-[1440px]">
  <Dialog.Header><Dialog.Title>Appearance preview</Dialog.Title><Dialog.Description>{previewSamples ? "Sample content" : "Published content"} · Unsaved appearance. Submissions are disabled.</Dialog.Description></Dialog.Header>
  <div class="flex flex-wrap items-center justify-between gap-2"><div class="flex flex-wrap items-center gap-2"><Button size="sm" variant="ghost" disabled={previewHistory.length < 2 || previewLoading} onclick={previewBack}>Back</Button><Button size="sm" variant={previewWidth === "desktop" ? "secondary" : "ghost"} aria-pressed={previewWidth === "desktop"} onclick={() => previewWidth = "desktop"}>Desktop</Button><Button size="sm" variant={previewWidth === "mobile" ? "secondary" : "ghost"} aria-pressed={previewWidth === "mobile"} onclick={() => previewWidth = "mobile"}>Mobile</Button><label class="ml-2 flex items-center gap-2 text-xs"><input type="checkbox" checked={previewSamples} onchange={e => changePreviewSource(e.currentTarget.checked)} />Sample content</label></div><Button size="sm" variant="outline" disabled={previewLoading} onclick={preview}>{#if previewLoading}<Loader2 class="size-4 animate-spin" />{/if}{previewStale ? "Update preview" : "Reload preview"}</Button></div>
  <p class="truncate text-xs text-muted-foreground" title={previewPath} aria-live="polite">{previewPath}</p>
  {#if previewExternalURL}<p class="text-sm">This link opens outside the preview. <a class="underline" href={previewExternalURL} target="_blank" rel="noopener noreferrer">Open link ↗</a></p>{/if}
  {#if previewError}<div role="alert" class="flex items-center justify-between gap-3 text-sm text-destructive">{previewError}<Button variant="outline" size="sm" onclick={() => loadPreview(previewRequestedPath,true)}>Try again</Button></div>{/if}
  {#if previewLoading && !previewHTML}<div role="status" class="flex flex-1 items-center justify-center gap-2"><Loader2 class="size-4 animate-spin" />Loading preview…</div>{:else if previewHTML}<div bind:this={previewContainer} class="min-h-0 flex-1 overflow-hidden bg-muted" aria-busy={previewLoading}><div class="mx-auto h-full" style:width={`${previewTargetWidth * previewScale}px`}><iframe bind:this={previewFrame} title={`${previewWidth} appearance preview`} sandbox="allow-scripts" srcdoc={previewHTML} class="origin-top-left border-0 bg-white" style:width={`${previewTargetWidth}px`} style:height={`${previewBounds.height / previewScale}px`} style:transform={`scale(${previewScale})`}></iframe></div></div>{/if}
</Dialog.Content></Dialog.Root>

<Dialog.Root bind:open={sampleDialogOpen}><Dialog.Content><Dialog.Header><Dialog.Title>Add sample content</Dialog.Title><Dialog.Description>Adds missing blog fields and ten example entries. Existing entries and samples are preserved.</Dialog.Description></Dialog.Header><form onsubmit={addSamples}><Dialog.Body><fieldset disabled={addingSamples} class="min-w-0 space-y-4"><label class="grid gap-2 text-sm font-medium">Visibility<select class="appearance-select" bind:value={sampleStatus}><option value="draft">Drafts</option>{#if app.currentSpace?.capabilities?.publish_entries}<option value="published">Published</option>{/if}</select></label><p class="text-sm text-muted-foreground">{sampleStatus === "published" ? "New samples will be public immediately." : "New samples stay private until you publish them."}</p>{#if sampleError}<p role="alert" class="text-sm text-destructive">{sampleError}</p>{/if}</fieldset></Dialog.Body><Dialog.Footer><Button variant="outline" disabled={addingSamples} onclick={() => sampleDialogOpen=false}>Cancel</Button><Button type="submit" disabled={addingSamples}>{#if addingSamples}<Loader2 class="size-4 animate-spin" />{/if}{addingSamples ? "Adding…" : sampleStatus === "published" ? "Add published samples" : "Add drafts"}</Button></Dialog.Footer></form></Dialog.Content></Dialog.Root>

<style>
  .mobile-section-picker{display:none}.appearance-workspace{display:grid;grid-template-columns:160px minmax(0,1fr);gap:28px}.appearance-sections{display:flex;flex-direction:column;gap:2px;padding-block:16px}.appearance-sections button{padding:8px 10px;border-radius:5px;text-align:left;font-size:.8rem;color:var(--muted-foreground);min-height:36px}.appearance-sections button.active{background:var(--muted);color:var(--foreground);font-weight:600}.appearance-select{width:100%;min-height:36px;border:1px solid var(--input);border-radius:6px;background:var(--background);padding:7px 10px;font-size:.875rem}.appearance-select:focus-visible{outline:2px solid var(--ring);outline-offset:2px}.link-editor-row{display:grid;grid-template-columns:minmax(90px,.7fr) minmax(120px,1.3fr) auto;gap:8px;align-items:center}@media(max-width:767px){.mobile-section-picker{display:block;padding-top:16px}.appearance-sections{display:none!important}.appearance-workspace{grid-template-columns:1fr;gap:0}.appearance-sections{flex-direction:row;flex-wrap:wrap;gap:4px;padding-block:12px;border-bottom:1px solid var(--border)}.link-editor-row{grid-template-columns:minmax(0,1fr) auto}.link-editor-row>:nth-child(2){grid-column:1;grid-row:2}.link-editor-row>:last-child{grid-column:2;grid-row:1 / span 2}}
</style>
