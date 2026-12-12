<script lang="ts">
  import {
    formatDate as regionalFieldDate,
    formatDateTime as regionalFieldDateTime,
  } from "$lib/regional/index.svelte";
  import { formatDateTime as regionalFormatDateTime } from "$lib/regional/index.svelte";
  import { formsApi, type FormDefinition, type FormSubmission } from "$lib/api/forms";
  import { app } from "$lib/stores/app.svelte";
  import { toast } from "$lib/stores/toast.svelte";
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
    captchaSecretSet: boolean;
    fields: FormFieldSchema[];
    submissionCounts: {
      all: number;
      new: number;
      reviewed: number;
      spam: number;
    };
  }

  interface FormFieldSchema {
    name: string;
    label: string;
    type: string;
    required?: boolean;
    placeholder?: string;
    options?: string[];
  }

  let formConfigs = $state<FormConfig[]>([]);
  let formsLoading = $state(false);
  let formsError = $state("");
  let submissionsLoading = $state(false);
  let submissionsError = $state("");

  let editingForm = $state<FormConfig | null>(null);
  let showFormDialog = $state(false);
  let savingForm = $state(false);

  function openFormEditor(form: FormConfig) {
    editingForm = { ...form };
    showFormDialog = true;
  }

  async function saveFormConfig() {
    if (!editingForm || !app.currentSpace) return;
    savingForm = true;
    try {
      const response = await formsApi.updateConfig(
        app.currentSpace.slug,
        editingForm.collectionName,
        {
          enabled: editingForm.enabled,
          success_message: editingForm.successMessage,
          redirect_url: editingForm.redirectUrl,
          email_notifications: editingForm.emailNotifications,
          notify_emails: splitEmails(editingForm.notifyEmails),
          captcha_enabled: editingForm.captchaEnabled,
          captcha_provider: editingForm.captchaProvider,
          captcha_site_key: editingForm.captchaSiteKey,
          captcha_secret_key: editingForm.captchaSecretKey,
        },
      );
      upsertForm(mapDefinition(response.form));
      showFormDialog = false;
      editingForm = null;
      toast.success("Form configuration saved");
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to save form configuration");
    } finally {
      savingForm = false;
    }
  }

  let showCreateForm = $state(false);
  let newFormCollection = $state("");
  let newFormLabel = $state("");

  async function createForm() {
    if (!newFormCollection || !newFormLabel || !app.currentSpace) return;
    try {
      const response = await formsApi.create(app.currentSpace.slug, {
        collection_name: slugify(newFormCollection),
        collection_label: newFormLabel.trim(),
      });
      upsertForm(mapDefinition(response.form));
      showCreateForm = false;
      newFormCollection = "";
      newFormLabel = "";
      toast.success("Form created. Configure it to enable public submissions.");
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to create form");
    }
  }

  interface Submission {
    id: string;
    formName: string;
    formLabel: string;
    data: Record<string, unknown>;
    status: "new" | "reviewed" | "spam";
    submittedAt: string;
    ip: string;
  }

  let submissions = $state<Submission[]>([]);

  let submissionFilter = $state("all");
  let selectedSubmission = $state<Submission | null>(null);
  let showSubmissionDetail = $state(false);
  let mutatingSubmissionId = $state("");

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

  let currentSpaceSlug = $derived(app.currentSpace?.slug ?? "");

  $effect(() => {
    if (!currentSpaceSlug) return;
    void loadForms();
    void loadSubmissions();
  });

  async function loadForms() {
    if (!app.currentSpace) return;
    formsLoading = true;
    formsError = "";
    try {
      const response = await formsApi.list(app.currentSpace.slug);
      formConfigs = (response.forms ?? []).map(mapDefinition);
    } catch (err) {
      formConfigs = [];
      formsError = err instanceof Error ? err.message : "Failed to load forms";
    } finally {
      formsLoading = false;
    }
  }

  async function loadSubmissions() {
    if (!app.currentSpace) return;
    submissionsLoading = true;
    submissionsError = "";
    try {
      const response = await formsApi.listSubmissions(app.currentSpace.slug);
      submissions = (response.submissions ?? []).map(mapSubmission);
    } catch (err) {
      submissions = [];
      submissionsError = err instanceof Error ? err.message : "Failed to load submissions";
    } finally {
      submissionsLoading = false;
    }
  }

  async function markSubmission(id: string, status: "reviewed" | "spam") {
    if (!app.currentSpace) return;
    mutatingSubmissionId = id;
    try {
      const response = await formsApi.updateSubmissionStatus(app.currentSpace.slug, id, status);
      const next = mapSubmission(response.submission);
      submissions = submissions.map((submission) => (submission.id === id ? next : submission));
      if (selectedSubmission?.id === id) {
        selectedSubmission = next;
      }
      toast.success(
        status === "reviewed" ? "Submission marked reviewed" : "Submission marked as spam",
      );
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to update submission");
    } finally {
      mutatingSubmissionId = "";
    }
  }

  async function deleteSubmission(id: string) {
    if (!app.currentSpace) return;
    mutatingSubmissionId = id;
    try {
      await formsApi.deleteSubmission(app.currentSpace.slug, id);
      submissions = submissions.filter((submission) => submission.id !== id);
      if (selectedSubmission?.id === id) {
        showSubmissionDetail = false;
        selectedSubmission = null;
      }
      toast.success("Submission deleted");
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to delete submission");
    } finally {
      mutatingSubmissionId = "";
    }
  }

  let showEmbed = $state(false);
  let embedForm = $state("");
  let embedFormat = $state("html");

  let selectedEmbedForm = $derived(
    formConfigs.find((form) => form.collectionName === embedForm) ?? null,
  );

  function getEmbedCode(formName: string, format: string): string {
    const form = formConfigs.find((item) => item.collectionName === formName);
    const apiUrl = publicSubmitUrl(formName);
    const pageUrl = publicFormUrl(formName);
    if (!form) return "";

    if (format === "iframe") {
      return `<iframe
  src="${pageUrl}"
  width="100%"
  height="500"
  frameborder="0"
  title="${form.collectionLabel}"
></iframe>`;
    }

    const fields = form.fields.map((field) => renderEmbedField(field)).join("\n\n");
    const captcha = renderCaptchaSnippet(form);
    return `<form action="${apiUrl}" method="POST" data-dhi-form>
${fields}${captcha ? `\n\n${captcha}` : ""}

  <button type="submit">Submit</button>
  <p data-form-status aria-live="polite"></p>
</form>
<script>
  (function () {
    const form = document.currentScript.previousElementSibling;
    const regionalScript = document.createElement("script");
    regionalScript.src = ${JSON.stringify(window.location.origin + "/" + app.currentSpace?.slug + "/_themes/" + (app.currentSpace?.site?.theme.key || "default") + "/regional.js")};
    regionalScript.onload = async () => {
      const response = await fetch(${JSON.stringify(apiUrl.replace(/\/submit$/, ""))});
      if (response.ok) window.DhiRegional.enhanceDateInputs(form, (await response.json()).form.regional);
    };
    document.head.appendChild(regionalScript);
    const status = form.querySelector("[data-form-status]");
    form.addEventListener("submit", async function (event) {
      event.preventDefault();
      const response = await fetch(form.action, {
        method: "POST",
        body: new URLSearchParams(new FormData(form))
      });
      const payload = await response.json();
      if (!response.ok) {
        status.textContent = payload.error || "Submission failed";
        return;
      }
      if (payload.redirect_url) {
        window.location.href = payload.redirect_url;
        return;
      }
      form.reset();
      status.textContent = payload.success_message || "Submitted successfully";
    });
  })();
<\/script>`;
  }

  let embedCode = $derived(getEmbedCode(embedForm, embedFormat));

  function formatDate(iso: string) {
    return regionalFormatDateTime(iso);
  }

  function statusIcon(status: string) {
    switch (status) {
      case "new":
        return Clock;
      case "reviewed":
        return CheckCircle;
      case "spam":
        return AlertTriangle;
      default:
        return Clock;
    }
  }

  function statusColor(status: string) {
    switch (status) {
      case "new":
        return "default";
      case "reviewed":
        return "secondary";
      case "spam":
        return "destructive";
      default:
        return "secondary" as const;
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
    builderFields = (form?.fields ?? []).map((field, index) => ({
      id: field.name || `field-${index}`,
      name: field.name,
      label: field.label,
      type: toBuilderType(field.type),
      required: Boolean(field.required),
      placeholder: field.placeholder ?? "",
      options: Array.isArray(field.options) ? [...field.options] : [],
    }));
    editingFieldId = null;
    showFormBuilder = true;
  }

  function addBuilderField() {
    const id = `f${Date.now()}`;
    builderFields = [
      ...builderFields,
      {
        id,
        name: "",
        label: "New Field",
        type: "text",
        required: false,
        placeholder: "",
        options: [],
      },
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

  async function saveFormSchema() {
    if (!app.currentSpace) return;
    for (const f of builderFields) {
      if (!f.name && f.label) {
        f.name = slugify(f.label);
      }
    }
    try {
      const response = await formsApi.updateSchema(app.currentSpace.slug, builderFormName, {
        label:
          formConfigs.find((form) => form.collectionName === builderFormName)?.collectionLabel ??
          builderFormName,
        fields: builderFields.map((field) => ({
          name: slugify(field.name),
          label: field.label.trim(),
          type: field.type === "checkbox" ? "boolean" : field.type,
          required: field.required,
          placeholder: field.placeholder.trim(),
          options: field.type === "select" ? field.options : undefined,
        })),
      });
      upsertForm(mapDefinition(response.form));
      showFormBuilder = false;
      toast.success("Form schema saved");
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to save form schema");
    }
  }

  function mapDefinition(form: FormDefinition): FormConfig {
    return {
      collectionName: form.collection_name,
      collectionLabel: form.collection_label,
      enabled: form.enabled,
      successMessage: form.success_message,
      redirectUrl: form.redirect_url,
      emailNotifications: form.email_notifications,
      notifyEmails: form.notify_emails.join(", "),
      captchaEnabled: form.captcha_enabled,
      captchaProvider: form.captcha_provider || "turnstile",
      captchaSiteKey: form.captcha_site_key,
      captchaSecretKey: "",
      captchaSecretSet: form.captcha_secret_set,
      fields: (form.fields ?? []).map((field) => ({
        name: field.name,
        label: field.label,
        type: field.type,
        required: field.required,
        placeholder: field.placeholder,
        options: Array.isArray(field.options) ? [...field.options] : [],
      })),
      submissionCounts: form.submission_counts ?? { all: 0, new: 0, reviewed: 0, spam: 0 },
    };
  }

  function mapSubmission(submission: FormSubmission): Submission {
    return {
      id: submission.id,
      formName: submission.form_name,
      formLabel: submission.form_label,
      data: submission.data,
      status: submission.status,
      submittedAt: submission.submitted_at,
      ip: submission.ip,
    };
  }

  function upsertForm(next: FormConfig) {
    const existingIndex = formConfigs.findIndex(
      (form) => form.collectionName === next.collectionName,
    );
    if (existingIndex >= 0) {
      formConfigs[existingIndex] = next;
    } else {
      formConfigs = [next, ...formConfigs];
    }
  }

  function splitEmails(raw: string): string[] {
    return raw
      .split(",")
      .map((value) => value.trim())
      .filter(Boolean);
  }

  function slugify(value: string) {
    return value
      .trim()
      .toLowerCase()
      .replace(/\s+/g, "_")
      .replace(/[^a-z0-9_]/g, "")
      .replace(/^_+|_+$/g, "");
  }

  function toBuilderType(type: string): FormField["type"] {
    switch (type) {
      case "email":
      case "number":
      case "textarea":
      case "select":
        return type;
      case "boolean":
        return "checkbox";
      default:
        return "text";
    }
  }

  function publicSubmitUrl(formName: string) {
    return `${window.location.origin}/api/v1/public/spaces/${app.currentSpace?.slug ?? "my-space"}/forms/${formName}/submit`;
  }

  function publicFormUrl(formName: string) {
    return `${window.location.origin}/${app.currentSpace?.slug ?? "my-space"}/forms/${formName}`;
  }

  function renderEmbedField(field: FormFieldSchema) {
    const required = field.required ? " required" : "";
    const placeholder = field.placeholder ? ` placeholder="${escapeHtml(field.placeholder)}"` : "";
    if (field.type === "textarea") {
      return `  <label for="${field.name}">${escapeHtml(field.label)}</label>
  <textarea id="${field.name}" name="${field.name}"${placeholder}${required}></textarea>`;
    }
    if (field.type === "select") {
      const options = (field.options ?? [])
        .map((option) => `    <option value="${escapeHtml(option)}">${escapeHtml(option)}</option>`)
        .join("\n");
      return `  <label for="${field.name}">${escapeHtml(field.label)}</label>
  <select id="${field.name}" name="${field.name}"${required}>
    <option value="">Select ${escapeHtml(field.label)}</option>
${options}
  </select>`;
    }
    if (field.type === "boolean") {
      return `  <label>
    <input type="checkbox" name="${field.name}" value="true" />
    <span>${escapeHtml(field.label)}</span>
  </label>`;
    }
    return `  <label for="${field.name}">${escapeHtml(field.label)}</label>
  <input type="${htmlInputType(field.type)}" id="${field.name}" name="${field.name}"${placeholder}${required} />`;
  }

  function renderCaptchaSnippet(form: FormConfig) {
    if (!form.captchaEnabled || !form.captchaSiteKey) return "";
    if (form.captchaProvider === "turnstile") {
      return `  <script src="https://challenges.cloudflare.com/turnstile/v0/api.js" async defer><\/script>
  <div class="cf-turnstile" data-sitekey="${escapeHtml(form.captchaSiteKey)}"></div>`;
    }
    if (form.captchaProvider === "hcaptcha") {
      return `  <script src="https://js.hcaptcha.com/1/api.js" async defer><\/script>
  <div class="h-captcha" data-sitekey="${escapeHtml(form.captchaSiteKey)}"></div>`;
    }
    return `  <script src="https://www.google.com/recaptcha/api.js" async defer><\/script>
  <div class="g-recaptcha" data-sitekey="${escapeHtml(form.captchaSiteKey)}"></div>`;
  }

  function htmlInputType(type: string) {
    switch (type) {
      case "email":
        return "email";
      case "number":
        return "number";
      case "url":
        return "url";
      case "date":
        return "date";
      case "datetime":
        return "datetime-local";
      default:
        return "text";
    }
  }

  function escapeHtml(value: string) {
    return value
      .replaceAll("&", "&amp;")
      .replaceAll("<", "&lt;")
      .replaceAll(">", "&gt;")
      .replaceAll('"', "&quot;");
  }

  function displayValue(value: unknown, key?: string) {
    const field = formConfigs
      .find((form) => form.collectionName === selectedSubmission?.formName)
      ?.fields.find((field) => field.name === key);
    if (field?.type === "date" && value) return regionalFieldDate(String(value));
    if (field?.type === "datetime" && value) return regionalFieldDateTime(String(value));
    if (Array.isArray(value)) return value.join(", ");
    if (typeof value === "boolean") return value ? "Yes" : "No";
    if (value && typeof value === "object") return JSON.stringify(value);
    return String(value ?? "");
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
    <Button onclick={() => (showCreateForm = true)} disabled={!app.currentSpace}>
      <Plus class="mr-2 size-4" />
      New form
    </Button>
  </div>

  <Tabs.Root bind:value={activeTab}>
    <Tabs.List class="admin-sticky-bar">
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
      {#if formsLoading}
        <Card.Root>
          <Card.Content class="flex items-center gap-3 py-10 text-sm text-muted-foreground">
            <Loader2 class="size-4 animate-spin" />
            Loading forms…
          </Card.Content>
        </Card.Root>
      {:else if formsError}
        <Card.Root>
          <Card.Content class="py-8">
            <p class="text-sm text-destructive">{formsError}</p>
          </Card.Content>
        </Card.Root>
      {:else if formConfigs.length === 0}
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
                  <div
                    class="flex size-10 items-center justify-center rounded-lg {form.enabled
                      ? 'bg-green-500/10'
                      : 'bg-muted'}"
                  >
                    <FileText
                      class="size-5 {form.enabled ? 'text-green-600' : 'text-muted-foreground'}"
                    />
                  </div>
                  <div>
                    <div class="flex items-center gap-2">
                      <p class="font-medium">{form.collectionLabel}</p>
                      <Badge variant={form.enabled ? "default" : "secondary"} class="text-[10px]">
                        {form.enabled ? "Active" : "Disabled"}
                      </Badge>
                    </div>
                    <p class="text-xs text-muted-foreground font-mono">
                      /api/v1/public/spaces/{app.currentSpace?.slug ??
                        "..."}/forms/{form.collectionName}/submit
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
                    onclick={() =>
                      window.open(
                        publicFormUrl(form.collectionName),
                        "_blank",
                        "noopener,noreferrer",
                      )}
                  >
                    <ExternalLink class="mr-1 size-3" />
                    Open
                  </Button>
                  <Button variant="outline" size="sm" onclick={() => openFormEditor(form)}>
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
        {#each ["all", "new", "reviewed", "spam"] as const as filter}
          <button
            class="rounded-full px-3 py-1 text-xs transition-colors {submissionFilter === filter
              ? 'bg-primary text-primary-foreground'
              : 'bg-muted text-muted-foreground hover:bg-muted/80'}"
            onclick={() => (submissionFilter = filter)}
          >
            {filter.charAt(0).toUpperCase() + filter.slice(1)}
            ({submissionCounts[filter]})
          </button>
        {/each}
      </div>

      {#if submissionsLoading}
        <Card.Root>
          <Card.Content class="flex items-center gap-3 py-10 text-sm text-muted-foreground">
            <Loader2 class="size-4 animate-spin" />
            Loading submissions…
          </Card.Content>
        </Card.Root>
      {:else if submissionsError}
        <Card.Root>
          <Card.Content class="py-8">
            <p class="text-sm text-destructive">{submissionsError}</p>
          </Card.Content>
        </Card.Root>
      {:else if filteredSubmissions.length === 0}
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
                    <StatusIcon
                      class="size-4 {submission.status === 'new'
                        ? 'text-blue-500'
                        : submission.status === 'spam'
                          ? 'text-destructive'
                          : 'text-muted-foreground'}"
                    />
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
<Dialog.Root
  bind:open={showFormDialog}
  onOpenChange={(open) => {
    if (!open) editingForm = null;
  }}
>
  <Dialog.Content class="sm:max-w-lg max-h-[85vh] overflow-y-auto">
    {#if editingForm}
      <Dialog.Header>
        <Dialog.Title>Configure {editingForm.collectionLabel}</Dialog.Title>
        <Dialog.Description>Set up public submission handling for this form.</Dialog.Description>
      </Dialog.Header>
      <form
        onsubmit={(e) => {
          e.preventDefault();
          void saveFormConfig();
        }}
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
                <Select.Root
                  type="single"
                  value={editingForm.captchaProvider}
                  onValueChange={(v) => {
                    if (v && editingForm) editingForm.captchaProvider = v;
                  }}
                >
                  <Select.Trigger>
                    {editingForm.captchaProvider === "recaptcha"
                      ? "Google reCAPTCHA"
                      : editingForm.captchaProvider === "turnstile"
                        ? "Cloudflare Turnstile"
                        : "hCaptcha"}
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
                <Input
                  id="captcha-site"
                  placeholder="Enter site key"
                  bind:value={editingForm.captchaSiteKey}
                />
              </div>
              <div class="space-y-2">
                <label for="captcha-secret" class="text-sm font-medium">Secret Key</label>
                <Input
                  id="captcha-secret"
                  type="password"
                  placeholder="Enter secret key"
                  bind:value={editingForm.captchaSecretKey}
                />
                {#if editingForm.captchaSecretSet && !editingForm.captchaSecretKey}
                  <p class="text-xs text-muted-foreground">
                    A secret key is already saved. Leave this blank to keep it.
                  </p>
                {/if}
              </div>
            </div>
          {/if}
        </div>

        <Dialog.Footer>
          <Button variant="outline" type="button" onclick={() => (showFormDialog = false)}>
            Cancel
          </Button>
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
    <form
      onsubmit={(e) => {
        e.preventDefault();
        void createForm();
      }}
      class="space-y-4"
    >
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
        <Button variant="outline" type="button" onclick={() => (showCreateForm = false)}>
          Cancel
        </Button>
        <Button type="submit" disabled={!newFormLabel || !newFormCollection}>Create</Button>
      </Dialog.Footer>
    </form>
  </Dialog.Content>
</Dialog.Root>

<!-- Submission Detail Dialog -->
<Dialog.Root
  bind:open={showSubmissionDetail}
  onOpenChange={(open) => {
    if (!open) selectedSubmission = null;
  }}
>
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
              <span class="text-sm break-words">{displayValue(value, key)}</span>
            </div>
          {/each}
        </div>

        <div class="flex items-center gap-2">
          {#if selectedSubmission.status !== "reviewed"}
            <Button
              size="sm"
              onclick={() => void markSubmission(selectedSubmission!.id, "reviewed")}
              disabled={mutatingSubmissionId === selectedSubmission.id}
            >
              <CheckCircle class="mr-1 size-3" />
              Mark reviewed
            </Button>
          {/if}
          {#if selectedSubmission.status !== "spam"}
            <Button
              variant="outline"
              size="sm"
              onclick={() => void markSubmission(selectedSubmission!.id, "spam")}
              disabled={mutatingSubmissionId === selectedSubmission.id}
            >
              <AlertTriangle class="mr-1 size-3" />
              Mark as spam
            </Button>
          {/if}
          <Button
            variant="destructive"
            size="sm"
            onclick={() => void deleteSubmission(selectedSubmission!.id)}
            disabled={mutatingSubmissionId === selectedSubmission.id}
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
      <Dialog.Title>Embed {selectedEmbedForm?.collectionLabel ?? "Form"}</Dialog.Title>
      <Dialog.Description>Copy the code below and paste it into your website.</Dialog.Description>
    </Dialog.Header>

    <div class="space-y-4">
      <div class="flex gap-2">
        <button
          class="rounded-md px-3 py-1.5 text-sm transition-colors {embedFormat === 'html'
            ? 'bg-primary text-primary-foreground'
            : 'bg-muted text-muted-foreground'}"
          onclick={() => (embedFormat = "html")}
        >
          HTML Form
        </button>
        <button
          class="rounded-md px-3 py-1.5 text-sm transition-colors {embedFormat === 'iframe'
            ? 'bg-primary text-primary-foreground'
            : 'bg-muted text-muted-foreground'}"
          onclick={() => (embedFormat = "iframe")}
        >
          iFrame
        </button>
      </div>

      <div class="relative">
        <pre
          class="max-h-64 overflow-auto rounded-lg bg-muted p-4 text-xs font-mono">{embedCode}</pre>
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
          This snippet is generated from the current form schema and posts directly to your public
          submission endpoint.
        {:else}
          The iframe uses the hosted public form page and is the easiest option when CAPTCHA is
          enabled.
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
            class="rounded-lg border transition-all {dragOverFieldId === field.id
              ? 'ring-2 ring-primary'
              : ''} {editingFieldId === field.id ? 'bg-accent/30' : ''}"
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
                ondragend={() => {
                  draggingFieldId = null;
                  dragOverFieldId = null;
                }}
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
                    <Input
                      id="fb-label-{field.id}"
                      bind:value={field.label}
                      class="h-8 text-xs"
                      placeholder="Field label"
                    />
                  </div>
                  <div class="space-y-1">
                    <label for="fb-name-{field.id}" class="text-xs font-medium">API name</label>
                    <Input
                      id="fb-name-{field.id}"
                      bind:value={field.name}
                      class="h-8 font-mono text-xs"
                      placeholder="field_name"
                    />
                  </div>
                </div>
                <div class="grid grid-cols-2 gap-3">
                  <div class="space-y-1">
                    <span class="text-xs font-medium">Type</span>
                    <Select.Root
                      type="single"
                      value={field.type}
                      onValueChange={(v) => {
                        if (v) field.type = v as FormField["type"];
                      }}
                    >
                      <Select.Trigger class="h-8 text-xs">
                        {FIELD_TYPES.find((t) => t.value === field.type)?.label ?? field.type}
                      </Select.Trigger>
                      <Select.Content>
                        {#each FIELD_TYPES as ft}
                          <Select.Item value={ft.value}>{ft.label}</Select.Item>
                        {/each}
                      </Select.Content>
                    </Select.Root>
                  </div>
                  <div class="space-y-1">
                    <label for="fb-ph-{field.id}" class="text-xs font-medium">Placeholder</label>
                    <Input
                      id="fb-ph-{field.id}"
                      bind:value={field.placeholder}
                      class="h-8 text-xs"
                      placeholder="Placeholder text"
                    />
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
                    <label for="fb-opts-{field.id}" class="text-xs font-medium">
                      Options (comma-separated)
                    </label>
                    <Input
                      id="fb-opts-{field.id}"
                      value={field.options.join(", ")}
                      oninput={(e) => {
                        field.options = e.currentTarget.value
                          .split(",")
                          .map((s) => s.trim())
                          .filter(Boolean);
                      }}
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
      <Button onclick={() => void saveFormSchema()}>Save schema</Button>
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>
