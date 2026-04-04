<script lang="ts">
  import { app } from "$lib/stores/app.svelte";
  import { toast } from "$lib/stores/toast.svelte";
  import { navigate } from "$lib/router";
  import { spacesApi, type Template } from "$lib/api/spaces";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  import * as Card from "$lib/components/ui/card";
  import { Badge } from "$lib/components/ui/badge";
  import { Separator } from "$lib/components/ui/separator";
  import {
    Loader2,
    ArrowLeft,
    ArrowRight,
    Check,
    FileText,
    Link,
    Newspaper,
    ShoppingBag,
    BookOpen,
    Globe,
    Sparkles,
    Rocket,
  } from "@lucide/svelte";

  // Wizard steps
  let step = $state(1);
  const TOTAL_STEPS = 3;

  // Step 1: Template selection
  let templates = $state<Template[]>([]);
  let templatesLoading = $state(true);
  let selectedTemplate = $state("");

  // Step 2: Name & Slug
  let spaceName = $state("");
  let spaceSlug = $state("");
  let slugEdited = $state(false);

  // Step 3: Creating
  let creating = $state(false);
  let created = $state(false);

  // Template icon mapping
  const TEMPLATE_ICONS: Record<string, typeof FileText> = {
    blog: Newspaper,
    links: Link,
    docs: BookOpen,
    store: ShoppingBag,
    blank: Globe,
  };

  // Category labels for visual grouping
  const TEMPLATE_CATEGORIES: Record<string, string> = {
    blog: "Publishing",
    links: "Portfolio",
    docs: "Documentation",
    store: "Commerce",
    blank: "Starter",
  };

  $effect(() => {
    loadTemplates();
  });

  async function loadTemplates() {
    templatesLoading = true;
    try {
      const res = await spacesApi.getTemplates();
      templates = res.templates ?? [];
    } catch {
      toast.error("Failed to load templates");
    } finally {
      templatesLoading = false;
    }
  }

  function autoSlug(name: string): string {
    return name
      .toLowerCase()
      .replace(/[^a-z0-9]+/g, "-")
      .replace(/^-|-$/g, "");
  }

  function handleNameInput(e: Event) {
    spaceName = (e.target as HTMLInputElement).value;
    if (!slugEdited) {
      spaceSlug = autoSlug(spaceName);
    }
  }

  function handleSlugInput(e: Event) {
    spaceSlug = (e.target as HTMLInputElement).value;
    slugEdited = true;
  }

  function canProceed(): boolean {
    switch (step) {
      case 1:
        return selectedTemplate !== "";
      case 2:
        return spaceName.trim().length > 0 && spaceSlug.trim().length > 0;
      default:
        return true;
    }
  }

  function nextStep() {
    if (step < TOTAL_STEPS && canProceed()) {
      step++;
      if (step === 3) {
        handleCreate();
      }
    }
  }

  function prevStep() {
    if (step > 1) step--;
  }

  async function handleCreate() {
    creating = true;
    try {
      await spacesApi.create({
        name: spaceName,
        slug: spaceSlug,
        template: selectedTemplate === "blank" ? undefined : selectedTemplate,
      });
      created = true;
      toast.success("Space created!");
      await app.loadSpaces();
      // Switch to the new space
      const newSpace = app.spaces.find((s) => s.slug === spaceSlug);
      if (newSpace) {
        await app.switchSpace(newSpace);
      }
    } catch (err) {
      toast.error(
        err instanceof Error ? err.message : "Failed to create space",
      );
      step = 2; // Go back to edit
    } finally {
      creating = false;
    }
  }

  function getTemplateIcon(key: string) {
    return TEMPLATE_ICONS[key] ?? FileText;
  }
</script>

<div class="mx-auto max-w-2xl space-y-6">
  <!-- Header -->
  <div class="flex items-center gap-4">
    <Button variant="ghost" size="sm" onclick={() => navigate("/")}>
      <ArrowLeft class="size-4" />
    </Button>
    <div class="flex-1">
      <h1 class="text-2xl font-semibold tracking-tight">Create a new space</h1>
      <p class="text-sm text-muted-foreground">
        {#if step === 1}
          Choose a template to get started
        {:else if step === 2}
          Name your space
        {:else if created}
          Your space is ready!
        {:else}
          Setting things up...
        {/if}
      </p>
    </div>
  </div>

  <!-- Progress bar -->
  <div class="flex items-center gap-2">
    {#each Array(TOTAL_STEPS) as _, i}
      <div
        class="h-1.5 flex-1 rounded-full transition-colors {i < step ? 'bg-primary' : 'bg-muted'}"
      ></div>
    {/each}
  </div>

  <!-- Step 1: Template browser -->
  {#if step === 1}
    {#if templatesLoading}
      <div class="flex items-center justify-center py-16">
        <Loader2 class="size-6 animate-spin text-muted-foreground" />
      </div>
    {:else}
      <div class="grid gap-3 sm:grid-cols-2">
        <!-- Blank template (always first) -->
        <button
          type="button"
          class="rounded-lg border-2 p-5 text-left transition-colors hover:bg-muted/50 {selectedTemplate === 'blank' ? 'border-primary bg-primary/5' : 'border-transparent bg-muted/30'}"
          onclick={() => (selectedTemplate = "blank")}
        >
          <div class="flex items-start justify-between">
            <div class="flex size-10 items-center justify-center rounded-lg bg-muted">
              <Globe class="size-5 text-muted-foreground" />
            </div>
            {#if selectedTemplate === "blank"}
              <Check class="size-4 text-primary" />
            {/if}
          </div>
          <h3 class="mt-3 font-semibold">Blank</h3>
          <p class="mt-1 text-sm text-muted-foreground">
            Start from scratch with an empty space. Add collections as you go.
          </p>
          <Badge variant="outline" class="mt-2 text-[10px]">Starter</Badge>
        </button>

        <!-- Backend templates -->
        {#each templates as template}
          {@const Icon = getTemplateIcon(template.key)}
          <button
            type="button"
            class="rounded-lg border-2 p-5 text-left transition-colors hover:bg-muted/50 {selectedTemplate === template.key ? 'border-primary bg-primary/5' : 'border-transparent bg-muted/30'}"
            onclick={() => (selectedTemplate = template.key)}
          >
            <div class="flex items-start justify-between">
              <div class="flex size-10 items-center justify-center rounded-lg bg-primary/10">
                <Icon class="size-5 text-primary" />
              </div>
              {#if selectedTemplate === template.key}
                <Check class="size-4 text-primary" />
              {/if}
            </div>
            <h3 class="mt-3 font-semibold">{template.label}</h3>
            <p class="mt-1 text-sm text-muted-foreground">
              {template.description}
            </p>
            <Badge variant="outline" class="mt-2 text-[10px]">
              {TEMPLATE_CATEGORIES[template.key] ?? "Template"}
            </Badge>
          </button>
        {/each}
      </div>

      <div class="flex justify-end">
        <Button onclick={nextStep} disabled={!canProceed()}>
          Next
          <ArrowRight class="ml-2 size-4" />
        </Button>
      </div>
    {/if}

  <!-- Step 2: Name & Slug -->
  {:else if step === 2}
    <Card.Root>
      <Card.Content class="space-y-4 pt-6">
        <div class="space-y-2">
          <label for="space-name" class="text-sm font-medium">
            Space name
          </label>
          <Input
            id="space-name"
            placeholder="My Awesome Project"
            value={spaceName}
            oninput={handleNameInput}
            autofocus
          />
        </div>
        <div class="space-y-2">
          <label for="space-slug" class="text-sm font-medium">
            URL slug
          </label>
          <Input
            id="space-slug"
            placeholder="my-awesome-project"
            value={spaceSlug}
            oninput={handleSlugInput}
            class="font-mono"
          />
          <p class="text-xs text-muted-foreground">
            Used in URLs and API calls. Lowercase letters, numbers, and hyphens
            only.
          </p>
        </div>

        {#if selectedTemplate !== "blank"}
          <div class="rounded-lg bg-muted/50 p-3">
            <p class="text-xs text-muted-foreground">
              Using the
              <span class="font-medium text-foreground">
                {templates.find((t) => t.key === selectedTemplate)?.label ??
                  selectedTemplate}
              </span>
              template — collections and sample content will be created for you.
            </p>
          </div>
        {/if}
      </Card.Content>
    </Card.Root>

    <div class="flex justify-between">
      <Button variant="outline" onclick={prevStep}>
        <ArrowLeft class="mr-2 size-4" />
        Back
      </Button>
      <Button onclick={nextStep} disabled={!canProceed()}>
        Create space
        <Rocket class="ml-2 size-4" />
      </Button>
    </div>

  <!-- Step 3: Creating / Done -->
  {:else if step === 3}
    <Card.Root>
      <Card.Content
        class="flex flex-col items-center justify-center py-16"
      >
        {#if creating}
          <Loader2 class="mb-4 size-10 animate-spin text-primary" />
          <h2 class="text-lg font-semibold">Creating your space...</h2>
          <p class="mt-1 text-sm text-muted-foreground">
            Setting up collections and content
          </p>
        {:else if created}
          <div
            class="mb-4 flex size-16 items-center justify-center rounded-full bg-green-500/10"
          >
            <Check class="size-8 text-green-600" />
          </div>
          <h2 class="text-lg font-semibold">Space created!</h2>
          <p class="mt-1 text-sm text-muted-foreground">
            <span class="font-medium">{spaceName}</span> is ready to use.
          </p>
          <div class="mt-6 flex gap-3">
            <Button variant="outline" onclick={() => navigate("/settings/collections")}>
              <Sparkles class="mr-2 size-4" />
              Manage collections
            </Button>
            <Button onclick={() => navigate("/")}>
              Go to dashboard
              <ArrowRight class="ml-2 size-4" />
            </Button>
          </div>
        {/if}
      </Card.Content>
    </Card.Root>
  {/if}
</div>
