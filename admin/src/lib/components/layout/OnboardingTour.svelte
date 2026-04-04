<script lang="ts">
  import { app } from "$lib/stores/app.svelte";
  import { navigate } from "$lib/router";
  import { Button } from "$lib/components/ui/button";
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

  interface TourStep {
    title: string;
    description: string;
    icon: typeof Sparkles;
    action: string | null;
    actionLabel: string;
    selector: string | null;
    position: "top" | "bottom" | "left" | "right";
  }

  const steps: TourStep[] = [
    {
      title: "Welcome to Dhi!",
      description:
        "Let's take a quick tour of your admin panel. You can dismiss this at any time.",
      icon: Sparkles,
      action: null,
      actionLabel: "",
      selector: null,
      position: "bottom",
    },
    {
      title: "Collections",
      description:
        "Collections define your content types. Each collection has its own schema — like a database table you design visually.",
      icon: FileText,
      action: "/settings/collections",
      actionLabel: "View collections",
      selector: "[data-tour='collections']",
      position: "right",
    },
    {
      title: "Create content",
      description:
        "Click any collection in the sidebar to view its entries. Hit the + button to create new content.",
      icon: Plus,
      action: null,
      actionLabel: "",
      selector: "[data-tour='sidebar-collections']",
      position: "right",
    },
    {
      title: "Media library",
      description:
        "Upload and manage images, documents, and files. You can drag & drop files or use the asset picker in the editor.",
      icon: Image,
      action: "/media",
      actionLabel: "Open media",
      selector: "[data-tour='media']",
      position: "right",
    },
    {
      title: "Settings",
      description:
        "Customize your site name, appearance, navigation, domains, and more from the Settings page.",
      icon: Settings,
      action: "/settings",
      actionLabel: "Open settings",
      selector: "[data-tour='settings']",
      position: "right",
    },
  ];

  let isVisible = $derived(!dismissed && app.currentSpace !== null);

  let StepIcon = $derived(steps[currentStep].icon);
  let currentSelector = $derived(steps[currentStep].selector);

  // Highlight the target element
  $effect(() => {
    if (!isVisible) return;
    const sel = currentSelector;
    // Remove previous highlights
    document.querySelectorAll("[data-tour-highlight]").forEach((el) => {
      el.removeAttribute("data-tour-highlight");
      (el as HTMLElement).style.removeProperty("position");
      (el as HTMLElement).style.removeProperty("z-index");
      (el as HTMLElement).style.removeProperty("box-shadow");
    });
    if (sel) {
      const el = document.querySelector(sel);
      if (el) {
        el.setAttribute("data-tour-highlight", "true");
        const htmlEl = el as HTMLElement;
        htmlEl.style.position = "relative";
        htmlEl.style.zIndex = "50";
        htmlEl.style.boxShadow = "0 0 0 4px hsl(var(--primary) / 0.3), 0 0 20px hsl(var(--primary) / 0.1)";
        htmlEl.style.borderRadius = "8px";
      }
    }
    return () => {
      document.querySelectorAll("[data-tour-highlight]").forEach((el) => {
        el.removeAttribute("data-tour-highlight");
        (el as HTMLElement).style.removeProperty("position");
        (el as HTMLElement).style.removeProperty("z-index");
        (el as HTMLElement).style.removeProperty("box-shadow");
        (el as HTMLElement).style.removeProperty("border-radius");
      });
    };
  });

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
  <!-- Floating tour card -->
  <div class="fixed bottom-6 right-6 z-50 w-80">
    <div class="rounded-xl border bg-background shadow-xl">
      <div class="p-4">
        <div class="flex items-start justify-between">
          <div class="flex items-start gap-3">
            <div
              class="flex size-9 shrink-0 items-center justify-center rounded-lg bg-primary/10"
            >
              <StepIcon class="size-4 text-primary" />
            </div>
            <div class="min-w-0">
              <div class="flex items-center gap-2">
                <h3 class="text-sm font-semibold">{steps[currentStep].title}</h3>
                <span class="text-[10px] text-muted-foreground">
                  {currentStep + 1}/{steps.length}
                </span>
              </div>
              <p class="mt-1 text-xs text-muted-foreground leading-relaxed">
                {steps[currentStep].description}
              </p>
            </div>
          </div>
          <Button
            variant="ghost"
            size="sm"
            class="size-7 shrink-0 p-0"
            onclick={dismiss}
          >
            <X class="size-3.5" />
          </Button>
        </div>
        <div class="mt-3 flex items-center gap-2">
          {#if steps[currentStep].action}
            <Button
              size="sm"
              variant="outline"
              class="h-7 text-xs"
              onclick={() => goToAction(steps[currentStep].action!)}
            >
              {steps[currentStep].actionLabel}
              <ArrowRight class="ml-1 size-3" />
            </Button>
          {/if}
          <Button size="sm" class="h-7 text-xs" onclick={next}>
            {#if currentStep === steps.length - 1}
              <CheckCircle class="mr-1 size-3" />
              Got it!
            {:else}
              Next
              <ArrowRight class="ml-1 size-3" />
            {/if}
          </Button>
        </div>
      </div>
      <!-- Progress bar -->
      <div class="flex gap-1 px-4 pb-3">
        {#each steps as _, i}
          <button
            type="button"
            class="h-1 flex-1 rounded-full transition-colors {i === currentStep ? 'bg-primary' : i < currentStep ? 'bg-primary/40' : 'bg-muted'}"
            onclick={() => (currentStep = i)}
            aria-label="Go to step {i + 1}"
          ></button>
        {/each}
      </div>
    </div>
  </div>
{/if}
