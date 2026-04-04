<script lang="ts">
  import { app } from "$lib/stores/app.svelte";
  import { navigate } from "$lib/router";
  import { Button } from "$lib/components/ui/button";
  import * as Card from "$lib/components/ui/card";
  import {
    X,
    ArrowRight,
    FileText,
    Plus,
    Image,
    Settings,
    Sparkles,
    CheckCircle,
  } from "@lucide/svelte";

  const STORAGE_KEY = "dhi:tour-dismissed";

  let dismissed = $state(localStorage.getItem(STORAGE_KEY) === "true");
  let currentStep = $state(0);

  const steps = [
    {
      title: "Welcome to Dhi!",
      description:
        "Let's take a quick look at the key areas of your admin panel.",
      icon: Sparkles,
      action: null as string | null,
      actionLabel: "",
    },
    {
      title: "Collections",
      description:
        "Collections define your content types. Each collection has its own schema — like a database table you design visually.",
      icon: FileText,
      action: "/settings/collections",
      actionLabel: "View collections",
    },
    {
      title: "Create content",
      description:
        "Click any collection in the sidebar to view its entries. Hit the + button to create new content.",
      icon: Plus,
      action: null,
      actionLabel: "",
    },
    {
      title: "Media library",
      description:
        "Upload and manage images, documents, and files. You can drag & drop files or use the asset picker in the editor.",
      icon: Image,
      action: "/media",
      actionLabel: "Open media",
    },
    {
      title: "Settings",
      description:
        "Customize your site name, appearance, navigation, domains, and more from the Settings page.",
      icon: Settings,
      action: "/settings",
      actionLabel: "Open settings",
    },
  ];

  let isVisible = $derived(
    !dismissed && app.currentSpace !== null,
  );

  let StepIcon = $derived(steps[currentStep].icon);

  function dismiss() {
    dismissed = true;
    localStorage.setItem(STORAGE_KEY, "true");
  }

  function next() {
    if (currentStep < steps.length - 1) {
      currentStep++;
    } else {
      dismiss();
    }
  }

  function goToAction(path: string) {
    navigate(path);
    next();
  }
</script>

{#if isVisible}
  <div class="mb-6">
    <Card.Root class="border-primary/20 bg-primary/5">
      <Card.Content class="pt-6">
        <div class="flex items-start justify-between">
          <div class="flex items-start gap-4">
            <div
              class="flex size-10 shrink-0 items-center justify-center rounded-lg bg-primary/10"
            >
              <StepIcon class="size-5 text-primary" />
            </div>
            <div>
              <div class="flex items-center gap-2">
                <h3 class="font-semibold">{steps[currentStep].title}</h3>
                <span class="text-xs text-muted-foreground">
                  {currentStep + 1} / {steps.length}
                </span>
              </div>
              <p class="mt-1 text-sm text-muted-foreground">
                {steps[currentStep].description}
              </p>
              <div class="mt-3 flex items-center gap-2">
                {#if steps[currentStep].action}
                  <Button
                    size="sm"
                    variant="outline"
                    onclick={() =>
                      goToAction(steps[currentStep].action!)}
                  >
                    {steps[currentStep].actionLabel}
                    <ArrowRight class="ml-1.5 size-3" />
                  </Button>
                {/if}
                <Button size="sm" onclick={next}>
                  {#if currentStep === steps.length - 1}
                    <CheckCircle class="mr-1.5 size-3" />
                    Got it!
                  {:else}
                    Next
                    <ArrowRight class="ml-1.5 size-3" />
                  {/if}
                </Button>
              </div>
            </div>
          </div>
          <Button
            variant="ghost"
            size="sm"
            class="size-8 shrink-0 p-0"
            onclick={dismiss}
          >
            <X class="size-4" />
          </Button>
        </div>

        <!-- Progress dots -->
        <div class="mt-4 flex justify-center gap-1.5">
          {#each steps as _, i}
            <button
              type="button"
              class="size-2 rounded-full transition-colors {i === currentStep ? 'bg-primary' : i < currentStep ? 'bg-primary/40' : 'bg-muted-foreground/20'}"
              onclick={() => (currentStep = i)}
              aria-label="Go to step {i + 1}"
            ></button>
          {/each}
        </div>
      </Card.Content>
    </Card.Root>
  </div>
{/if}
