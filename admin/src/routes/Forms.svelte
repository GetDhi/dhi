<script lang="ts">
  import { app } from "$lib/stores/app.svelte";
  import { toast } from "$lib/stores/toast.svelte";
  import { navigate } from "$lib/router";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  import { Badge } from "$lib/components/ui/badge";
  import { Separator } from "$lib/components/ui/separator";
  import * as Card from "$lib/components/ui/card";
  import * as Tabs from "$lib/components/ui/tabs";
  import * as Dialog from "$lib/components/ui/dialog";
  import * as Switch from "$lib/components/ui/switch";
  import * as Select from "$lib/components/ui/select";
  import {
    FileText,
    Plus,
    Settings,
    Eye,
    Mail,
    Code,
    Copy,
    ExternalLink,
    Inbox,
    CheckCircle,
    XCircle,
    Clock,
    Shield,
    Loader2,
    Trash2,
    ArrowRight,
    AlertTriangle,
    GripVertical,
    Type,
    Hash,
    ToggleLeft,
    AtSign,
    ListChecks,
    X,
  } from "@lucide/svelte";

  let activeTab = $state("forms");

  // --- Form Collections ---
  interface FormConfig {
    collectionName: string;
    collectionLabel: string;
    enabled: boolean;
    successMessage: string;
    redirectUrl: string;
    emailNotifications: boolean;
    notifyEmails: string;
    captchaEnabled: boolean;
    captchaProvider: string;
    captchaSiteKey: string;
    captchaSecretKey: string;
  }

  let formConfigs = $state<FormConfig[]>([
    {
      collectionName: "contact_submissions",
      collectionLabel: "Contact Submissions",
      enabled: true,
      successMessage: "Thanks for reaching out! We'll get back to you soon.",
      redirectUrl: "",
      emailNotifications: true,
      notifyEmails: "admin@example.com",
      captchaEnabled: true,
      captchaProvider: "recaptcha",
      captchaSiteKey: "",
      captchaSecretKey: "",
    },
    {
      collectionName: "feedback",
      collectionLabel: "Feedback",
      enabled: false,
      successMessage: "Thank you for your feedback!",
      redirectUrl: "/thank-you",
      emailNotifications: false,
      notifyEmails: "",
      captchaEnabled: false,
      captchaProvider: "recaptcha",
      captchaSiteKey: "",
      captchaSecretKey: "",
    },
  ]);

  let editingForm = $state<FormConfig | null>(null);
  let showFormDialog = $state(false);
  let savingForm = $state(false);

  function openFormEditor(form: FormConfig) {
    editingForm = { ...form };
    showFormDialog = true;
  }

  async function saveFormConfig() {
    if (!editingForm) return;
    savingForm = true;
    await new Promise((r) => setTimeout(r, 500));
    const idx = formConfigs.findIndex((f) => f.collectionName === editingForm!.collectionName);
    if (idx >= 0) formConfigs[idx] = { ...editingForm };
    savingForm = false;
    showFormDialog = false;
    editingForm = null;
    toast.success("Form configuration saved");
  }

  // --- Create new form dialog ---
  let showCreateForm = $state(false);
  let newFormCollection = $state("");
  let newFormLabel = $state("");

  function createForm() {
    if (!newFormCollection || !newFormLabel) return;
    formConfigs = [
      ...formConfigs,
      {
        collectionName: newFormCollection,
        collectionLabel: newFormLabel,
        enabled: false,
        successMessage: "Thank you for your submission!",
        redirectUrl: "",
        emailNotifications: false,
        notifyEmails: "",
        captchaEnabled: false,
        captchaProvider: "recaptcha",
        captchaSiteKey: "",
        captchaSecretKey: "",
      },
    ];
    showCreateForm = false;
    newFormCollection = "";
    newFormLabel = "";
    toast.success("Form created. Configure it to enable public submissions.");
  }

  // --- Submissions ---
  interface Submission {
    id: string;
    formName: string;
    formLabel: string;
    data: Record<string, string>;
    status: "new" | "reviewed" | "spam";
    submittedAt: string;
    ip: string;
  }

  let submissions = $state<Submission[]>([
    {
      id: "sub-1",
      formName: "contact_submissions",
      formLabel: "Contact Submissions",
      data: { name: "Alice Smith", email: "alice@example.com", message: "I'd love to learn more about your platform." },
      status: "new",
      submittedAt: new Date(Date.now() - 3600000).toISOString(),
      ip: "203.0.113.42",
    },
    {
      id: "sub-2",
      formName: "contact_submissions",
      formLabel: "Contact Submissions",
      data: { name: "Bob Jones", email: "bob@example.com", message: "Is there an enterprise plan available?" },
      status: "reviewed",
      submittedAt: new Date(Date.now() - 86400000).toISOString(),
      ip: "198.51.100.17",
    },
    {
      id: "sub-3",
      formName: "feedback",
      formLabel: "Feedback",
      data: { rating: "5", comment: "Great tool! Very intuitive." },
      status: "new",
      submittedAt: new Date(Date.now() - 172800000).toISOString(),
      ip: "192.0.2.88",
    },
    {
      id: "sub-4",
      formName: "contact_submissions",
      formLabel: "Contact Submissions",
      data: { name: "Sp4m Bot", email: "spam@spam.xyz", message: "Buy cheap watches!!!" },
      status: "spam",
      submittedAt: new Date(Date.now() - 259200000).toISOString(),
      ip: "10.0.0.1",
    },
  ]);

  let submissionFilter = $state("all");
  let selectedSubmission = $state<Submission | null>(null);
  let showSubmissionDetail = $state(false);

  let filteredSubmissions = $derived(
    submissionFilter === "all"
      ? submissions
      : submissions.filter((s) => s.status === submissionFilter),
  );

  let submissionCounts = $derived({
    all: submissions.length,
    new: submissions.filter((s) => s.status === "new").length,
    reviewed: submissions.filter((s) => s.status === "reviewed").length,
    spam: submissions.filter((s) => s.status === "spam").length,
  });

  function markSubmission(id: string, status: "reviewed" | "spam") {
    const idx = submissions.findIndex((s) => s.id === id);
    if (idx >= 0) {
      submissions[idx].status = status;
      if (selectedSubmission?.id === id) selectedSubmission.status = status;
    }
  }

  function deleteSubmission(id: string) {
    submissions = submissions.filter((s) => s.id !== id);
    if (selectedSubmission?.id === id) {
      showSubmissionDetail = false;
      selectedSubmission = null;
    }
    toast.success("Submission deleted");
  }

  // --- Embed Code Generator ---
  let showEmbed = $state(false);
  let embedForm = $state("");
  let embedFormat = $state("html");

  function getEmbedCode(formName: string, format: string): string {
    const apiUrl = `${window.location.origin}/api/spaces/${app.currentSpace?.slug ?? "my-space"}/forms/${formName}/submit`;

    if (format === "html") {
      return `<form action="${apiUrl}" method="POST">
  <label for="name">Name</label>
  <input type="text" id="name" name="name" required />

  <label for="email">Email</label>
  <input type="email" id="email" name="email" required />

  <label for="message">Message</label>
  <textarea id="message" name="message" required></textarea>

  <button type="submit">Submit</button>
</form>`;
    }

    return `<iframe
  src="${window.location.origin}/admin/forms/embed/${formName}"
  width="100%"
  height="500"
  frameborder="0"
  title="${formName} form"
></iframe>`;
  }

  let embedCode = $derived(getEmbedCode(embedForm, embedFormat));

  function formatDate(iso: string) {
    return new Date(iso).toLocaleDateString("en-US", {
      month: "short",
      day: "numeric",
      year: "numeric",
      hour: "2-digit",
      minute: "2-digit",
    });
  }

  function statusIcon(status: string) {
    switch (status) {
      case "new": return Clock;
      case "reviewed": return CheckCircle;
      case "spam": return AlertTriangle;
      default: return Clock;
    }
  }

  function statusColor(status: string) {
    switch (status) {
      case "new": return "default";
      case "reviewed": return "secondary";
      case "spam": return "destructive";
      default: return "secondary" as const;
    }
  }

  // --- Form Builder ---
  interface FormField {
    id: string;
    name: string;
    label: string;
    type: "text" | "email" | "number" | "textarea" | "select" | "checkbox";
    required: boolean;
    placeholder: string;
    options: string[]; // for select type
  }

  const FIELD_TYPES: { value: FormField["type"]; label: string; icon: typeof Type }[] = [
    { value: "text", label: "Text", icon: Type },
    { value: "email", label: "Email", icon: AtSign },
    { value: "number", label: "Number", icon: Hash },
    { value: "textarea", label: "Text Area", icon: FileText },
    { value: "select", label: "Select", icon: ListChecks },
    { value: "checkbox", label: "Checkbox", icon: ToggleLeft },
  ];

  let showFormBuilder = $state(false);
  let builderFormName = $state("");
  let builderFields = $state<FormField[]>([]);
  let draggingFieldId = $state<string | null>(null);
  let dragOverFieldId = $state<string | null>(null);
  let editingFieldId = $state<string | null>(null);

  function openFormBuilder(formName: string) {
    builderFormName = formName;
    const form = formConfigs.find((f) => f.collectionName === formName);
    // Initialize with some default fields based on the form
    builderFields = formName === "contact_submissions"
      ? [
          { id: "f1", name: "name", label: "Name", type: "text", required: true, placeholder: "Your name", options: [] },
          { id: "f2", name: "email", label: "Email", type: "email", required: true, placeholder: "you@example.com", options: [] },
          { id: "f3", name: "message", label: "Message", type: "textarea", required: true, placeholder: "How can we help?", options: [] },
        ]
      : [
          { id: "f1", name: "rating", label: "Rating", type: "select", required: true, placeholder: "", options: ["1", "2", "3", "4", "5"] },
          { id: "f2", name: "comment", label: "Comment", type: "textarea", required: false, placeholder: "Tell us more...", options: [] },
        ];
    editingFieldId = null;
    showFormBuilder = true;
  }

  function addBuilderField() {
    const id = `f${Date.now()}`;
    builderFields = [
      ...builderFields,
      { id, name: "", label: "New Field", type: "text", required: false, placeholder: "", options: [] },
    ];
    editingFieldId = id;
  }

  function removeBuilderField(id: string) {
    builderFields = builderFields.filter((f) => f.id !== id);
    if (editingFieldId === id) editingFieldId = null;
  }

  function handleFieldDragStart(id: string) {
    draggingFieldId = id;
  }

  function handleFieldDragOver(e: DragEvent, id: string) {
    e.preventDefault();
    if (draggingFieldId && draggingFieldId !== id) {
      dragOverFieldId = id;
    }
  }

  function handleFieldDrop(targetId: string) {
    if (!draggingFieldId || draggingFieldId === targetId) {
      draggingFieldId = null;
      dragOverFieldId = null;
      return;
    }
    const fromIdx = builderFields.findIndex((f) => f.id === draggingFieldId);
    const toIdx = builderFields.findIndex((f) => f.id === targetId);
    if (fromIdx < 0 || toIdx < 0) return;
    const updated = [...builderFields];
    const [moved] = updated.splice(fromIdx, 1);
    updated.splice(toIdx, 0, moved);
    builderFields = updated;
    draggingFieldId = null;
    dragOverFieldId = null;
  }

  function saveFormSchema() {
    // Auto-set name from label if empty
    for (const f of builderFields) {
      if (!f.name && f.label) {
        f.name = f.label.toLowerCase().replace(/\s+/g, "_").replace(/[^a-z0-9_]/g, "");
      }
    }
    showFormBuilder = false;
    toast.success("Form schema saved");
  }
</script>

<div class="space-y-6">
  <div class="flex items-center justify-between">
    <div>
      <h1 class="text-2xl font-semibold tracking-tight">Forms</h1>
      <p class="text-sm text-muted-foreground">
        Accept public submissions and manage form responses
      </p>
    </div>
    <Button onclick={() => (showCreateForm = true)}>
      <Plus class="mr-2 size-4" />
      New form
    </Button>
  </div>

  <Tabs.Root bind:value={activeTab}>
    <Tabs.List>
      <Tabs.Trigger value="forms">Form Endpoints</Tabs.Trigger>
      <Tabs.Trigger value="submissions">
        Submissions
        {#if submissionCounts.new > 0}
          <Badge variant="default" class="ml-1.5 text-[10px]">{submissionCounts.new}</Badge>
        {/if}
      </Tabs.Trigger>
    </Tabs.List>

    <!-- Form endpoints -->
    <Tabs.Content value="forms" class="space-y-4 pt-4">
      {#if formConfigs.length === 0}
        <Card.Root>
          <Card.Content class="flex flex-col items-center justify-center py-16">
            <Inbox class="mb-4 size-12 text-muted-foreground/50" />
            <h2 class="mb-1 text-lg font-semibold">No forms yet</h2>
            <p class="mb-4 text-sm text-muted-foreground">
              Enable public submissions on a collection to accept form data.
            </p>
            <Button onclick={() => (showCreateForm = true)}>
              <Plus class="mr-2 size-4" />
              Create a form
            </Button>
          </Card.Content>
        </Card.Root>
      {:else}
        <div class="space-y-3">
          {#each formConfigs as form}
            <Card.Root>
              <Card.Content class="flex items-center justify-between py-4">
                <div class="flex items-center gap-4">
                  <div class="flex size-10 items-center justify-center rounded-lg {form.enabled ? 'bg-green-500/10' : 'bg-muted'}">
                    <FileText class="size-5 {form.enabled ? 'text-green-600' : 'text-muted-foreground'}" />
                  </div>
                  <div>
                    <div class="flex items-center gap-2">
                      <p class="font-medium">{form.collectionLabel}</p>
                      <Badge variant={form.enabled ? "default" : "secondary"} class="text-[10px]">
                        {form.enabled ? "Active" : "Disabled"}
                      </Badge>
                    </div>
                    <p class="text-xs text-muted-foreground font-mono">
                      /api/spaces/{app.currentSpace?.slug ?? "..."}/forms/{form.collectionName}/submit
                    </p>
                  </div>
                </div>
                <div class="flex items-center gap-2">
                  {#if form.captchaEnabled}
                    <Badge variant="outline" class="text-[10px]">
                      <Shield class="mr-1 size-3" />
                      CAPTCHA
                    </Badge>
                  {/if}
                  {#if form.emailNotifications}
                    <Badge variant="outline" class="text-[10px]">
                      <Mail class="mr-1 size-3" />
                      Notify
                    </Badge>
                  {/if}
                  <Button
                    variant="outline"
                    size="sm"
                    onclick={() => openFormBuilder(form.collectionName)}
                  >
                    <ListChecks class="mr-1 size-3" />
                    Fields
                  </Button>
                  <Button
                    variant="outline"
                    size="sm"
                    onclick={() => {
                      embedForm = form.collectionName;
                      showEmbed = true;
                    }}
                  >
                    <Code class="mr-1 size-3" />
                    Embed
                  </Button>
                  <Button
                    variant="outline"
                    size="sm"
                    onclick={() => openFormEditor(form)}
                  >
                    <Settings class="size-4" />
                  </Button>
                </div>
              </Card.Content>
            </Card.Root>
          {/each}
        </div>
      {/if}
    </Tabs.Content>

    <!-- Submissions -->
    <Tabs.Content value="submissions" class="space-y-4 pt-4">
      <div class="flex items-center gap-2">
        {#each (["all", "new", "reviewed", "spam"] as const) as filter}
          <button
            class="rounded-full px-3 py-1 text-xs transition-colors {submissionFilter === filter ? 'bg-primary text-primary-foreground' : 'bg-muted text-muted-foreground hover:bg-muted/80'}"
            onclick={() => (submissionFilter = filter)}
          >
            {filter.charAt(0).toUpperCase() + filter.slice(1)}
            ({submissionCounts[filter]})
          </button>
        {/each}
      </div>

      {#if filteredSubmissions.length === 0}
        <Card.Root>
          <Card.Content class="flex flex-col items-center justify-center py-12">
            <Inbox class="mb-3 size-10 text-muted-foreground/50" />
            <p class="text-sm text-muted-foreground">No submissions</p>
          </Card.Content>
        </Card.Root>
      {:else}
        <div class="space-y-2">
          {#each filteredSubmissions as submission}
            {@const StatusIcon = statusIcon(submission.status)}
            <button
              class="w-full text-left"
              onclick={() => {
                selectedSubmission = submission;
                showSubmissionDetail = true;
              }}
            >
              <Card.Root class="transition-colors hover:bg-muted/50">
                <Card.Content class="flex items-center justify-between py-3">
                  <div class="flex items-center gap-3">
                    <StatusIcon class="size-4 {submission.status === 'new' ? 'text-blue-500' : submission.status === 'spam' ? 'text-destructive' : 'text-muted-foreground'}" />
                    <div>
                      <div class="flex items-center gap-2">
                        <p class="text-sm font-medium">
                          {Object.values(submission.data)[0] ?? "Submission"}
                        </p>
                        <Badge variant={statusColor(submission.status)} class="text-[10px]">
                          {submission.status}
                        </Badge>
                      </div>
                      <p class="text-xs text-muted-foreground">
                        {submission.formLabel} &middot; {formatDate(submission.submittedAt)}
                      </p>
                    </div>
                  </div>
                  <ArrowRight class="size-4 text-muted-foreground" />
                </Card.Content>
              </Card.Root>
            </button>
          {/each}
        </div>
      {/if}
    </Tabs.Content>
  </Tabs.Root>
</div>

<!-- Form Configuration Dialog -->
<Dialog.Root bind:open={showFormDialog} onOpenChange={(open) => { if (!open) editingForm = null; }}>
  <Dialog.Content class="sm:max-w-lg max-h-[85vh] overflow-y-auto">
    {#if editingForm}
      <Dialog.Header>
        <Dialog.Title>Configure {editingForm.collectionLabel}</Dialog.Title>
        <Dialog.Description>
          Set up public submission handling for this form.
        </Dialog.Description>
      </Dialog.Header>
      <form
        onsubmit={(e) => { e.preventDefault(); saveFormConfig(); }}
        class="space-y-5"
      >
        <!-- Enable/Disable -->
        <div class="flex items-center justify-between">
          <div>
            <label for="form-enabled" class="text-sm font-medium">Accept submissions</label>
            <p class="text-xs text-muted-foreground">Enable the public API endpoint</p>
          </div>
          <Switch.Root id="form-enabled" bind:checked={editingForm.enabled} />
        </div>

        <Separator />

        <!-- Success message -->
        <div class="space-y-2">
          <label for="success-msg" class="text-sm font-medium">Success message</label>
          <Input
            id="success-msg"
            placeholder="Thank you for your submission!"
            bind:value={editingForm.successMessage}
          />
        </div>

        <!-- Redirect URL -->
        <div class="space-y-2">
          <label for="redirect-url" class="text-sm font-medium">Redirect URL (optional)</label>
          <Input
            id="redirect-url"
            placeholder="https://example.com/thank-you"
            bind:value={editingForm.redirectUrl}
          />
          <p class="text-xs text-muted-foreground">
            Redirect users after successful submission. Leave blank to show the success message.
          </p>
        </div>

        <Separator />

        <!-- Email notifications -->
        <div class="space-y-3">
          <div class="flex items-center justify-between">
            <div>
              <label for="form-notify" class="text-sm font-medium">Email notifications</label>
              <p class="text-xs text-muted-foreground">Get notified of new submissions</p>
            </div>
            <Switch.Root id="form-notify" bind:checked={editingForm.emailNotifications} />
          </div>
          {#if editingForm.emailNotifications}
            <div class="space-y-2">
              <label for="notify-emails" class="text-sm font-medium">Notification emails</label>
              <Input
                id="notify-emails"
                placeholder="admin@example.com, team@example.com"
                bind:value={editingForm.notifyEmails}
              />
              <p class="text-xs text-muted-foreground">Comma-separated list of email addresses</p>
            </div>
          {/if}
        </div>

        <Separator />

        <!-- CAPTCHA -->
        <div class="space-y-3">
          <div class="flex items-center justify-between">
            <div>
              <label for="form-captcha" class="text-sm font-medium">CAPTCHA protection</label>
              <p class="text-xs text-muted-foreground">Prevent spam submissions</p>
            </div>
            <Switch.Root id="form-captcha" bind:checked={editingForm.captchaEnabled} />
          </div>
          {#if editingForm.captchaEnabled}
            <div class="space-y-3">
              <div class="space-y-2">
                <span class="text-sm font-medium">Provider</span>
                <Select.Root type="single" value={editingForm.captchaProvider} onValueChange={(v) => { if (v && editingForm) editingForm.captchaProvider = v; }}>
                  <Select.Trigger>
                    {editingForm.captchaProvider === "recaptcha" ? "Google reCAPTCHA" : editingForm.captchaProvider === "turnstile" ? "Cloudflare Turnstile" : "hCaptcha"}
                  </Select.Trigger>
                  <Select.Content>
                    <Select.Item value="recaptcha">Google reCAPTCHA v3</Select.Item>
                    <Select.Item value="turnstile">Cloudflare Turnstile</Select.Item>
                    <Select.Item value="hcaptcha">hCaptcha</Select.Item>
                  </Select.Content>
                </Select.Root>
              </div>
              <div class="space-y-2">
                <label for="captcha-site" class="text-sm font-medium">Site Key</label>
                <Input id="captcha-site" placeholder="Enter site key" bind:value={editingForm.captchaSiteKey} />
              </div>
              <div class="space-y-2">
                <label for="captcha-secret" class="text-sm font-medium">Secret Key</label>
                <Input id="captcha-secret" type="password" placeholder="Enter secret key" bind:value={editingForm.captchaSecretKey} />
              </div>
            </div>
          {/if}
        </div>

        <Dialog.Footer>
          <Button variant="outline" type="button" onclick={() => (showFormDialog = false)}>Cancel</Button>
          <Button type="submit" disabled={savingForm}>
            {#if savingForm}
              <Loader2 class="mr-2 size-4 animate-spin" />
            {/if}
            Save
          </Button>
        </Dialog.Footer>
      </form>
    {/if}
  </Dialog.Content>
</Dialog.Root>

<!-- Create Form Dialog -->
<Dialog.Root bind:open={showCreateForm}>
  <Dialog.Content class="sm:max-w-md">
    <Dialog.Header>
      <Dialog.Title>Create Form Endpoint</Dialog.Title>
      <Dialog.Description>
        Choose a collection to accept public submissions. A new API endpoint will be created.
      </Dialog.Description>
    </Dialog.Header>
    <form onsubmit={(e) => { e.preventDefault(); createForm(); }} class="space-y-4">
      <div class="space-y-2">
        <label for="form-label" class="text-sm font-medium">Form name</label>
        <Input id="form-label" placeholder="e.g. Contact Form" bind:value={newFormLabel} required />
      </div>
      <div class="space-y-2">
        <label for="form-collection" class="text-sm font-medium">Collection (API name)</label>
        <Input
          id="form-collection"
          placeholder="e.g. contact_submissions"
          bind:value={newFormCollection}
          class="font-mono"
          required
        />
        <p class="text-xs text-muted-foreground">
          Select an existing collection or this will create a new one.
        </p>
      </div>
      <Dialog.Footer>
        <Button variant="outline" type="button" onclick={() => (showCreateForm = false)}>Cancel</Button>
        <Button type="submit" disabled={!newFormLabel || !newFormCollection}>Create</Button>
      </Dialog.Footer>
    </form>
  </Dialog.Content>
</Dialog.Root>

<!-- Submission Detail Dialog -->
<Dialog.Root bind:open={showSubmissionDetail} onOpenChange={(open) => { if (!open) selectedSubmission = null; }}>
  <Dialog.Content class="sm:max-w-lg">
    {#if selectedSubmission}
      <Dialog.Header>
        <Dialog.Title>Submission Detail</Dialog.Title>
        <Dialog.Description>
          {selectedSubmission.formLabel} &middot; {formatDate(selectedSubmission.submittedAt)}
        </Dialog.Description>
      </Dialog.Header>

      <div class="space-y-4">
        <div class="flex items-center gap-2">
          <Badge variant={statusColor(selectedSubmission.status)}>
            {selectedSubmission.status}
          </Badge>
          <span class="text-xs text-muted-foreground">IP: {selectedSubmission.ip}</span>
        </div>

        <div class="rounded-lg border">
          {#each Object.entries(selectedSubmission.data) as [key, value], i}
            <div class="flex gap-4 px-4 py-3 {i > 0 ? 'border-t' : ''}">
              <span class="w-24 shrink-0 text-sm font-medium text-muted-foreground capitalize">
                {key.replace(/_/g, " ")}
              </span>
              <span class="text-sm">{value}</span>
            </div>
          {/each}
        </div>

        <div class="flex items-center gap-2">
          {#if selectedSubmission.status !== "reviewed"}
            <Button
              size="sm"
              onclick={() => markSubmission(selectedSubmission!.id, "reviewed")}
            >
              <CheckCircle class="mr-1 size-3" />
              Mark reviewed
            </Button>
          {/if}
          {#if selectedSubmission.status !== "spam"}
            <Button
              variant="outline"
              size="sm"
              onclick={() => markSubmission(selectedSubmission!.id, "spam")}
            >
              <AlertTriangle class="mr-1 size-3" />
              Mark as spam
            </Button>
          {/if}
          <Button
            variant="destructive"
            size="sm"
            onclick={() => deleteSubmission(selectedSubmission!.id)}
          >
            <Trash2 class="mr-1 size-3" />
            Delete
          </Button>
        </div>
      </div>
    {/if}
  </Dialog.Content>
</Dialog.Root>

<!-- Embed Code Dialog -->
<Dialog.Root bind:open={showEmbed}>
  <Dialog.Content class="sm:max-w-lg">
    <Dialog.Header>
      <Dialog.Title>Embed Form</Dialog.Title>
      <Dialog.Description>
        Copy the code below and paste it into your website.
      </Dialog.Description>
    </Dialog.Header>

    <div class="space-y-4">
      <div class="flex gap-2">
        <button
          class="rounded-md px-3 py-1.5 text-sm transition-colors {embedFormat === 'html' ? 'bg-primary text-primary-foreground' : 'bg-muted text-muted-foreground'}"
          onclick={() => (embedFormat = "html")}
        >
          HTML Form
        </button>
        <button
          class="rounded-md px-3 py-1.5 text-sm transition-colors {embedFormat === 'iframe' ? 'bg-primary text-primary-foreground' : 'bg-muted text-muted-foreground'}"
          onclick={() => (embedFormat = "iframe")}
        >
          iFrame
        </button>
      </div>

      <div class="relative">
        <pre class="max-h-64 overflow-auto rounded-lg bg-muted p-4 text-xs font-mono">{embedCode}</pre>
        <Button
          variant="outline"
          size="sm"
          class="absolute right-2 top-2"
          onclick={() => {
            navigator.clipboard.writeText(embedCode);
            toast.success("Code copied to clipboard");
          }}
        >
          <Copy class="size-3" />
        </Button>
      </div>

      <p class="text-xs text-muted-foreground">
        {#if embedFormat === "html"}
          Customize the form fields to match your collection schema. Submitted data will appear in the Submissions tab.
        {:else}
          The iframe will render a styled form that matches your site's theme settings.
        {/if}
      </p>
    </div>

    <Dialog.Footer>
      <Button variant="outline" onclick={() => (showEmbed = false)}>Close</Button>
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>

<!-- Form Builder Dialog -->
<Dialog.Root bind:open={showFormBuilder}>
  <Dialog.Content class="sm:max-w-xl max-h-[85vh] overflow-y-auto">
    <Dialog.Header>
      <Dialog.Title>Form Fields</Dialog.Title>
      <Dialog.Description>
        Add, remove, and reorder fields for this form. Drag to reorder.
      </Dialog.Description>
    </Dialog.Header>

    <div class="space-y-3">
      {#if builderFields.length === 0}
        <div class="flex flex-col items-center justify-center rounded-lg border border-dashed py-8">
          <ListChecks class="mb-2 size-8 text-muted-foreground/50" />
          <p class="text-sm text-muted-foreground">No fields yet. Add your first field.</p>
        </div>
      {:else}
        {#each builderFields as field (field.id)}
          <!-- svelte-ignore a11y_no_static_element_interactions -->
          <div
            class="rounded-lg border transition-all {dragOverFieldId === field.id ? 'ring-2 ring-primary' : ''} {editingFieldId === field.id ? 'bg-accent/30' : ''}"
            ondragover={(e) => handleFieldDragOver(e, field.id)}
            ondragleave={() => (dragOverFieldId = null)}
            ondrop={() => handleFieldDrop(field.id)}
          >
            <div class="flex items-center gap-2 px-3 py-2">
              <!-- svelte-ignore a11y_no_static_element_interactions -->
              <div
                class="cursor-grab text-muted-foreground active:cursor-grabbing"
                draggable="true"
                ondragstart={() => handleFieldDragStart(field.id)}
                ondragend={() => { draggingFieldId = null; dragOverFieldId = null; }}
              >
                <GripVertical class="size-4" />
              </div>

              {#if field.type === "email"}
                <AtSign class="size-4 text-muted-foreground" />
              {:else if field.type === "number"}
                <Hash class="size-4 text-muted-foreground" />
              {:else if field.type === "textarea"}
                <FileText class="size-4 text-muted-foreground" />
              {:else if field.type === "select"}
                <ListChecks class="size-4 text-muted-foreground" />
              {:else if field.type === "checkbox"}
                <ToggleLeft class="size-4 text-muted-foreground" />
              {:else}
                <Type class="size-4 text-muted-foreground" />
              {/if}

              <span class="flex-1 text-sm font-medium">{field.label || "Untitled"}</span>

              {#if field.required}
                <Badge variant="outline" class="text-[9px]">Required</Badge>
              {/if}
              <Badge variant="secondary" class="text-[9px]">{field.type}</Badge>

              <button
                class="rounded p-1 text-muted-foreground hover:bg-muted hover:text-foreground"
                onclick={() => (editingFieldId = editingFieldId === field.id ? null : field.id)}
              >
                <Settings class="size-3.5" />
              </button>
              <button
                class="rounded p-1 text-muted-foreground hover:bg-destructive/10 hover:text-destructive"
                onclick={() => removeBuilderField(field.id)}
              >
                <X class="size-3.5" />
              </button>
            </div>

            <!-- Expanded field editor -->
            {#if editingFieldId === field.id}
              <div class="space-y-3 border-t px-3 py-3">
                <div class="grid grid-cols-2 gap-3">
                  <div class="space-y-1">
                    <label for="fb-label-{field.id}" class="text-xs font-medium">Label</label>
                    <Input id="fb-label-{field.id}" bind:value={field.label} class="h-8 text-xs" placeholder="Field label" />
                  </div>
                  <div class="space-y-1">
                    <label for="fb-name-{field.id}" class="text-xs font-medium">API name</label>
                    <Input id="fb-name-{field.id}" bind:value={field.name} class="h-8 font-mono text-xs" placeholder="field_name" />
                  </div>
                </div>
                <div class="grid grid-cols-2 gap-3">
                  <div class="space-y-1">
                    <span class="text-xs font-medium">Type</span>
                    <Select.Root type="single" value={field.type} onValueChange={(v) => { if (v) field.type = v as FormField["type"]; }}>
                      <Select.Trigger class="h-8 text-xs">{FIELD_TYPES.find((t) => t.value === field.type)?.label ?? field.type}</Select.Trigger>
                      <Select.Content>
                        {#each FIELD_TYPES as ft}
                          <Select.Item value={ft.value}>{ft.label}</Select.Item>
                        {/each}
                      </Select.Content>
                    </Select.Root>
                  </div>
                  <div class="space-y-1">
                    <label for="fb-ph-{field.id}" class="text-xs font-medium">Placeholder</label>
                    <Input id="fb-ph-{field.id}" bind:value={field.placeholder} class="h-8 text-xs" placeholder="Placeholder text" />
                  </div>
                </div>
                <div class="flex items-center gap-3">
                  <div class="flex items-center gap-2">
                    <Switch.Root id="fb-req-{field.id}" bind:checked={field.required} />
                    <label for="fb-req-{field.id}" class="text-xs font-medium">Required</label>
                  </div>
                </div>
                {#if field.type === "select"}
                  <div class="space-y-1">
                    <label for="fb-opts-{field.id}" class="text-xs font-medium">Options (comma-separated)</label>
                    <Input
                      id="fb-opts-{field.id}"
                      value={field.options.join(", ")}
                      oninput={(e) => { field.options = e.currentTarget.value.split(",").map((s) => s.trim()).filter(Boolean); }}
                      class="h-8 text-xs"
                      placeholder="Option 1, Option 2, Option 3"
                    />
                  </div>
                {/if}
              </div>
            {/if}
          </div>
        {/each}
      {/if}

      <Button variant="outline" class="w-full" onclick={addBuilderField}>
        <Plus class="mr-2 size-4" />
        Add field
      </Button>
    </div>

    <Dialog.Footer>
      <Button variant="outline" onclick={() => (showFormBuilder = false)}>Cancel</Button>
      <Button onclick={saveFormSchema}>Save schema</Button>
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>
