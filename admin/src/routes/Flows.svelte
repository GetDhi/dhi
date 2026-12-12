<script lang="ts">
  import { settings as regionalSettings } from "$lib/regional/index.svelte";
  import { formatDateTime as regionalFormatDateTime } from "$lib/regional/index.svelte";
  import { app } from "$lib/stores/app.svelte";
  import { toast } from "$lib/stores/toast.svelte";
  import { navigate } from "$lib/router";
  import {
    automationApi,
    FLOW_TRIGGER_TYPES,
    FLOW_ACTION_TYPES,
    AUTOMATION_EVENT_OPTIONS,
    type AutomationCatalogOption,
    type AutomationEventDefinition,
    type Flow,
    type FlowStep,
    type FlowRun,
  } from "$lib/api/automation";
  import { systemApi, type RuntimeStatus } from "$lib/api/system";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  import { Badge } from "$lib/components/ui/badge";
  import * as Card from "$lib/components/ui/card";
  import * as Dialog from "$lib/components/ui/dialog";
  import * as Select from "$lib/components/ui/select";
  import * as Switch from "$lib/components/ui/switch";
  import { Separator } from "$lib/components/ui/separator";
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
    Activity,
  } from "@lucide/svelte";

  let flows = $state<Flow[]>([]);
  let loading = $state(true);
  let runtimeStatus = $state<RuntimeStatus | null>(null);
  let runtimeLoading = $state(false);
  let automationEvents = $state<AutomationEventDefinition[]>([...AUTOMATION_EVENT_OPTIONS]);
  let automationStepTypes = $state<AutomationCatalogOption[]>([...FLOW_ACTION_TYPES]);

  let showCreate = $state(false);
  let flowName = $state("");
  let triggerType = $state<"event" | "schedule">("event");
  let triggerEvent = $state("");
  let triggerCron = $state("");
  let flowEnabled = $state(true);
  let steps = $state<FlowStep[]>([]);
  let creating = $state(false);

  let runsTarget = $state<Flow | null>(null);
  let showRuns = $state(false);
  let runs = $state<FlowRun[]>([]);
  let runsLoading = $state(false);
  let runDetail = $state<FlowRun | null>(null);
  let showRunDetail = $state(false);
  let canViewAuditLog = $derived(!!app.currentSpace?.capabilities?.view_audit_logs);

  $effect(() => {
    if (app.currentSpace) {
      loadFlows();
      loadRuntimeStatus();
      loadAutomationCatalog();
    }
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

  async function loadRuntimeStatus() {
    runtimeLoading = true;
    try {
      const res = await systemApi.runtime();
      runtimeStatus = res.runtime ?? null;
    } catch {
      runtimeStatus = null;
    } finally {
      runtimeLoading = false;
    }
  }

  async function loadAutomationCatalog() {
    try {
      const res = await automationApi.getCatalog(app.currentSpace!.slug);
      automationEvents = res.events?.length ? res.events : [...AUTOMATION_EVENT_OPTIONS];
      automationStepTypes = res.step_types?.length ? res.step_types : [...FLOW_ACTION_TYPES];
    } catch {
      automationEvents = [...AUTOMATION_EVENT_OPTIONS];
      automationStepTypes = [...FLOW_ACTION_TYPES];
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
    const defaultAction = automationStepTypes[0] ?? FLOW_ACTION_TYPES[0];
    steps = [
      ...steps,
      {
        type: defaultAction.value,
        label: defaultAction.label,
        config: { ...(defaultAction.defaults ?? defaultStepConfig(defaultAction.value)) },
      },
    ];
  }

  function removeStep(index: number) {
    steps = steps.filter((_, i) => i !== index);
  }

  function updateStepType(index: number, type: FlowStep["type"]) {
    const action = automationStepTypes.find((item) => item.value === type);
    const config = { ...(action?.defaults ?? defaultStepConfig(type)) };
    steps = steps.map((step, i) =>
      i === index ? { ...step, type, label: action?.label ?? type, config } : step,
    );
  }

  function updateStepConfig(index: number, key: string, value: string) {
    steps = steps.map((step, i) =>
      i === index ? { ...step, config: { ...step.config, [key]: value } } : step,
    );
  }

  function defaultStepConfig(type: string): Record<string, unknown> {
    if (type === "http_request") {
      return { method: "POST", url: "", body: "" };
    }
    if (type === "send_email") {
      return { to: "", subject: "", text: "", html: "" };
    }
    if (type === "log") {
      return { message: "" };
    }
    return {};
  }

  function stepTypeDef(type: string): AutomationCatalogOption | undefined {
    return automationStepTypes.find((item) => item.value === type);
  }

  async function handleCreate() {
    if (!app.currentSpace || !flowName.trim()) return;
    creating = true;
    try {
      const triggerConfig: Record<string, unknown> = {};
      if (triggerType === "event") {
        triggerConfig.event = triggerEvent;
      } else {
        triggerConfig.cron = triggerCron;
      }
      await automationApi.createFlow(app.currentSpace.slug, {
        name: flowName,
        trigger_type: triggerType,
        trigger_config: triggerConfig,
        steps: steps.map((step) => ({
          ...step,
          label:
            step.label ||
            FLOW_ACTION_TYPES.find((action) => action.value === step.type)?.label ||
            step.type,
        })),
        enabled: flowEnabled,
      });
      toast.success("Flow created");
      showCreate = false;
      await loadFlows();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to create flow");
    } finally {
      creating = false;
    }
  }

  async function openRuns(flow: Flow) {
    runsTarget = flow;
    runDetail = null;
    showRuns = true;
    runsLoading = true;
    try {
      const res = await automationApi.listFlowRuns(app.currentSpace!.slug, flow.id);
      runs = res.runs ?? [];
    } catch {
      toast.error("Failed to load runs");
    } finally {
      runsLoading = false;
    }
  }

  function openRunDetail(run: FlowRun) {
    runDetail = run;
    showRunDetail = true;
  }

  function formatDate(dateStr: string): string {
    return regionalFormatDateTime(dateStr);
  }

  function runDuration(run: FlowRun): string {
    if (!run.completed_at) return "running";
    const ms = new Date(run.completed_at).getTime() - new Date(run.started_at).getTime();
    return ms < 1000 ? `${ms}ms` : `${(ms / 1000).toFixed(1)}s`;
  }

  function triggerLabel(type: string): string {
    return FLOW_TRIGGER_TYPES.find((trigger) => trigger.value === type)?.label ?? type;
  }

  function triggerSummary(flow: Flow): string {
    if (flow.trigger_type === "event") {
      return String(flow.trigger_config.event ?? "Event trigger");
    }
    return String(flow.trigger_config.cron ?? "Schedule trigger");
  }

  function stepLabel(step: FlowStep): string {
    return (
      automationStepTypes.find((action) => action.value === step.type)?.label ??
      step.label ??
      step.type
    );
  }

  let scheduleRuntimeActive = $derived(
    runtimeStatus?.scheduled_flows?.enabled && runtimeStatus.scheduled_flows.status === "active",
  );

  let createDisabledReason = $derived.by(() => {
    if (!flowName.trim()) return "Add a flow name.";
    if (triggerType === "event" && !triggerEvent) return "Select an event trigger.";
    if (triggerType === "schedule" && !triggerCron.trim()) return "Add a cron expression.";
    if (triggerType === "schedule" && !scheduleRuntimeActive)
      return "Scheduled flow runtime is not active.";
    if (steps.length === 0) return "Add at least one step.";
    return "";
  });
</script>

<div class="space-y-6">
  <div class="flex items-center gap-4">
    <Button variant="ghost" size="sm" onclick={() => navigate("/automation")}>
      <ArrowLeft class="size-4" />
    </Button>
    <div class="flex-1">
      <h1 class="text-2xl font-semibold tracking-tight">Flows</h1>
      <p class="text-sm text-muted-foreground">
        Production automation with event and schedule triggers
      </p>
    </div>
    <Button onclick={openCreate}>
      <Plus class="mr-2 size-4" />
      New flow
    </Button>
  </div>

  <div class="flex flex-wrap gap-2">
    <Button variant="outline" size="sm" onclick={() => navigate("/automation")}>Overview</Button>
    <Button variant="outline" size="sm" onclick={() => navigate("/automation/webhooks")}>
      Webhooks
    </Button>
    <Button variant="default" size="sm" disabled>Flows</Button>
    {#if canViewAuditLog}
      <Button variant="outline" size="sm" onclick={() => navigate("/automation/audit-log")}>
        Audit Log
      </Button>
    {/if}
  </div>

  <div class="grid gap-4 lg:grid-cols-3">
    <Card.Root class="lg:col-span-2">
      <Card.Content class="pt-6">
        <div class="flex items-center justify-between gap-4">
          <div>
            <p class="text-sm font-medium">Scheduled flows runtime</p>
            <p class="text-xs text-muted-foreground">
              {#if runtimeLoading}
                Checking runtime status
              {:else if scheduleRuntimeActive}
                Active and polling every {runtimeStatus?.scheduled_flows.poll_interval ?? "1m"}
              {:else}
                Not confirmed active
              {/if}
            </p>
          </div>
          <Badge variant={scheduleRuntimeActive ? "default" : "secondary"}>
            {scheduleRuntimeActive ? "Active" : "Unavailable"}
          </Badge>
        </div>
      </Card.Content>
    </Card.Root>
    <Card.Root>
      <Card.Content class="pt-6">
        <p class="text-sm font-medium">Automation footprint</p>
        <div class="mt-2 flex items-end gap-4">
          <div>
            <p class="text-2xl font-semibold">{flows.length}</p>
            <p class="text-xs text-muted-foreground">Flows</p>
          </div>
          <div>
            <p class="text-2xl font-semibold">
              {flows.reduce((sum, flow) => sum + flow.run_count, 0)}
            </p>
            <p class="text-xs text-muted-foreground">Runs</p>
          </div>
        </div>
      </Card.Content>
    </Card.Root>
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
          Create workflows triggered by real events or schedules the runtime can execute today.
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
            <div class="flex flex-col gap-4 lg:flex-row lg:items-start lg:justify-between">
              <div class="flex items-start gap-3">
                <div
                  class="flex size-10 items-center justify-center rounded-lg {flow.enabled
                    ? 'bg-primary/10'
                    : 'bg-muted'}"
                >
                  <Zap class="size-5 {flow.enabled ? 'text-primary' : 'text-muted-foreground'}" />
                </div>
                <div>
                  <div class="flex items-center gap-2">
                    <p class="font-semibold">{flow.name}</p>
                    <Badge variant={flow.enabled ? "default" : "secondary"} class="text-[10px]">
                      {flow.enabled ? "Active" : "Disabled"}
                    </Badge>
                  </div>
                  <div class="mt-1 flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
                    <Badge variant="outline" class="text-[10px]">
                      {triggerLabel(flow.trigger_type)}
                    </Badge>
                    <span class="font-mono">{triggerSummary(flow)}</span>
                    <span>{flow.steps.length} step{flow.steps.length === 1 ? "" : "s"}</span>
                    <span>{flow.run_count} run{flow.run_count === 1 ? "" : "s"}</span>
                    {#if flow.next_run_at}
                      <span>Next: {formatDate(flow.next_run_at)}</span>
                    {/if}
                    {#if flow.last_run}
                      <span>Last: {formatDate(flow.last_run)}</span>
                    {/if}
                  </div>
                  {#if flow.steps.length > 0}
                    <div class="mt-2 flex flex-wrap items-center gap-1">
                      {#each flow.steps as step, index}
                        {#if index > 0}
                          <span class="text-xs text-muted-foreground">→</span>
                        {/if}
                        <Badge variant="outline" class="text-[10px]">{stepLabel(step)}</Badge>
                      {/each}
                    </div>
                  {/if}
                </div>
              </div>
              <div class="flex items-center gap-2">
                <Button variant="outline" size="sm" onclick={() => openRuns(flow)}>
                  <Activity class="mr-1.5 size-3" />
                  Runs
                </Button>
              </div>
            </div>
          </Card.Content>
        </Card.Root>
      {/each}
    </div>
  {/if}
</div>

<Dialog.Root bind:open={showCreate}>
  <Dialog.Content class="max-h-[85vh] overflow-y-auto sm:max-w-2xl">
    <Dialog.Header>
      <Dialog.Title>Create flow</Dialog.Title>
      <Dialog.Description>
        Build a flow using the installed trigger and step types the backend executes today.
      </Dialog.Description>
    </Dialog.Header>
    <form
      class="space-y-4"
      onsubmit={(e) => {
        e.preventDefault();
        handleCreate();
      }}
    >
      <div class="space-y-2">
        <label for="flow-name" class="text-sm font-medium">Name</label>
        <Input
          id="flow-name"
          bind:value={flowName}
          placeholder="Notify editorial webhook on publish"
          required
        />
      </div>

      <Separator />

      <div class="space-y-3">
        <p class="text-sm font-medium">Trigger</p>
        <Select.Root
          type="single"
          value={triggerType}
          onValueChange={(value) => {
            if (value === "event" || value === "schedule") {
              triggerType = value;
            }
          }}
        >
          <Select.Trigger class="w-full">
            {FLOW_TRIGGER_TYPES.find((item) => item.value === triggerType)?.label ??
              "Select trigger"}
          </Select.Trigger>
          <Select.Content>
            {#each FLOW_TRIGGER_TYPES as trigger}
              <Select.Item value={trigger.value}>
                <div>
                  <p>{trigger.label}</p>
                  <p class="text-xs text-muted-foreground">{trigger.description}</p>
                </div>
              </Select.Item>
            {/each}
          </Select.Content>
        </Select.Root>

        {#if triggerType === "event"}
          <Select.Root
            type="single"
            value={triggerEvent}
            onValueChange={(value) => {
              if (value) triggerEvent = value;
            }}
          >
            <Select.Trigger class="w-full">{triggerEvent || "Select event"}</Select.Trigger>
            <Select.Content>
              {#each automationEvents as event}
                <Select.Item value={event.name}>
                  <div class="space-y-1">
                    <span class="font-mono text-xs">{event.name}</span>
                    <p class="text-[11px] text-muted-foreground">{event.description}</p>
                  </div>
                </Select.Item>
              {/each}
            </Select.Content>
          </Select.Root>
        {:else}
          <div class="space-y-2">
            <label for="flow-cron" class="text-sm font-medium">
              Cron expression ({regionalSettings().timezone})
            </label>
            <Input
              id="flow-cron"
              bind:value={triggerCron}
              placeholder="0 9 * * *"
              class="font-mono"
            />
            <p class="text-xs text-muted-foreground">
              Five-field cron only. Scheduled flows depend on the active runtime worker.
            </p>
          </div>
        {/if}
      </div>

      <Separator />

      <div class="space-y-3">
        <div class="flex items-center justify-between">
          <p class="text-sm font-medium">Steps</p>
          <Button variant="outline" size="sm" type="button" onclick={addStep}>
            <Plus class="mr-1.5 size-3" />
            Add step
          </Button>
        </div>

        {#if steps.length === 0}
          <p class="py-4 text-center text-xs text-muted-foreground">
            No steps yet. Add at least one action the runtime can execute.
          </p>
        {:else}
          <div class="space-y-3">
            {#each steps as step, index}
              <div class="rounded-lg border p-3">
                <div class="flex items-center justify-between">
                  <div>
                    <p class="text-xs font-medium text-muted-foreground">Step {index + 1}</p>
                    <p class="text-sm font-medium">{stepLabel(step)}</p>
                  </div>
                  <Button
                    variant="ghost"
                    size="sm"
                    class="size-7 p-0 text-destructive hover:text-destructive"
                    type="button"
                    onclick={() => removeStep(index)}
                  >
                    <Trash2 class="size-3" />
                  </Button>
                </div>

                <div class="mt-3 space-y-2">
                  <Select.Root
                    type="single"
                    value={step.type}
                    onValueChange={(value) => {
                      if (value) {
                        updateStepType(index, value);
                      }
                    }}
                  >
                    <Select.Trigger class="w-full">
                      {stepTypeDef(step.type)?.label ?? "Select action"}
                    </Select.Trigger>
                    <Select.Content>
                      {#each automationStepTypes as action}
                        <Select.Item value={action.value}>
                          <div>
                            <p>{action.label}</p>
                            <p class="text-xs text-muted-foreground">{action.description}</p>
                          </div>
                        </Select.Item>
                      {/each}
                    </Select.Content>
                  </Select.Root>

                  {#if step.type === "http_request"}
                    <div class="grid gap-2 sm:grid-cols-[9rem_1fr]">
                      <Input
                        placeholder="POST"
                        value={(step.config.method as string) ?? "POST"}
                        oninput={(e) =>
                          updateStepConfig(index, "method", (e.target as HTMLInputElement).value)}
                      />
                      <Input
                        placeholder="https://example.com/hooks/publish"
                        value={(step.config.url as string) ?? ""}
                        oninput={(e) =>
                          updateStepConfig(index, "url", (e.target as HTMLInputElement).value)}
                      />
                    </div>
                    <textarea
                      rows="4"
                      class="w-full rounded-md border border-input bg-background px-3 py-2 font-mono text-sm ring-offset-background placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                      placeholder={'{"entry":"{{entry.slug}}"}'}
                      value={(step.config.body as string) ?? ""}
                      oninput={(e) =>
                        updateStepConfig(index, "body", (e.target as HTMLTextAreaElement).value)}
                    ></textarea>
                  {:else if step.type === "send_email"}
                    <Input
                      placeholder="Recipient email"
                      value={(step.config.to as string) ?? ""}
                      oninput={(e) =>
                        updateStepConfig(index, "to", (e.target as HTMLInputElement).value)}
                    />
                    <Input
                      placeholder="Subject"
                      value={(step.config.subject as string) ?? ""}
                      oninput={(e) =>
                        updateStepConfig(index, "subject", (e.target as HTMLInputElement).value)}
                    />
                    <textarea
                      rows="3"
                      class="w-full rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                      placeholder="Plain text body"
                      value={(step.config.text as string) ?? ""}
                      oninput={(e) =>
                        updateStepConfig(index, "text", (e.target as HTMLTextAreaElement).value)}
                    ></textarea>
                    <textarea
                      rows="4"
                      class="w-full rounded-md border border-input bg-background px-3 py-2 font-mono text-sm ring-offset-background placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                      placeholder="<p>Optional HTML body</p>"
                      value={(step.config.html as string) ?? ""}
                      oninput={(e) =>
                        updateStepConfig(index, "html", (e.target as HTMLTextAreaElement).value)}
                    ></textarea>
                  {:else}
                    {#if step.type === "log"}
                      <Input
                        placeholder="Log message"
                        value={(step.config.message as string) ?? ""}
                        oninput={(e) =>
                          updateStepConfig(index, "message", (e.target as HTMLInputElement).value)}
                      />
                    {:else}
                      {#each stepTypeDef(step.type)?.config_fields ?? [] as field (field.key)}
                        <div class="space-y-2">
                          {#if field.type === "boolean"}
                            <label class="flex items-center justify-between rounded-md border p-3">
                              <div>
                                <p class="text-sm font-medium">{field.label}</p>
                                {#if field.description}
                                  <p class="text-xs text-muted-foreground">{field.description}</p>
                                {/if}
                              </div>
                              <Switch.Root
                                checked={step.config[field.key] === true}
                                onCheckedChange={(value) => {
                                  steps = steps.map((current, currentIndex) =>
                                    currentIndex === index
                                      ? {
                                          ...current,
                                          config: { ...current.config, [field.key]: value },
                                        }
                                      : current,
                                  );
                                }}
                              />
                            </label>
                          {:else if field.type === "textarea"}
                            <label class="space-y-2">
                              <span class="text-sm font-medium">{field.label}</span>
                              <textarea
                                rows="4"
                                class="w-full rounded-md border border-input bg-background px-3 py-2 font-mono text-sm ring-offset-background placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                                placeholder={field.placeholder ?? ""}
                                value={String(step.config[field.key] ?? field.default ?? "")}
                                oninput={(e) =>
                                  updateStepConfig(index, field.key, e.currentTarget.value)}
                              ></textarea>
                            </label>
                          {:else if field.type === "select"}
                            <label class="space-y-2">
                              <span class="text-sm font-medium">{field.label}</span>
                              <select
                                class="flex h-9 w-full rounded-md border border-input bg-transparent px-3 py-1 text-sm shadow-sm transition-colors focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring"
                                value={String(step.config[field.key] ?? field.default ?? "")}
                                onchange={(e) =>
                                  updateStepConfig(index, field.key, e.currentTarget.value)}
                              >
                                {#each field.options ?? [] as option}
                                  <option value={option}>{option}</option>
                                {/each}
                              </select>
                            </label>
                          {:else}
                            <label class="space-y-2">
                              <span class="text-sm font-medium">{field.label}</span>
                              <Input
                                type={field.type === "number"
                                  ? "number"
                                  : field.secret
                                    ? "password"
                                    : "text"}
                                placeholder={field.placeholder ?? ""}
                                value={String(step.config[field.key] ?? field.default ?? "")}
                                oninput={(e) =>
                                  updateStepConfig(index, field.key, e.currentTarget.value)}
                              />
                            </label>
                          {/if}
                        </div>
                      {/each}
                    {/if}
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
            Active flows respond to matching events or schedules immediately.
          </p>
        </div>
        <Switch.Root bind:checked={flowEnabled} />
      </div>

      {#if createDisabledReason}
        <p class="text-xs text-muted-foreground">{createDisabledReason}</p>
      {/if}

      <Dialog.Footer>
        <Button variant="outline" type="button" onclick={() => (showCreate = false)}>Cancel</Button>
        <Button type="submit" disabled={creating || Boolean(createDisabledReason)}>
          {#if creating}
            <Loader2 class="mr-2 size-4 animate-spin" />
            Creating
          {:else}
            Create flow
          {/if}
        </Button>
      </Dialog.Footer>
    </form>
  </Dialog.Content>
</Dialog.Root>

<Dialog.Root bind:open={showRuns}>
  <Dialog.Content class="max-h-[85vh] overflow-y-auto sm:max-w-3xl">
    <Dialog.Header>
      <Dialog.Title>Execution history</Dialog.Title>
      <Dialog.Description>{runsTarget?.name ?? "Flow"} — recent runs</Dialog.Description>
    </Dialog.Header>
    {#if runsLoading}
      <div class="flex items-center justify-center py-8">
        <Loader2 class="size-5 animate-spin text-muted-foreground" />
      </div>
    {:else if runs.length === 0}
      <p class="py-8 text-center text-sm text-muted-foreground">No runs yet.</p>
    {:else}
      <div class="space-y-2">
        {#each runs as run (run.id)}
          <button
            type="button"
            class="w-full rounded-lg border p-3 text-left transition-colors hover:bg-muted/40"
            onclick={() => openRunDetail(run)}
          >
            <div class="flex items-center justify-between gap-3">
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
                      ? "secondary"
                      : "outline"}
                >
                  {run.status}
                </Badge>
                <span class="text-xs text-muted-foreground">{runDuration(run)}</span>
              </div>
              <span class="text-xs text-muted-foreground">{formatDate(run.started_at)}</span>
            </div>
            {#if run.error}
              <p class="mt-2 text-xs text-destructive">{run.error}</p>
            {/if}
          </button>
        {/each}
      </div>
    {/if}
    <Dialog.Footer>
      <Button variant="outline" onclick={() => (showRuns = false)}>Close</Button>
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>

<Dialog.Root bind:open={showRunDetail}>
  <Dialog.Content class="max-h-[85vh] overflow-y-auto sm:max-w-3xl">
    <Dialog.Header>
      <Dialog.Title>Run details</Dialog.Title>
      <Dialog.Description>
        {runDetail ? `${runDetail.status} · ${formatDate(runDetail.started_at)}` : "Flow run"}
      </Dialog.Description>
    </Dialog.Header>
    {#if runDetail}
      <div class="space-y-4">
        <div class="grid gap-3 sm:grid-cols-3">
          <div class="rounded-lg border p-3">
            <p class="text-xs text-muted-foreground">Status</p>
            <p class="text-sm font-medium">{runDetail.status}</p>
          </div>
          <div class="rounded-lg border p-3">
            <p class="text-xs text-muted-foreground">Started</p>
            <p class="text-sm font-medium">{formatDate(runDetail.started_at)}</p>
          </div>
          <div class="rounded-lg border p-3">
            <p class="text-xs text-muted-foreground">Duration</p>
            <p class="text-sm font-medium">{runDuration(runDetail)}</p>
          </div>
        </div>

        {#if runDetail.error}
          <div
            class="rounded-lg border border-destructive/30 bg-destructive/5 p-3 text-sm text-destructive"
          >
            {runDetail.error}
          </div>
        {/if}

        <div class="space-y-2">
          <p class="text-sm font-medium">Trigger data</p>
          <pre
            class="max-h-48 overflow-auto rounded-lg bg-muted p-3 font-mono text-xs">{JSON.stringify(
              runDetail.trigger_data,
              null,
              2,
            )}</pre>
        </div>

        <div class="space-y-2">
          <p class="text-sm font-medium">Step log</p>
          <pre
            class="max-h-64 overflow-auto rounded-lg bg-muted p-3 font-mono text-xs">{JSON.stringify(
              runDetail.steps_log,
              null,
              2,
            )}</pre>
        </div>
      </div>
    {/if}
    <Dialog.Footer>
      <Button variant="outline" onclick={() => (showRunDetail = false)}>Close</Button>
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>
