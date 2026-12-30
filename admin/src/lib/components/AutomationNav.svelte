<script lang="ts">
 import { adminPath } from "$lib/router";
  import { app } from "$lib/stores/app.svelte";
  import { navigate } from "$lib/router";
  let { current }: { current: string } = $props();
  const links = [
    { label: "Overview", path: "/automation", capability: "" },
    { label: "Webhooks", path: "/automation/webhooks", capability: "manage_automation" },
    { label: "Flows", path: "/automation/flows", capability: "manage_automation" },
    { label: "Audit log", path: "/automation/audit-log", capability: "view_audit_logs" },
  ];
</script>

<nav aria-label="Automation" class="flex flex-wrap gap-x-4 gap-y-2 border-b">
  {#each links as link}
    {#if !link.capability || app.currentSpace?.capabilities?.[link.capability as "manage_automation" | "view_audit_logs"]}
      <a
        href={adminPath(link.path)}
        aria-current={current === link.path ? "page" : undefined}
        class="border-b-2 px-1 pb-2 text-sm font-medium transition-colors {current === link.path
          ? 'border-primary text-foreground'
          : 'border-transparent text-muted-foreground hover:text-foreground'}"
        onclick={(event) => {
          if (!event.ctrlKey && !event.metaKey && !event.shiftKey && event.button === 0) {
            event.preventDefault();
            navigate(link.path);
          }
        }}
      >
        {link.label}
      </a>
    {/if}
  {/each}
</nav>
