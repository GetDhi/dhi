<script lang="ts">
  import { app } from "$lib/stores/app.svelte";
  import { toast } from "$lib/stores/toast.svelte";
  import { navigate } from "$lib/router";
  import {
    automationApi,
    FLOW_TRIGGER_TYPES,
    FLOW_ACTION_TYPES,
    WEBHOOK_EVENTS,
    type Flow,
    type FlowStep,
    type FlowRun,
  } from "$lib/api/automation";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  import { Badge } from "$lib/components/ui/badge";
  import { Switch } from "$lib/components/ui/switch";
  import { Separator } from "$lib/components/ui/separator";
  import * as Card from "$lib/components/ui/card";
  import * as Dialog from "$lib/components/ui/dialog";
  import * as Select from "$lib/components/ui/select";
  import * as Table from "$lib/components/ui/table";
  import {
    Loader2,
    Plus,
    Zap,
    Play,
    Clock,
    ArrowLeft,
    CheckCircle,
    XCircle,
    Trash2,
    GripVertical,
  } from "@lucide/svelte";

  let flows = $state<Flow[]>([]);
  let loading = $state(true);

  // Create dialog
  let showCreate = $state(false);
  let flowName = $state("");
  let triggerType = $state("event");
  let triggerEvent = $state("");
  let triggerCron = $state("");
  let flowEnabled = $state(true);
  let steps = $state<FlowStep[]>([]);
  let creating = $state(false);

  // Runs
  let runsTarget = $state<Flow | null>(null);
  let showRuns = $state(false);
  let runs = $state<FlowRun[]>([]);
  let runsLoading = $state(false);

  $effect(() => {
    if (app.currentSpace) loadFlows();
  });

  async function loadFlows() {
    loading = true;
    try {
      const res = await automationApi.listFlows(app.currentSpace!.slug);
      flows = res.flows ?? [];
    } catch {
      toast.error("Failed to load flows");
    } finally {
      loading = false;
    }
  }

  function openCreate() {
    flowName = "";
    triggerType = "event";
    triggerEvent = "";
    triggerCron = "";
    flowEnabled = true;
    steps = [];
    showCreate = true;
  }

  function addStep() {
    steps = [
      ...steps,
      { type: "webhook", label: "", config: {} },
    ];
  }

  function removeStep(index: number) {
    steps = steps.filter((_, i) => i !== index);
  }

  function updateStepType(index: number, type: string) {
    const action = FLOW_ACTION_TYPES.find((a) => a.value === type);
    steps = steps.map((s, i) =>
      i === index
        ? { ...s, type, label: action?.label ?? type }
        : s,
    );
  }

  function updateStepConfig(index: number, key: string, value: string) {
    steps = steps.map((s, i) =>
      i === index
        ? { ...s, config: { ...s.config, [key]: value } }
        : s,
    );
  }

  async function handleCreate() {
    if (!app.currentSpace || !flowName) return;
    creating = true;
    try {
      const triggerConfig: Record<string, unknown> = {};
      if (triggerType === "event" && triggerEvent) {
        triggerConfig.event = triggerEvent;
      } else if (triggerType === "schedule" && triggerCron) {
        triggerConfig.cron = triggerCron;
      }
      await automationApi.createFlow(app.currentSpace.slug, {
        name: flowName,
        trigger_type: triggerType,
        trigger_config: triggerConfig,
        steps: steps.map((s) => ({
          ...s,
          label: s.label || FLOW_ACTION_TYPES.find((a) => a.value === s.type)?.label || s.type,
        })),
        enabled: flowEnabled,
      });
      toast.success("Flow created");
      showCreate = false;
      await loadFlows();
    } catch (err) {
      toast.error(
        err instanceof Error ? err.message : "Failed to create flow",
      );
    } finally {
      creating = false;
    }
  }

  async function openRuns(flow: Flow) {
    runsTarget = flow;
    showRuns = true;
    runsLoading = true;
    try {
      const res = await automationApi.listFlowRuns(
        app.currentSpace!.slug,
        flow.id,
      );
      runs = res.runs ?? [];
    } catch {
      toast.error("Failed to load runs");
    } finally {
      runsLoading = false;
    }
  }

  function formatDate(dateStr: string): string {
    return new Date(dateStr).toLocaleDateString(undefined, {
      month: "short",
      day: "numeric",
      hour: "2-digit",
      minute: "2-digit",
    });
  }

  function runDuration(run: FlowRun): string {
    if (!run.completed_at) return "running";
    const ms =
      new Date(run.completed_at).getTime() -
      new Date(run.started_at).getTime();
    return ms < 1000 ? `${ms}ms` : `${(ms / 1000).toFixed(1)}s`;
  }

  function triggerLabel(type: string): string {
    return (
      FLOW_TRIGGER_TYPES.find((t) => t.value === type)?.label ?? type
    );
  }
</script>

<div class="space-y-6">
  <div class="flex items-center gap-4">
    <Button variant="ghost" size="sm" onclick={() => navigate("/automation")}>
      <ArrowLeft class="size-4" />
    </Button>
    <div class="flex-1">
      <h1 class="text-2xl font-semibold tracking-tight">Flows</h1>
      <p class="text-sm text-muted-foreground">
        Automate actions with trigger-based workflows
      </p>
    </div>
    <Button onclick={openCreate}>
      <Plus class="mr-2 size-4" />
      New flow
    </Button>
  </div>

  {#if loading}
    <div class="flex items-center justify-center py-16">
      <Loader2 class="size-6 animate-spin text-muted-foreground" />
    </div>
  {:else if flows.length === 0}
    <Card.Root>
      <Card.Content class="flex flex-col items-center justify-center py-16">
        <Zap class="mb-4 size-12 text-muted-foreground/50" />
        <h2 class="mb-1 text-lg font-semibold">No flows</h2>
        <p class="mb-6 text-sm text-muted-foreground">
          Create automated workflows triggered by events or schedules.
        </p>
        <Button onclick={openCreate}>
          <Plus class="mr-2 size-4" />
          Create first flow
        </Button>
      </Card.Content>
    </Card.Root>
  {:else}
    <div class="space-y-3">
      {#each flows as flow (flow.id)}
        <Card.Root>
          <Card.Content class="pt-6">
            <div class="flex items-start justify-between">
              <div class="flex items-start gap-3">
                <div
                  class="flex size-10 items-center justify-center rounded-lg {flow.enabled ? 'bg-primary/10' : 'bg-muted'}"
                >
                  <Zap
                    class="size-5 {flow.enabled ? 'text-primary' : 'text-muted-foreground'}"
                  />
                </div>
                <div>
                  <div class="flex items-center gap-2">
                    <p class="font-semibold">{flow.name}</p>
                    {#if flow.enabled}
                      <Badge variant="default" class="text-[10px]">
                        Active
                      </Badge>
                    {:else}
                      <Badge variant="secondary" class="text-[10px]">
                        Disabled
                      </Badge>
                    {/if}
                  </div>
                  <div class="mt-1 flex items-center gap-3 text-xs text-muted-foreground">
                    <Badge variant="outline" class="text-[10px]">
                      {triggerLabel(flow.trigger_type)}
                    </Badge>
                    <span>{flow.steps.length} step{flow.steps.length !== 1 ? "s" : ""}</span>
                    <span>·</span>
                    <span>{flow.run_count} run{flow.run_count !== 1 ? "s" : ""}</span>
                    {#if flow.last_run}
                      <span>·</span>
                      <span class="flex items-center gap-1">
                        <Clock class="size-3" />
                        Last: {formatDate(flow.last_run)}
                      </span>
                    {/if}
                  </div>
                  {#if flow.steps.length > 0}
                    <div class="mt-2 flex items-center gap-1">
                      {#each flow.steps as step, i}
                        {#if i > 0}
                          <span class="text-xs text-muted-foreground">→</span>
                        {/if}
                        <Badge variant="outline" class="text-[10px]">
                          {step.label || step.type}
                        </Badge>
                      {/each}
                    </div>
                  {/if}
                </div>
              </div>
              <Button
                variant="outline"
                size="sm"
                onclick={() => openRuns(flow)}
              >
                <Play class="mr-1.5 size-3" />
                Runs
              </Button>
            </div>
          </Card.Content>
        </Card.Root>
      {/each}
    </div>
  {/if}
</div>

<!-- Create flow dialog -->
<Dialog.Root bind:open={showCreate}>
  <Dialog.Content class="max-h-[85vh] overflow-y-auto sm:max-w-xl">
    <Dialog.Header>
      <Dialog.Title>Create flow</Dialog.Title>
      <Dialog.Description>
        Define a trigger and action steps for this workflow
      </Dialog.Description>
    </Dialog.Header>
    <form
      onsubmit={(e) => {
        e.preventDefault();
        handleCreate();
      }}
      class="space-y-4"
    >
      <div class="space-y-2">
        <label for="flow-name" class="text-sm font-medium">Name</label>
        <Input
          id="flow-name"
          placeholder="e.g. Notify on publish"
          bind:value={flowName}
          required
        />
      </div>

      <Separator />

      <!-- Trigger -->
      <div class="space-y-3">
        <p class="text-sm font-medium">Trigger</p>
        <Select.Root
          type="single"
          value={triggerType}
          onValueChange={(v) => {
            if (v) triggerType = v;
          }}
        >
          <Select.Trigger class="w-full">
            {FLOW_TRIGGER_TYPES.find((t) => t.value === triggerType)?.label ??
              "Select trigger"}
          </Select.Trigger>
          <Select.Content>
            {#each FLOW_TRIGGER_TYPES as trigger}
              <Select.Item value={trigger.value}>
                <div>
                  <p>{trigger.label}</p>
                  <p class="text-xs text-muted-foreground">
                    {trigger.description}
                  </p>
                </div>
              </Select.Item>
            {/each}
          </Select.Content>
        </Select.Root>

        {#if triggerType === "event"}
          <Select.Root
            type="single"
            value={triggerEvent}
            onValueChange={(v) => {
              if (v) triggerEvent = v;
            }}
          >
            <Select.Trigger class="w-full">
              {triggerEvent || "Select event"}
            </Select.Trigger>
            <Select.Content>
              {#each WEBHOOK_EVENTS as event}
                <Select.Item value={event}>
                  <span class="font-mono text-xs">{event}</span>
                </Select.Item>
              {/each}
            </Select.Content>
          </Select.Root>
        {:else if triggerType === "schedule"}
          <div class="space-y-2">
            <label for="flow-cron" class="text-sm font-medium"
              >Cron expression</label
            >
            <Input
              id="flow-cron"
              placeholder="0 9 * * *"
              bind:value={triggerCron}
              class="font-mono"
            />
            <p class="text-xs text-muted-foreground">
              Standard 5-field cron (minute hour day month weekday)
            </p>
          </div>
        {/if}
      </div>

      <Separator />

      <!-- Steps -->
      <div class="space-y-3">
        <div class="flex items-center justify-between">
          <p class="text-sm font-medium">Action Steps</p>
          <Button variant="outline" size="sm" type="button" onclick={addStep}>
            <Plus class="mr-1.5 size-3" />
            Add step
          </Button>
        </div>

        {#if steps.length === 0}
          <p class="py-4 text-center text-xs text-muted-foreground">
            No steps yet. Add at least one action step.
          </p>
        {:else}
          <div class="space-y-3">
            {#each steps as step, i}
              <div class="rounded-lg border p-3">
                <div class="flex items-center justify-between">
                  <div class="flex items-center gap-2">
                    <GripVertical
                      class="size-4 cursor-grab text-muted-foreground"
                    />
                    <span class="text-xs font-medium text-muted-foreground">
                      Step {i + 1}
                    </span>
                  </div>
                  <Button
                    variant="ghost"
                    size="sm"
                    class="size-7 p-0 text-destructive hover:text-destructive"
                    type="button"
                    onclick={() => removeStep(i)}
                  >
                    <Trash2 class="size-3" />
                  </Button>
                </div>
                <div class="mt-2 space-y-2">
                  <Select.Root
                    type="single"
                    value={step.type}
                    onValueChange={(v) => {
                      if (v) updateStepType(i, v);
                    }}
                  >
                    <Select.Trigger class="w-full">
                      {FLOW_ACTION_TYPES.find((a) => a.value === step.type)
                        ?.label ?? "Select action"}
                    </Select.Trigger>
                    <Select.Content>
                      {#each FLOW_ACTION_TYPES as action}
                        <Select.Item value={action.value}>
                          <div>
                            <p>{action.label}</p>
                            <p class="text-xs text-muted-foreground">
                              {action.description}
                            </p>
                          </div>
                        </Select.Item>
                      {/each}
                    </Select.Content>
                  </Select.Root>

                  <!-- Step config fields based on type -->
                  {#if step.type === "webhook"}
                    <Input
                      placeholder="URL to POST to"
                      value={(step.config.url as string) ?? ""}
                      oninput={(e) =>
                        updateStepConfig(
                          i,
                          "url",
                          (e.target as HTMLInputElement).value,
                        )}
                    />
                  {:else if step.type === "email"}
                    <Input
                      placeholder="Recipient email"
                      value={(step.config.to as string) ?? ""}
                      oninput={(e) =>
                        updateStepConfig(
                          i,
                          "to",
                          (e.target as HTMLInputElement).value,
                        )}
                    />
                    <Input
                      placeholder="Subject"
                      value={(step.config.subject as string) ?? ""}
                      oninput={(e) =>
                        updateStepConfig(
                          i,
                          "subject",
                          (e.target as HTMLInputElement).value,
                        )}
                    />
                  {:else if step.type === "log"}
                    <Input
                      placeholder="Log message"
                      value={(step.config.message as string) ?? ""}
                      oninput={(e) =>
                        updateStepConfig(
                          i,
                          "message",
                          (e.target as HTMLInputElement).value,
                        )}
                    />
                  {:else if step.type === "update_entry" || step.type === "create_entry"}
                    <Input
                      placeholder="Collection name"
                      value={(step.config.collection as string) ?? ""}
                      oninput={(e) =>
                        updateStepConfig(
                          i,
                          "collection",
                          (e.target as HTMLInputElement).value,
                        )}
                    />
                  {/if}
                </div>
              </div>
            {/each}
          </div>
        {/if}
      </div>

      <Separator />

      <div class="flex items-center justify-between">
        <div>
          <p class="text-sm font-medium">Enabled</p>
          <p class="text-xs text-muted-foreground">
            Start running this flow immediately
          </p>
        </div>
        <Switch
          checked={flowEnabled}
          onCheckedChange={(v) => (flowEnabled = v)}
        />
      </div>

      <Dialog.Footer>
        <Button
          variant="outline"
          type="button"
          onclick={() => (showCreate = false)}>Cancel</Button
        >
        <Button type="submit" disabled={creating || !flowName}>
          {creating ? "Creating..." : "Create flow"}
        </Button>
      </Dialog.Footer>
    </form>
  </Dialog.Content>
</Dialog.Root>

<!-- Flow runs dialog -->
<Dialog.Root bind:open={showRuns}>
  <Dialog.Content class="max-h-[85vh] overflow-y-auto sm:max-w-2xl">
    <Dialog.Header>
      <Dialog.Title>Execution history</Dialog.Title>
      <Dialog.Description>
        {runsTarget?.name ?? "Flow"} — recent runs
      </Dialog.Description>
    </Dialog.Header>
    {#if runsLoading}
      <div class="flex items-center justify-center py-8">
        <Loader2 class="size-5 animate-spin text-muted-foreground" />
      </div>
    {:else if runs.length === 0}
      <p class="py-8 text-center text-sm text-muted-foreground">
        No runs yet.
      </p>
    {:else}
      <div class="space-y-2">
        {#each runs as run (run.id)}
          <div class="rounded-lg border p-3">
            <div class="flex items-center justify-between">
              <div class="flex items-center gap-2">
                {#if run.status === "completed"}
                  <CheckCircle class="size-4 text-green-600" />
                {:else if run.status === "failed"}
                  <XCircle class="size-4 text-destructive" />
                {:else}
                  <Loader2 class="size-4 animate-spin text-primary" />
                {/if}
                <Badge
                  variant={run.status === "completed"
                    ? "default"
                    : run.status === "failed"
                      ? "destructive"
                      : "secondary"}
                >
                  {run.status}
                </Badge>
                <span class="text-xs text-muted-foreground">
                  {runDuration(run)}
                </span>
              </div>
              <span class="text-xs text-muted-foreground">
                {formatDate(run.started_at)}
              </span>
            </div>
            {#if run.error}
              <p class="mt-2 rounded bg-destructive/10 px-2 py-1 font-mono text-xs text-destructive">
                {run.error}
              </p>
            {/if}
            {#if run.steps_log && run.steps_log.length > 0}
              <div class="mt-2 space-y-1">
                {#each run.steps_log as stepLog, i}
                  <div class="flex items-center gap-2 text-xs text-muted-foreground">
                    <span class="font-medium">Step {i + 1}:</span>
                    <Badge
                      variant="outline"
                      class="text-[10px]"
                    >
                      {(stepLog.status as string) ?? "unknown"}
                    </Badge>
                    {#if stepLog.duration_ms}
                      <span>{stepLog.duration_ms}ms</span>
                    {/if}
                  </div>
                {/each}
              </div>
            {/if}
          </div>
        {/each}
      </div>
    {/if}
    <Dialog.Footer>
      <Button variant="outline" onclick={() => (showRuns = false)}>
        Close
      </Button>
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>
