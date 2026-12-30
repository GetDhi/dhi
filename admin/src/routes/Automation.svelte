<script lang="ts">
 import { adminPath } from "$lib/router";
  import { app } from "$lib/stores/app.svelte";
  import { navigate } from "$lib/router";
  import AutomationNav from "$lib/components/AutomationNav.svelte";
  import { Webhook, Zap, ClipboardList, ChevronRight } from "@lucide/svelte";
  const sections = [
    {
      title: "Webhooks",
      description: "Send space events to an HTTP endpoint.",
      icon: Webhook,
      path: "/automation/webhooks",
      capability: "manage_automation" as const,
    },
    {
      title: "Flows",
      description: "Run actions on an event or schedule.",
      icon: Zap,
      path: "/automation/flows",
      capability: "manage_automation" as const,
    },
    {
      title: "Audit log",
      description: "Review recorded activity in this space.",
      icon: ClipboardList,
      path: "/automation/audit-log",
      capability: "view_audit_logs" as const,
    },
  ];
  let visibleSections = $derived(
    sections.filter((section) => app.currentSpace?.capabilities?.[section.capability]),
  );
</script>

<div class="min-w-0 space-y-4">
  <h1 class="text-2xl font-semibold tracking-tight">Automation</h1>
  <AutomationNav current="/automation" />
  <div class="divide-y rounded-lg border">
    {#each visibleSections as section}
      <a
        href={adminPath(section.path)}
        class="flex items-center gap-3 p-4 transition-colors hover:bg-muted/50"
        onclick={(event) => {
          if (!event.ctrlKey && !event.metaKey && !event.shiftKey && event.button === 0) {
            event.preventDefault();
            navigate(section.path);
          }
        }}
      >
        <section.icon class="size-5 shrink-0 text-muted-foreground" />
        <div class="min-w-0 flex-1">
          <h2 class="text-sm font-medium">{section.title}</h2>
          <p class="mt-0.5 text-sm text-muted-foreground">{section.description}</p>
        </div>
        <ChevronRight class="size-4 shrink-0 text-muted-foreground" />
      </a>
    {:else}
      <p class="p-6 text-sm text-muted-foreground">
        You don’t have access to automation or audit logs.
      </p>
    {/each}
  </div>
</div>
