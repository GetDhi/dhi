<script lang="ts">
  import { app } from "$lib/stores/app.svelte";
  import { toast } from "$lib/stores/toast.svelte";
  import { navigate } from "$lib/router";
  import { automationApi } from "$lib/api/automation";
  import { Button } from "$lib/components/ui/button";
  import { Badge } from "$lib/components/ui/badge";
  import * as Card from "$lib/components/ui/card";
  import {
    Loader2,
    Webhook,
    Zap,
    ClipboardList,
    ChevronRight,
  } from "@lucide/svelte";

  let webhookCount = $state(0);
  let flowCount = $state(0);
  let auditCount = $state(0);
  let loading = $state(true);

  $effect(() => {
    if (app.currentSpace) loadCounts();
  });

  async function loadCounts() {
    loading = true;
    try {
      const [wh, fl, al] = await Promise.all([
        automationApi.listWebhooks(app.currentSpace!.slug),
        automationApi.listFlows(app.currentSpace!.slug),
        automationApi.listAuditLogs(app.currentSpace!.slug),
      ]);
      webhookCount = wh.webhooks?.length ?? 0;
      flowCount = fl.flows?.length ?? 0;
      auditCount = al.logs?.length ?? 0;
    } catch {
      // Individual pages handle their own errors
    } finally {
      loading = false;
    }
  }

  const sections = [
    {
      title: "Webhooks",
      description:
        "Send HTTP notifications when events occur in your space",
      icon: Webhook,
      path: "/automation/webhooks",
      countKey: "webhooks" as const,
    },
    {
      title: "Flows",
      description:
        "Automate multi-step workflows with triggers and actions",
      icon: Zap,
      path: "/automation/flows",
      countKey: "flows" as const,
    },
    {
      title: "Audit Log",
      description:
        "Track who did what and when across your entire space",
      icon: ClipboardList,
      path: "/automation/audit-log",
      countKey: "audit" as const,
    },
  ];

  function getCount(key: string): number {
    switch (key) {
      case "webhooks":
        return webhookCount;
      case "flows":
        return flowCount;
      case "audit":
        return auditCount;
      default:
        return 0;
    }
  }
</script>

<div class="space-y-6">
  <div>
    <h1 class="text-2xl font-semibold tracking-tight">Automation</h1>
    <p class="text-sm text-muted-foreground">
      Webhooks, workflows, and activity tracking
    </p>
  </div>

  {#if loading}
    <div class="flex items-center justify-center py-16">
      <Loader2 class="size-6 animate-spin text-muted-foreground" />
    </div>
  {:else}
    <div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
      {#each sections as section}
        <Card.Root
          class="cursor-pointer transition-colors hover:bg-muted/50"
          onclick={() => navigate(section.path)}
        >
          <Card.Content class="pt-6">
            <div class="flex items-start justify-between">
              <div
                class="flex size-12 items-center justify-center rounded-lg bg-primary/10"
              >
                <section.icon class="size-6 text-primary" />
              </div>
              <ChevronRight class="size-5 text-muted-foreground" />
            </div>
            <div class="mt-4">
              <div class="flex items-center gap-2">
                <h3 class="font-semibold">{section.title}</h3>
                {#if getCount(section.countKey) > 0}
                  <Badge variant="secondary" class="text-[10px]">
                    {getCount(section.countKey)}
                  </Badge>
                {/if}
              </div>
              <p class="mt-1 text-sm text-muted-foreground">
                {section.description}
              </p>
            </div>
          </Card.Content>
        </Card.Root>
      {/each}
    </div>
  {/if}
</div>
