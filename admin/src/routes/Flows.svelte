<script lang="ts">
  import AutomationHistoryPagination from "$lib/components/AutomationHistoryPagination.svelte";
  import AutomationNav from "$lib/components/AutomationNav.svelte";
  import { settings as regionalSettings } from "$lib/regional/index.svelte";
  import { formatDateTime as regionalFormatDateTime } from "$lib/regional/index.svelte";
  import { app } from "$lib/stores/app.svelte";
  import { toast } from "$lib/stores/toast.svelte";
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
  import * as AlertDialog from "$lib/components/ui/alert-dialog";
  import * as Dialog from "$lib/components/ui/dialog";
  import * as Select from "$lib/components/ui/select";
  import * as Switch from "$lib/components/ui/switch";
  import { Separator } from "$lib/components/ui/separator";
  import { Loader2, Plus, Zap, CheckCircle, XCircle, Trash2, Activity } from "@lucide/svelte";

  let flows = $state<Flow[]>([]);
  let loading = $state(true);
  let canManage = $derived(!!app.currentSpace?.capabilities?.manage_automation);
  let loadError = $state("");
  let editorError = $state("");
  let runsError = $state("");
  let editingFlow = $state<Flow | null>(null);
  let deleteTarget = $state<Flow | null>(null);
  let deleting = $state(false);
  let deleteError = $state("");
  let updating = $state<string | null>(null);
  let loadToken = 0;
  let runsToken = 0;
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
  let runsPage = $state(1);
  let runsLimit = $state(25);
  let runsTotal = $state(0);
  let runDetail = $state<FlowRun | null>(null);
  let showRunDetail = $state(false);

  $effect(() => {
    const space = app.currentSpace?.slug;
    const allowed = canManage;
    showCreate = false;
    showRuns = false;
    showRunDetail = false;
    deleteTarget = null;
    flows = [];
    loadToken++;
    if (space && allowed) {
      loadFlows();
      loadRuntimeStatus();
      loadAutomationCatalog();
    }
  });

  async function loadFlows() {
    const space = app.currentSpace?.slug;
    if (!space || !canManage) return;
    const token = ++loadToken;
    loading = true;
    loadError = "";
    try {
      const res = await automationApi.listFlows(space);
      if (token === loadToken && app.currentSpace?.slug === space) flows = res.flows ?? [];
    } catch (error) {
      if (token === loadToken && app.currentSpace?.slug === space)
        loadError = error instanceof Error ? error.message : "Could not load flows.";
    } finally {
      if (token === loadToken && app.currentSpace?.slug === space) loading = false;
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
    const space = app.currentSpace!.slug;
    try {
      const res = await automationApi.getCatalog(space);
      if (app.currentSpace?.slug !== space) return;
      automationEvents = res.events?.length ? res.events : [...AUTOMATION_EVENT_OPTIONS];
      automationStepTypes = res.step_types?.length ? res.step_types : [...FLOW_ACTION_TYPES];
    } catch {
      automationEvents = [...AUTOMATION_EVENT_OPTIONS];
      automationStepTypes = [...FLOW_ACTION_TYPES];
    }
  }

  function openCreate() {
    editorError = "";
    editingFlow = null;
    flowName = "";
    triggerType = "event";
    triggerEvent = "";
    triggerCron = "";
    flowEnabled = true;
    steps = [];
    showCreate = true;
  }

  function openEdit(flow: Flow) {
    editorError = "";
    editingFlow = flow;
    flowName = flow.name;
    triggerType = flow.trigger_type as "event" | "schedule";
    triggerEvent = String(flow.trigger_config.event ?? "");
    triggerCron = String(flow.trigger_config.cron ?? "");
    flowEnabled = flow.enabled;
    steps = structuredClone($state.snapshot(flow.steps));
    showCreate = true;
  }

  async function toggleEnabled(flow: Flow) {
    if (!app.currentSpace || !canManage || updating) return;
    updating = flow.id;
    try {
      const result = await automationApi.updateFlow(app.currentSpace.slug, flow.id, {
        name: flow.name,
        trigger_type: flow.trigger_type,
        trigger_config: flow.trigger_config,
        steps: flow.steps,
        enabled: !flow.enabled,
      });
      flows = flows.map((item) => (item.id === flow.id ? result.flow : item));
      toast.success(result.flow.enabled ? "Flow enabled" : "Flow disabled");
    } catch (error) {
      toast.error(error instanceof Error ? error.message : "Could not update flow.");
    } finally {
      updating = null;
    }
  }

  async function confirmDelete() {
    if (!app.currentSpace || !deleteTarget || deleting || !canManage) return;
    deleting = true;
    deleteError = "";
    try {
      await automationApi.deleteFlow(app.currentSpace.slug, deleteTarget.id);
      deleteTarget = null;
      toast.success("Flow deleted");
      await loadFlows();
    } catch (error) {
      deleteError = error instanceof Error ? error.message : "Could not delete flow.";
    } finally {
      deleting = false;
    }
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
    if (creating || createDisabledReason || !canManage) return;
    editorError = "";
    creating = true;
    try {
      const triggerConfig: Record<string, unknown> =
        editingFlow?.trigger_type === triggerType ? { ...editingFlow.trigger_config } : {};
      if (triggerType === "event") {
        triggerConfig.event = triggerEvent;
      } else {
        triggerConfig.cron = triggerCron;
      }
      const payload = {
        name: flowName.trim(),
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
      };
      if (editingFlow)
        await automationApi.updateFlow(app.currentSpace.slug, editingFlow.id, payload);
      else await automationApi.createFlow(app.currentSpace.slug, payload);
      toast.success(editingFlow ? "Flow updated" : "Flow created");
      showCreate = false;
      await loadFlows();
    } catch (err) {
      editorError = err instanceof Error ? err.message : "Could not save flow.";
    } finally {
      creating = false;
    }
  }

  function openRuns(flow: Flow) {
    runsTarget = flow;
    runs = [];
    runsTotal = 0;
    runsPage = 1;
    runDetail = null;
    showRuns = true;
    return loadRuns(1);
  }

  async function loadRuns(page = runsPage, limit = runsLimit) {
    const space = app.currentSpace?.slug;
    const target = runsTarget;
    if (!space || !target) return;
    const token = ++runsToken;
    runsError = "";
    runsPage = page;
    runsLimit = limit;
    runsLoading = true;
    try {
      const result = await automationApi.listFlowRuns(space, target.id, page, limit);
      if (token !== runsToken || app.currentSpace?.slug !== space) return;
      runs = result.runs ?? [];
      runsTotal = result.total;
      runsPage = result.page;
      runsLimit = result.limit;
    } catch {
      if (token === runsToken && app.currentSpace?.slug === space)
        runsError = "Could not load run history.";
    } finally {
      if (token === runsToken && app.currentSpace?.slug === space) runsLoading = false;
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
    if (steps.length === 0) return "Add at least one step.";
    for (const [index, step] of steps.entries()) {
      const required =
        step.type === "http_request"
          ? ["url"]
          : step.type === "send_email"
            ? ["to", "subject"]
            : step.type === "log"
              ? ["message"]
              : [];
      if (required.some((key) => !String(step.config[key] ?? "").trim()))
        return `Complete step ${index + 1}.`;
      if (
        step.type === "send_email" &&
        !String(step.config.text ?? "").trim() &&
        !String(step.config.html ?? "").trim()
      )
        return `Add a message to step ${index + 1}.`;
    }
    return "";
  });
</script>

<div class="min-w-0 space-y-4">
  <div class="flex flex-wrap items-center gap-3">
    <div class="flex-1">
      <h1 class="text-2xl font-semibold tracking-tight">Flows</h1>
    </div>
    {#if canManage}<Button onclick={openCreate}>
        <Plus class="mr-2 size-4" />
        New flow
      </Button>{/if}
  </div>

  <AutomationNav current="/automation/flows" />

  {#if !canManage}
    <p class="py-12 text-center text-sm text-muted-foreground">You don’t have access to flows.</p>
  {:else if loadError}
    <div role="alert" class="space-y-3 rounded-lg border p-8 text-center">
      <p class="text-sm text-destructive">{loadError}</p>
      <Button variant="outline" size="sm" onclick={loadFlows}>Retry</Button>
    </div>
  {:else if loading}
    <div
      role="status"
      class="flex items-center justify-center gap-2 py-16 text-sm text-muted-foreground"
    >
      <Loader2 class="size-5 animate-spin" />Loading…
    </div>
  {:else if flows.length === 0}
    <div class="rounded-lg border py-12 text-center">
      <Zap class="mx-auto mb-3 size-6 text-muted-foreground" />
      <h2 class="text-sm font-medium">No flows</h2>
      <p class="mt-1 text-sm text-muted-foreground">Add actions to run on an event or schedule.</p>
    </div>
  {:else}
    <div class="divide-y rounded-lg border">
      {#each flows as flow (flow.id)}
        <div>
          <div class="p-3 sm:p-4">
            <div class="flex flex-col gap-4 lg:flex-row lg:items-start lg:justify-between">
              <div class="flex min-w-0 items-start gap-3">
                <div
                  class="flex size-10 items-center justify-center rounded-lg {flow.enabled
                    ? 'bg-primary/10'
                    : 'bg-muted'}"
                >
                  <Zap class="size-5 {flow.enabled ? 'text-primary' : 'text-muted-foreground'}" />
                </div>
                <div class="min-w-0">
                  <div class="flex flex-wrap items-center gap-2">
                    <p class="break-all text-sm font-medium">{flow.name}</p>
                    <Badge variant={flow.enabled ? "default" : "secondary"} class="text-[10px]">
                      {flow.enabled ? "Active" : "Disabled"}
                    </Badge>
                  </div>
                  <div class="mt-1 flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
                    <Badge variant="outline" class="text-[10px]">
                      {triggerLabel(flow.trigger_type)}
                    </Badge>
                    <span class="break-all font-mono">{triggerSummary(flow)}</span>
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
              <div class="flex flex-wrap items-center gap-2">
                <Switch.Root
                  aria-label={`Enable ${flow.name}`}
                  checked={flow.enabled}
                  disabled={updating !== null}
                  onCheckedChange={() => toggleEnabled(flow)}
                />
                <Button variant="outline" size="sm" onclick={() => openRuns(flow)}>
                  <Activity class="mr-1.5 size-3" />
                  Runs
                </Button>
                <Button variant="outline" size="sm" onclick={() => openEdit(flow)}>Edit</Button>
                <Button
                  variant="outline"
                  size="sm"
                  class="text-destructive hover:text-destructive"
                  onclick={() => {
                    deleteError = "";
                    deleteTarget = flow;
                  }}
                >
                  Delete
                </Button>
              </div>
            </div>
          </div>
        </div>
      {/each}
    </div>
    <p class="text-xs text-muted-foreground">
      {flows.length}
      {flows.length === 1 ? "flow" : "flows"}
    </p>
  {/if}
</div>

<Dialog.Root
  open={showCreate}
  onOpenChange={(open) => {
    if (!creating) showCreate = open;
  }}
>
  <Dialog.Content class="sm:max-w-2xl">
    <Dialog.Header>
      <Dialog.Title>{editingFlow ? "Edit flow" : "Create flow"}</Dialog.Title>
    </Dialog.Header>
    <form
      onsubmit={(e) => {
        e.preventDefault();
        handleCreate();
      }}
    >
      <Dialog.Body>
        <fieldset disabled={creating} class="min-w-0 space-y-4">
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
              <Select.Trigger aria-label="Trigger type" class="w-full">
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
                <Select.Trigger aria-label="Trigger event" class="w-full">
                  {triggerEvent || "Select event"}
                </Select.Trigger>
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
                  Minute, hour, day, month, weekday (0 = Sunday). Use a number, * or */n in each
                  field. Example: 0 9 * * * runs daily at 09:00.
                </p>
                {#if runtimeLoading}<p role="status" class="text-xs text-muted-foreground">
                    Checking scheduler…
                  </p>
                {:else if !scheduleRuntimeActive}<p class="text-xs text-muted-foreground">
                    Scheduler status unavailable. You can save this flow; scheduled runs need an
                    active worker.
                  </p>{/if}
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
              <p class="py-4 text-center text-xs text-muted-foreground">No steps yet.</p>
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
                        aria-label={`Remove step ${index + 1}`}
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
                        <Select.Trigger aria-label={`Action for step ${index + 1}`} class="w-full">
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

                      {#if step.conditions?.length}
                        <p class="text-xs text-muted-foreground">
                          Runs when: {step.conditions
                            .map(
                              (condition) =>
                                `${condition.field} ${condition.op || "="} ${condition.value}`,
                            )
                            .join("; ")}
                        </p>
                      {/if}
                      {#if step.type === "http_request"}
                        <div class="grid gap-2 sm:grid-cols-[9rem_1fr]">
                          <label class="block space-y-1">
                            <span class="text-xs font-medium">HTTP method</span><Input
                              aria-label="HTTP method"
                              placeholder="POST"
                              value={(step.config.method as string) ?? "POST"}
                              oninput={(e) =>
                                updateStepConfig(
                                  index,
                                  "method",
                                  (e.target as HTMLInputElement).value,
                                )}
                            />
                          </label>
                          <label class="block space-y-1">
                            <span class="text-xs font-medium">Request URL</span><Input
                              aria-label="Request URL"
                              placeholder="https://example.com/hooks/publish"
                              value={(step.config.url as string) ?? ""}
                              oninput={(e) =>
                                updateStepConfig(index, "url", (e.target as HTMLInputElement).value)}
                            />
                          </label>
                        </div>
                        <label class="block space-y-1">
                          <span class="text-xs font-medium">Request body</span><textarea
                            rows="4"
                            class="w-full rounded-md border border-input bg-background px-3 py-2 font-mono text-sm ring-offset-background placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                            aria-label="Request body"
                            placeholder={'{"entry":"{{entry.slug}}"}'}
                            value={(step.config.body as string) ?? ""}
                            oninput={(e) =>
                              updateStepConfig(
                                index,
                                "body",
                                (e.target as HTMLTextAreaElement).value,
                              )}></textarea>
                        </label>
                      {:else if step.type === "send_email"}
                        <label class="block space-y-1">
                          <span class="text-xs font-medium">Recipient email</span><Input
                            aria-label="Recipient email"
                            placeholder="Recipient email"
                            value={(step.config.to as string) ?? ""}
                            oninput={(e) =>
                              updateStepConfig(index, "to", (e.target as HTMLInputElement).value)}
                          />
                        </label>
                        <label class="block space-y-1">
                          <span class="text-xs font-medium">Subject</span><Input
                            aria-label="Subject"
                            placeholder="Subject"
                            value={(step.config.subject as string) ?? ""}
                            oninput={(e) =>
                              updateStepConfig(
                                index,
                                "subject",
                                (e.target as HTMLInputElement).value,
                              )}
                          />
                        </label>
                        <label class="block space-y-1">
                          <span class="text-xs font-medium">Plain text body</span><textarea
                            rows="3"
                            class="w-full rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                            aria-label="Plain text body"
                            placeholder="Plain text body"
                            value={(step.config.text as string) ?? ""}
                            oninput={(e) =>
                              updateStepConfig(
                                index,
                                "text",
                                (e.target as HTMLTextAreaElement).value,
                              )}></textarea>
                        </label>
                        <label class="block space-y-1">
                          <span class="text-xs font-medium">HTML body (optional)</span><textarea
                            rows="4"
                            class="w-full rounded-md border border-input bg-background px-3 py-2 font-mono text-sm ring-offset-background placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                            aria-label="HTML body (optional)"
                            placeholder="<p>Optional HTML body</p>"
                            value={(step.config.html as string) ?? ""}
                            oninput={(e) =>
                              updateStepConfig(
                                index,
                                "html",
                                (e.target as HTMLTextAreaElement).value,
                              )}></textarea>
                        </label>
                      {:else}
                        {#if step.type === "log"}
                          <label class="block space-y-1">
                            <span class="text-xs font-medium">Log message</span><Input
                              aria-label="Log message"
                              placeholder="Log message"
                              value={(step.config.message as string) ?? ""}
                              oninput={(e) =>
                                updateStepConfig(
                                  index,
                                  "message",
                                  (e.target as HTMLInputElement).value,
                                )}
                            />
                          </label>
                        {:else}
                          {#each stepTypeDef(step.type)?.config_fields ?? [] as field (field.key)}
                            <div class="space-y-2">
                              {#if field.type === "boolean"}
                                <label
                                  class="flex items-center justify-between rounded-md border p-3"
                                >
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
            <Switch.Root aria-label="Enabled" bind:checked={flowEnabled} />
          </div>
        </fieldset>
        {#if editorError}<p role="alert" class="text-sm text-destructive">{editorError}</p>{/if}
        {#if createDisabledReason}
          <p class="text-xs text-muted-foreground">{createDisabledReason}</p>
        {/if}
      </Dialog.Body>

      <Dialog.Footer>
        <Button
          variant="outline"
          type="button"
          disabled={creating}
          onclick={() => (showCreate = false)}
        >
          Cancel
        </Button>
        <Button type="submit" disabled={creating || Boolean(createDisabledReason)}>
          {#if creating}
            <Loader2 class="mr-2 size-4 animate-spin" />
            Saving
          {:else}
            {editingFlow ? "Save changes" : "Create flow"}
          {/if}
        </Button>
      </Dialog.Footer>
    </form>
  </Dialog.Content>
</Dialog.Root>

<Dialog.Root bind:open={showRuns}>
  <Dialog.Content
    class="h-[min(44rem,calc(100dvh-2rem))] sm:max-w-3xl"
  >
    <Dialog.Header class="min-w-0 shrink-0 pr-8 break-words [overflow-wrap:anywhere]">
      <Dialog.Title>Execution history</Dialog.Title>
      <Dialog.Description>{runsTarget?.name ?? "Flow"}</Dialog.Description>
    </Dialog.Header>
    <Dialog.Body>
      <div class="min-h-0 min-w-0 flex-1" aria-busy={runsLoading}>
        {#if runsLoading}
          <div
            role="status"
            class="flex items-center justify-center gap-2 py-8 text-sm text-muted-foreground"
          >
            <Loader2 class="size-5 animate-spin" />Loading…
          </div>
        {:else if runsError}
          <div role="alert" class="space-y-3 py-8 text-center">
            <p class="text-sm text-destructive">{runsError}</p>
            <Button variant="outline" onclick={() => loadRuns()}>Retry</Button>
          </div>
        {:else if runs.length === 0}
          <p class="py-8 text-center text-sm text-muted-foreground">No runs yet.</p>
        {:else}
          <div class="min-w-0 space-y-2">
            {#each runs as run (run.id)}
              <button
                type="button"
                class="w-full min-w-0 rounded-lg border p-3 text-left [overflow-wrap:anywhere] transition-colors hover:bg-muted/40"
                onclick={() => openRunDetail(run)}
              >
                <div class="flex flex-wrap items-center justify-between gap-3">
                  <div class="flex items-center gap-2">
                    {#if run.status === "success" || run.status === "completed"}
                      <CheckCircle class="size-4 text-green-600" />
                    {:else if run.status === "failed"}
                      <XCircle class="size-4 text-destructive" />
                    {:else}
                      <Loader2 class="size-4 animate-spin text-primary" />
                    {/if}
                    <Badge
                      variant={run.status === "success" || run.status === "completed"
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
                  <p class="mt-2 line-clamp-2 text-xs text-destructive">{run.error}</p>
                {/if}
              </button>
            {/each}
          </div>
        {/if}
      </div>
      {#if !runsError}
        <AutomationHistoryPagination
          label="Runs"
          page={runsPage}
          limit={runsLimit}
          total={runsTotal}
          loading={runsLoading}
          onPageChange={(page) => loadRuns(page)}
          onLimitChange={(limit) => loadRuns(1, limit)}
        />
      {/if}
    </Dialog.Body>
    <Dialog.Footer class="shrink-0">
      <Button variant="outline" disabled={runsLoading} onclick={() => loadRuns(1)}>Refresh</Button>
      <Button variant="outline" onclick={() => (showRuns = false)}>Close</Button>
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>

<Dialog.Root bind:open={showRunDetail}>
  <Dialog.Content
    class="sm:max-w-3xl"
  >
    <Dialog.Header class="min-w-0 shrink-0 pr-8 break-words [overflow-wrap:anywhere]">
      <Dialog.Title>Run details</Dialog.Title>
      <Dialog.Description>
        {runDetail ? `${runDetail.status} · ${formatDate(runDetail.started_at)}` : "Flow run"}
      </Dialog.Description>
    </Dialog.Header>
    <Dialog.Body>
      {#if runDetail}
        <div
          class="min-h-0 min-w-0 space-y-4 [overflow-wrap:anywhere]"
        >
          <div class="grid min-w-0 gap-3 break-words sm:grid-cols-3">
            <div class="min-w-0">
              <p class="text-xs text-muted-foreground">Status</p>
              <p class="text-sm font-medium">{runDetail.status}</p>
            </div>
            <div class="min-w-0">
              <p class="text-xs text-muted-foreground">Started</p>
              <p class="text-sm font-medium">{formatDate(runDetail.started_at)}</p>
            </div>
            <div class="min-w-0">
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

          <div class="min-w-0 space-y-2">
            <p class="text-sm font-medium">Trigger data</p>
            <!-- svelte-ignore a11y_no_noninteractive_tabindex (Keyboard users need to scroll payloads.) -->
            <pre
              tabindex="0"
              role="region"
              aria-label="Trigger data"
              class="w-full min-w-0 max-w-full max-h-48 overflow-auto rounded-lg bg-muted p-3 font-mono text-xs">{JSON.stringify(
                runDetail.trigger_data,
                null,
                2,
              )}</pre>
          </div>

          <div class="min-w-0 space-y-2">
            <p class="text-sm font-medium">Step log</p>
            <!-- svelte-ignore a11y_no_noninteractive_tabindex (Keyboard users need to scroll payloads.) -->
            <pre
              tabindex="0"
              role="region"
              aria-label="Step log"
              class="w-full min-w-0 max-w-full max-h-64 overflow-auto rounded-lg bg-muted p-3 font-mono text-xs">{JSON.stringify(
                runDetail.steps_log,
                null,
                2,
              )}</pre>
          </div>
        </div>
      {/if}
    </Dialog.Body>
    <Dialog.Footer class="shrink-0">
      <Button variant="outline" onclick={() => (showRunDetail = false)}>Close</Button>
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>

<AlertDialog.Root
  open={deleteTarget !== null}
  onOpenChange={(open) => {
    if (!open && !deleting) deleteTarget = null;
  }}
>
  <AlertDialog.Content>
    <AlertDialog.Header>
      <AlertDialog.Title>Delete flow</AlertDialog.Title>
    </AlertDialog.Header>
    <AlertDialog.Body>
      <AlertDialog.Description>
          Delete “{deleteTarget?.name}”? This also removes its run history.
        </AlertDialog.Description>
      {#if deleteError}<p role="alert" class="text-sm text-destructive">{deleteError}</p>{/if}
    </AlertDialog.Body>
    <AlertDialog.Footer>
      <AlertDialog.Cancel disabled={deleting}>Cancel</AlertDialog.Cancel><Button
        variant="destructive"
        disabled={deleting}
        onclick={confirmDelete}
      >
        {deleting ? "Deleting…" : "Delete"}
      </Button>
    </AlertDialog.Footer>
  </AlertDialog.Content>
</AlertDialog.Root>
