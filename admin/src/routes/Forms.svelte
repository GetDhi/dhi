<script lang="ts">
  import { untrack } from "svelte";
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
  import {
    canUpdateCollectionEntries,
    canDeleteCollectionEntries,
    canCreateCollectionEntries,
  } from "$lib/access";
  import type { CollectionField } from "$lib/api/spaces";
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

  const canManage = $derived(Boolean(app.currentSpace?.capabilities?.manage_collections));
  function collectionAllowed(name: string) {
    const space = app.currentSpace;
    const scopes = space?.current_role_scopes ?? [];
    const systemRole = ["owner", "admin", "editor", "author", "viewer"].includes(space?.role ?? "");
    return systemRole || !scopes.length || scopes.some((scope) => scope.collection === name);
  }
  function canEdit(name: string) {
    return (
      canManage &&
      collectionAllowed(name) &&
      canUpdateCollectionEntries(
        app.currentSpace?.capabilities,
        name,
        app.currentSpace?.current_role_scopes,
      )
    );
  }
  function canModerate(name: string, deleting = false) {
    const space = app.currentSpace;
    return (
      Boolean(space?.capabilities?.manage_entries) &&
      collectionAllowed(name) &&
      (deleting
        ? canDeleteCollectionEntries(space?.capabilities, name, space?.current_role_scopes)
        : canUpdateCollectionEntries(space?.capabilities, name, space?.current_role_scopes))
    );
  }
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
    source?: CollectionField;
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
  let formSaveError = $state("");
  let createError = $state("");
  let creating = $state(false);
  let schemaError = $state("");
  let savingSchema = $state(false);
  let submissionActionError = $state("");
  let confirmingDelete = $state(false);

  function openFormEditor(form: FormConfig) {
    formSaveError = "";
    editingForm = { ...form };
    showFormDialog = true;
  }

  async function saveFormConfig() {
    if (!editingForm || !app.currentSpace || !canEdit(editingForm.collectionName) || savingForm)
      return;
    formSaveError = "";
    savingForm = true;
    const mutationSpace = app.currentSpace.slug;
    try {
      const response = await formsApi.updateConfig(mutationSpace, editingForm.collectionName, {
        enabled: editingForm.enabled,
        success_message: editingForm.successMessage,
        redirect_url: editingForm.redirectUrl,
        email_notifications: editingForm.emailNotifications,
        notify_emails: splitEmails(editingForm.notifyEmails),
        captcha_enabled: editingForm.captchaEnabled,
        captcha_provider: editingForm.captchaProvider,
        captcha_site_key: editingForm.captchaSiteKey,
        captcha_secret_key: editingForm.captchaSecretKey,
      });
      if (mutationSpace !== currentSpaceSlug) return;
      upsertForm(mapDefinition(response.form));
      showFormDialog = false;
      editingForm = null;
      toast.success("Form configuration saved");
    } catch (err) {
      if (mutationSpace !== currentSpaceSlug) return;
      formSaveError = err instanceof Error ? err.message : "Failed to save form settings";
    } finally {
      savingForm = false;
    }
  }

  let showCreateForm = $state(false);
  let newFormCollection = $state("");
  let newFormLabel = $state("");

  async function createForm() {
    if (!app.currentSpace || !canManage || creating) return;
    createError = "";
    const name = slugify(newFormCollection);
    if (!name || !newFormLabel.trim()) {
      createError = "Enter a name and collection name.";
      return;
    }
    if (
      !collectionAllowed(name) ||
      (!canCreateCollectionEntries(
        app.currentSpace.capabilities,
        name,
        app.currentSpace.current_role_scopes,
      ) &&
        !canEdit(name))
    ) {
      createError = "You cannot manage this collection.";
      return;
    }
    creating = true;
    const mutationSpace = app.currentSpace.slug;
    try {
      const response = await formsApi.create(mutationSpace, {
        collection_name: slugify(newFormCollection),
        collection_label: newFormLabel.trim(),
      });
      if (mutationSpace !== currentSpaceSlug) return;
      upsertForm(mapDefinition(response.form));
      void app.loadCollections().catch(() => {});
      showCreateForm = false;
      newFormCollection = "";
      newFormLabel = "";
      toast.success("Form created. Configure it to enable public submissions.");
    } catch (err) {
      if (mutationSpace !== currentSpaceSlug) return;
      createError = err instanceof Error ? err.message : "Failed to create form";
    } finally {
      creating = false;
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

  let submissionForm = $state("all");
  let submissionFilter = $state("all");
  let selectedSubmission = $state<Submission | null>(null);
  let showSubmissionDetail = $state(false);
  let mutatingSubmissionId = $state("");

  let submissionPage = $state(1);
  let submissionLimit = $state(20);
  let submissionTotal = $state(0);
  let submissionRequest = 0;
  const submissionPages = $derived(Math.max(1, Math.ceil(submissionTotal / submissionLimit)));
  const filteredSubmissions = $derived(submissions);
  let currentSpaceSlug = $derived(app.currentSpace?.slug ?? "");

  $effect(() => {
    formConfigs = [];
    submissions = [];
    selectedSubmission = null;
    showFormDialog = false;
    showFormBuilder = false;
    showCreateForm = false;
    showSubmissionDetail = false;
    showEmbed = false;
    submissionFilter = "all";
    submissionForm = "all";
    submissionPage = 1;
    submissionTotal = 0;
    if (!currentSpaceSlug) return;
    void loadForms();
    untrack(() => void loadSubmissions());
  });

  async function loadForms() {
    if (!app.currentSpace) return;
    const slug = app.currentSpace.slug;
    formsLoading = true;
    formsError = "";
    try {
      const response = await formsApi.list(slug);
      if (slug !== currentSpaceSlug) return;
      formConfigs = (response.forms ?? []).map(mapDefinition);
    } catch (err) {
      if (slug !== currentSpaceSlug) return;
      formsError = err instanceof Error ? err.message : "Failed to load forms";
    } finally {
      if (slug === currentSpaceSlug) formsLoading = false;
    }
  }

  async function loadSubmissions() {
    if (!app.currentSpace) return;
    const slug = app.currentSpace.slug;
    const request = ++submissionRequest;
    submissionsLoading = true;
    submissionsError = "";
    try {
      const response = await formsApi.listSubmissions(slug, {
        status: submissionFilter,
        form: submissionForm === "all" ? "" : submissionForm,
        page: submissionPage,
        limit: submissionLimit,
      });
      if (slug !== currentSpaceSlug || request !== submissionRequest) return;
      submissions = (response.submissions ?? []).map(mapSubmission);
      submissionTotal = response.total;
      submissionPage = response.page;
      submissionLimit = response.limit;
    } catch (err) {
      if (slug !== currentSpaceSlug || request !== submissionRequest) return;
      submissionsError = err instanceof Error ? err.message : "Failed to load submissions";
    } finally {
      if (slug === currentSpaceSlug && request === submissionRequest) submissionsLoading = false;
    }
  }

  async function markSubmission(id: string, status: "reviewed" | "spam") {
    if (!app.currentSpace || mutatingSubmissionId) return;
    submissionActionError = "";
    mutatingSubmissionId = id;
    const mutationSpace = app.currentSpace.slug;
    try {
      const response = await formsApi.updateSubmissionStatus(mutationSpace, id, status);
      if (mutationSpace !== currentSpaceSlug) return;
      const next = mapSubmission(response.submission);
      submissions = submissions.map((submission) => (submission.id === id ? next : submission));
      if (selectedSubmission?.id === id) {
        selectedSubmission = next;
      }
      await loadSubmissions();
      toast.success(
        status === "reviewed" ? "Submission marked reviewed" : "Submission marked as spam",
      );
    } catch (err) {
      if (mutationSpace !== currentSpaceSlug) return;
      submissionActionError = err instanceof Error ? err.message : "Failed to update submission";
    } finally {
      mutatingSubmissionId = "";
    }
  }

  async function deleteSubmission(id: string) {
    if (!app.currentSpace || mutatingSubmissionId) return;
    submissionActionError = "";
    mutatingSubmissionId = id;
    const mutationSpace = app.currentSpace.slug;
    try {
      await formsApi.deleteSubmission(mutationSpace, id);
      if (mutationSpace !== currentSpaceSlug) return;
      submissions = submissions.filter((submission) => submission.id !== id);
      if (selectedSubmission?.id === id) {
        showSubmissionDetail = false;
        selectedSubmission = null;
      }
      await loadSubmissions();
      toast.success("Submission deleted");
    } catch (err) {
      if (mutationSpace !== currentSpaceSlug) return;
      submissionActionError = err instanceof Error ? err.message : "Failed to delete submission";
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
  title="${escapeHtml(form.collectionLabel)}"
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
    const status = form.querySelector("[data-form-status]");
    const submitter = form.querySelector('button[type="submit"]');
    submitter.disabled = true;
    const regionalScript = document.createElement("script");
    regionalScript.src = ${JSON.stringify(window.location.origin + "/" + app.currentSpace?.slug + "/_themes/" + (app.currentSpace?.site?.theme.key || "default") + "/regional.js")};
    regionalScript.onload = async () => {
      try {
        const response = await fetch(${JSON.stringify(apiUrl.replace(/\/submit$/, ""))}, { credentials: "omit" });
        if (!response.ok) throw new Error("Form unavailable. Reload to try again.");
        window.DhiRegional.enhanceDateInputs(form, (await response.json()).form.regional);
        submitter.disabled = false;
      } catch (error) { status.textContent = error.message || "Could not load form. Reload to try again."; }
    };
    regionalScript.onerror = () => { status.textContent = "Could not load form. Reload to try again."; };
    document.head.appendChild(regionalScript);
    form.addEventListener("submit", async function (event) {
      event.preventDefault();
      if (submitter.disabled) return;
      submitter.disabled = true;
      status.textContent = "Submitting…";
      try {
        const response = await fetch(form.action, {
          method: "POST", credentials: "omit",
          body: new URLSearchParams(new FormData(form))
        });
        const payload = await response.json();
        if (!response.ok) throw new Error(payload.error || "Submission failed");
        if (payload.redirect_url) { window.location.href = payload.redirect_url; return; }
        form.reset();
        status.textContent = payload.success_message || "Submitted successfully";
      } catch (error) { status.textContent = error.message || "Submission failed. Try again."; }
      finally {
        submitter.disabled = false;
        if (window.turnstile) window.turnstile.reset();
        if (window.hcaptcha) window.hcaptcha.reset();
        if (window.grecaptcha) window.grecaptcha.reset();
      }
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
    type:
      | "text"
      | "email"
      | "url"
      | "number"
      | "textarea"
      | "select"
      | "multiselect"
      | "checkbox"
      | "date"
      | "datetime";
    source?: CollectionField;
    required: boolean;
    placeholder: string;
    options: string[]; // for select type
    optionsText: string;
  }

  const FIELD_TYPES: { value: FormField["type"]; label: string; icon: typeof Type }[] = [
    { value: "url", label: "URL", icon: Type },
    { value: "date", label: "Date", icon: Clock },
    { value: "datetime", label: "Date and time", icon: Clock },
    { value: "multiselect", label: "Multiple choice", icon: ListChecks },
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
    schemaError = "";
    builderFormName = formName;
    const form = formConfigs.find((f) => f.collectionName === formName);
    builderFields = (form?.fields ?? []).map((field, index) => ({
      source: field.source,
      id: field.name || `field-${index}`,
      name: field.name,
      label: field.label,
      type: toBuilderType(field.type),
      required: Boolean(field.required),
      placeholder: field.placeholder ?? "",
      options: Array.isArray(field.options) ? [...field.options] : [],
      optionsText: (field.options ?? []).join(", "),
    }));
    editingFieldId = null;
    showFormBuilder = true;
  }

  function addBuilderField() {
    const id = crypto.randomUUID();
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
        optionsText: "",
      },
    ];
    editingFieldId = id;
  }

  function moveField(id: string, direction: number) {
    const index = builderFields.findIndex((field) => field.id === id);
    const target = index + direction;
    if (index < 0 || target < 0 || target >= builderFields.length) return;
    const next = [...builderFields];
    [next[index], next[target]] = [next[target], next[index]];
    builderFields = next;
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
    if (!app.currentSpace || !canEdit(builderFormName) || savingSchema) return;
    schemaError = "";
    for (const f of builderFields) {
      if (!f.name && f.label) {
        f.name = slugify(f.label);
      }
    }
    for (const field of builderFields) field.options = splitEmails(field.optionsText);
    const names = builderFields.map((field) => slugify(field.name));
    if (
      !names.length ||
      names.some((name) => !name) ||
      builderFields.some((field) => !field.label.trim())
    ) {
      schemaError = "Add at least one field with a label and API name.";
      return;
    }
    if (new Set(names).size !== names.length) {
      schemaError = "Each field needs a unique API name.";
      return;
    }
    if (
      builderFields.some(
        (field) => ["select", "multiselect"].includes(field.type) && !field.options.length,
      )
    ) {
      schemaError = "Add options for each choice field.";
      return;
    }
    savingSchema = true;
    const mutationSpace = app.currentSpace.slug;
    try {
      const response = await formsApi.updateSchema(mutationSpace, builderFormName, {
        label:
          formConfigs.find((form) => form.collectionName === builderFormName)?.collectionLabel ??
          builderFormName,
        fields: builderFields.map((field) => ({
          ...field.source,
          name: slugify(field.name),
          label: field.label.trim(),
          type: field.type === "checkbox" ? "boolean" : field.type,
          required: field.required,
          placeholder: field.placeholder.trim(),
          options: ["select", "multiselect"].includes(field.type) ? field.options : undefined,
        })),
      });
      if (mutationSpace !== currentSpaceSlug) return;
      upsertForm(mapDefinition(response.form));
      void app.loadCollections().catch(() => {});
      showFormBuilder = false;
      toast.success("Form schema saved");
    } catch (err) {
      if (mutationSpace !== currentSpaceSlug) return;
      schemaError = err instanceof Error ? err.message : "Failed to save fields";
    } finally {
      savingSchema = false;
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
      notifyEmails: (form.notify_emails ?? []).join(", "),
      captchaEnabled: form.captcha_enabled,
      captchaProvider: form.captcha_provider || "turnstile",
      captchaSiteKey: form.captcha_site_key,
      captchaSecretKey: "",
      captchaSecretSet: form.captcha_secret_set,
      fields: (form.fields ?? []).map((field) => ({
        source: field,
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
      case "url":
      case "date":
      case "datetime":
      case "multiselect":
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
    if (field.type === "select" || field.type === "multiselect") {
      const options = (field.options ?? [])
        .map((option) => `    <option value="${escapeHtml(option)}">${escapeHtml(option)}</option>`)
        .join("\n");
      return `  <label for="${field.name}">${escapeHtml(field.label)}</label>
  <select id="${field.name}" name="${field.name}"${field.type === "multiselect" ? " multiple" : ""}${required}>
    <option value="">Select ${escapeHtml(field.label)}</option>
${options}
  </select>`;
    }
    if (field.type === "boolean") {
      return `  <label>
    <input type="checkbox" name="${field.name}" value="true"${required} />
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

  function submissionPreview(submission: Submission) {
    const fields =
      formConfigs.find((form) => form.collectionName === submission.formName)?.fields ?? [];
    const keys = [
      ...new Set([
        "name",
        "email",
        ...fields.map((field) => field.name),
        ...Object.keys(submission.data),
      ]),
    ];
    for (const key of keys) {
      const value = submission.data[key];
      if (typeof value === "string" && value.trim()) return value;
      if (typeof value === "number") return String(value);
    }
    return "Submission";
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

<div class="space-y-4">
  <div class="flex flex-wrap items-center justify-between gap-3">
    <h1 class="text-2xl font-semibold tracking-tight">Forms</h1>
    {#if canManage}<Button
        size="sm"
        onclick={() => {
          createError = "";
          showCreateForm = true;
        }}
      >
        <Plus class="size-4" />New form
      </Button>{/if}
  </div>
  <Tabs.Root bind:value={activeTab}>
    <Tabs.List>
      <Tabs.Trigger value="forms">Forms</Tabs.Trigger>
      <Tabs.Trigger value="submissions">Submissions</Tabs.Trigger>
    </Tabs.List>
    <Tabs.Content value="forms" class="space-y-3 pt-2">
      {#if formsLoading}
        <div class="flex justify-center py-16" role="status">
          <Loader2 class="size-6 animate-spin" /><span class="sr-only">Loading forms…</span>
        </div>
      {:else if formsError}
        <div class="rounded-lg border p-8 text-center space-y-3">
          <p role="alert" class="text-sm">{formsError}</p>
          <Button variant="outline" onclick={loadForms}>Retry</Button>
        </div>
      {:else if !formConfigs.length}
        <div class="rounded-lg border py-12 text-center">
          <Inbox class="mx-auto mb-3 size-8 text-muted-foreground" />
          <h2 class="font-medium">No forms yet</h2>
          <p class="mt-1 text-sm text-muted-foreground">
            {canManage
              ? "Create a form to accept public submissions."
              : "Forms will appear here when they are created."}
          </p>
        </div>
      {:else}
        <div class="divide-y rounded-lg border">
          {#each formConfigs as form (form.collectionName)}
            <div class="flex flex-col gap-3 p-4 lg:flex-row lg:items-center lg:justify-between">
              <div class="min-w-0 space-y-1">
                <div class="flex flex-wrap items-center gap-2">
                  <p class="break-words font-medium">{form.collectionLabel}</p>
                  <Badge variant={form.enabled ? "default" : "secondary"}>
                    {form.enabled ? "Active" : "Disabled"}
                  </Badge>
                </div>
                <div
                  class="flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-muted-foreground"
                >
                  <span class="break-all font-mono">{form.collectionName}</span><span>
                    {form.fields.length} fields
                  </span>{#if form.captchaEnabled}<span class="inline-flex items-center gap-1">
                      <Shield class="size-3" />CAPTCHA
                    </span>{/if}{#if form.emailNotifications}<span
                      class="inline-flex items-center gap-1"
                    >
                      <Mail class="size-3" />Notifications
                    </span>{/if}
                </div>
              </div>
              <div class="flex shrink-0 flex-wrap items-center gap-2">
                {#if canEdit(form.collectionName)}<Button
                    variant="outline"
                    size="sm"
                    onclick={() => openFormBuilder(form.collectionName)}
                  >
                    <ListChecks class="size-3.5" />Fields
                  </Button>{/if}
                <Button
                  variant="outline"
                  size="sm"
                  onclick={() => {
                    embedForm = form.collectionName;
                    showEmbed = true;
                  }}
                >
                  <Code class="size-3.5" />Embed
                </Button>
                {#if form.enabled}<Button
                    variant="outline"
                    size="sm"
                    onclick={() =>
                      window.open(
                        publicFormUrl(form.collectionName),
                        "_blank",
                        "noopener,noreferrer",
                      )}
                  >
                    <ExternalLink class="size-3.5" />Open
                  </Button>{/if}
                {#if canEdit(form.collectionName)}<Button
                    variant="outline"
                    size="sm"
                    aria-label="Settings for {form.collectionLabel}"
                    onclick={() => openFormEditor(form)}
                  >
                    <Settings class="size-4" />
                  </Button>{/if}
              </div>
            </div>
          {/each}
        </div>
        <p class="text-xs text-muted-foreground">
          {formConfigs.length}
          {formConfigs.length === 1 ? "form" : "forms"}
        </p>
      {/if}
    </Tabs.Content>
    <Tabs.Content value="submissions" class="space-y-3 pt-2">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <Tabs.Root
          value={submissionFilter}
          onValueChange={(value) => {
            submissionFilter = value;
            submissionPage = 1;
            void loadSubmissions();
          }}
        >
          <Tabs.List>
            {#each ["all", "new", "reviewed", "spam"] as const as filter}<Tabs.Trigger
                value={filter}
              >
                {filter.charAt(0).toUpperCase() + filter.slice(1)}
              </Tabs.Trigger>{/each}
          </Tabs.List>
        </Tabs.Root>
        <select
          aria-label="Filter submissions by form"
          value={submissionForm}
          onchange={(event) => {
            submissionForm = event.currentTarget.value;
            submissionPage = 1;
            void loadSubmissions();
          }}
          class="h-9 max-w-full rounded-md border bg-background px-3 text-sm"
        >
          <option value="all">All forms</option>{#each formConfigs as form}<option
              value={form.collectionName}
            >
              {form.collectionLabel}
            </option>{/each}
        </select>
      </div>
      {#if submissionsLoading && !submissions.length}
        <div class="flex justify-center py-16" role="status">
          <Loader2 class="size-6 animate-spin" /><span class="sr-only">Loading submissions…</span>
        </div>
      {:else if submissionsError}
        <div class="rounded-lg border p-8 text-center space-y-3">
          <p role="alert" class="text-sm">{submissionsError}</p>
          <Button variant="outline" onclick={loadSubmissions}>Retry</Button>
        </div>
      {:else if !filteredSubmissions.length}
        <div class="rounded-lg border py-12 text-center">
          <Inbox class="mx-auto mb-3 size-8 text-muted-foreground" />
          <p class="text-sm text-muted-foreground">
            {submissionFilter === "all"
              ? "No submissions yet"
              : `No ${submissionFilter} submissions`}
          </p>
        </div>
      {:else}
        <div
          class="divide-y rounded-lg border"
          aria-busy={submissionsLoading}
          class:opacity-50={submissionsLoading}
        >
          {#each filteredSubmissions as submission (submission.id)}
            {@const StatusIcon = statusIcon(submission.status)}
            <button
              disabled={submissionsLoading}
              class="flex w-full items-center gap-3 p-4 text-left transition-colors hover:bg-muted/50"
              onclick={() => {
                submissionActionError = "";
                confirmingDelete = false;
                selectedSubmission = submission;
                showSubmissionDetail = true;
              }}
            >
              <StatusIcon class="size-4 shrink-0 text-muted-foreground" />
              <div class="min-w-0 flex-1">
                <div class="flex flex-wrap items-center gap-2">
                  <span class="truncate text-sm font-medium">
                    {submissionPreview(submission)}
                  </span><Badge variant={statusColor(submission.status)} class="capitalize">
                    {submission.status}
                  </Badge>
                </div>
                <p class="mt-1 text-xs text-muted-foreground break-words">
                  {submission.formLabel} &middot; {formatDate(submission.submittedAt)}
                </p>
              </div>
              <ArrowRight class="size-4 shrink-0 text-muted-foreground" />
            </button>
          {/each}
        </div>
      {/if}
      <div class="flex flex-wrap items-center justify-between gap-3" aria-busy={submissionsLoading}>
        <p class="text-xs text-muted-foreground" role="status">
          {#if submissionsLoading}Loading submissions…{:else if !submissionsError}{submissionTotal
              ? (submissionPage - 1) * submissionLimit + 1
              : 0}–{Math.min(submissionPage * submissionLimit, submissionTotal)} of {submissionTotal}
            submissions{/if}
        </p>
        <div class="flex flex-wrap items-center gap-2">
          <div class="flex items-center gap-2">
            <label for="submissions-per-page" class="text-xs text-muted-foreground">Per page</label>
            <select
              id="submissions-per-page"
              aria-label="Submissions per page"
              value={submissionLimit}
              disabled={submissionsLoading || !!mutatingSubmissionId}
              onchange={(event) => {
                submissionLimit = Number(event.currentTarget.value);
                submissionPage = 1;
                void loadSubmissions();
              }}
              class="h-8 rounded-md border bg-background px-2 text-sm"
            >
              {#each [20, 50, 100] as size}<option value={size}>{size}</option>{/each}
            </select>
          </div>
          <div class="flex items-center gap-2">
            <Button
              variant="outline"
              size="sm"
              disabled={submissionsLoading ||
                !!submissionsError ||
                !!mutatingSubmissionId ||
                submissionPage <= 1}
              onclick={() => {
                submissionPage--;
                void loadSubmissions();
              }}
            >
              Previous
            </Button>
            <span class="text-xs text-muted-foreground">{submissionPage} / {submissionPages}</span>
            <Button
              variant="outline"
              size="sm"
              disabled={submissionsLoading ||
                !!submissionsError ||
                !!mutatingSubmissionId ||
                submissionPage >= submissionPages}
              onclick={() => {
                submissionPage++;
                void loadSubmissions();
              }}
            >
              Next
            </Button>
          </div>
        </div>
      </div>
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
  <Dialog.Content class="sm:max-w-lg">
    {#if editingForm}
      <Dialog.Header>
        <Dialog.Title>Configure {editingForm.collectionLabel}</Dialog.Title>
      </Dialog.Header>
      <form
        onsubmit={(e) => {
          e.preventDefault();
          void saveFormConfig();
        }}

      >
        <!-- Enable/Disable -->
        <Dialog.Body>
          <div class="flex items-center justify-between">
            <div>
              <label for="form-enabled" class="text-sm font-medium">Accept submissions</label>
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
                    <Select.Trigger aria-label="CAPTCHA provider">
                      {editingForm.captchaProvider === "recaptcha"
                        ? "Google reCAPTCHA v2"
                        : editingForm.captchaProvider === "turnstile"
                          ? "Cloudflare Turnstile"
                          : "hCaptcha"}
                    </Select.Trigger>
                    <Select.Content>
                      <Select.Item value="recaptcha">Google reCAPTCHA v2</Select.Item>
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

          {#if formSaveError}<p role="alert" class="text-sm text-destructive">{formSaveError}</p>{/if}
        </Dialog.Body>
        <Dialog.Footer>
          <Button
            disabled={savingForm}
            variant="outline"
            type="button"
            onclick={() => (showFormDialog = false)}
          >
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
      <Dialog.Title>New form</Dialog.Title>
      <Dialog.Description>
        New forms start with name, email, and message fields. Enable submissions in Settings.
      </Dialog.Description>
    </Dialog.Header>
    <form
      onsubmit={(e) => {
        e.preventDefault();
        void createForm();
      }}

    >
      <Dialog.Body>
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
            Use an existing collection name or create a new one. Existing fields are kept.
          </p>
        </div>
        {#if createError}<p role="alert" class="text-sm text-destructive">{createError}</p>{/if}
      </Dialog.Body>
      <Dialog.Footer>
        <Button
          disabled={creating}
          variant="outline"
          type="button"
          onclick={() => (showCreateForm = false)}
        >
          Cancel
        </Button>
        <Button
          type="submit"
          disabled={creating || !newFormLabel.trim() || !slugify(newFormCollection)}
        >
          {creating ? "Creating…" : "Create"}
        </Button>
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

      <Dialog.Body>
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
                <span
                  class="min-w-0 text-sm whitespace-pre-wrap break-words [overflow-wrap:anywhere]"
                >
                  {displayValue(value, key)}
                </span>
              </div>
            {/each}
          </div>

          <div class="flex flex-wrap items-center gap-2">
            {#if canModerate(selectedSubmission.formName) && selectedSubmission.status !== "reviewed"}
              <Button
                size="sm"
                onclick={() => void markSubmission(selectedSubmission!.id, "reviewed")}
                disabled={mutatingSubmissionId === selectedSubmission.id}
              >
                <CheckCircle class="mr-1 size-3" />
                Mark reviewed
              </Button>
            {/if}
            {#if canModerate(selectedSubmission.formName) && selectedSubmission.status !== "spam"}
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
            {#if canModerate(selectedSubmission.formName, true)}<Button
                variant="destructive"
                size="sm"
                onclick={() => (confirmingDelete = true)}
                disabled={mutatingSubmissionId === selectedSubmission.id}
              >
                <Trash2 class="mr-1 size-3" />
                Delete
              </Button>{/if}
          </div>
          {#if confirmingDelete}
            <div class="rounded-md border border-destructive/30 p-3 space-y-3">
              <p class="text-sm">Permanently delete this submission? This cannot be undone.</p>
              <div class="flex flex-wrap gap-2">
                <Button
                  size="sm"
                  variant="outline"
                  disabled={!!mutatingSubmissionId}
                  onclick={() => (confirmingDelete = false)}
                >
                  Cancel
                </Button><Button
                  size="sm"
                  variant="destructive"
                  disabled={!!mutatingSubmissionId}
                  onclick={() => void deleteSubmission(selectedSubmission!.id)}
                >
                  {mutatingSubmissionId ? "Deleting…" : "Delete submission"}
                </Button>
              </div>
            </div>
          {/if}
          {#if submissionActionError}<p role="alert" class="text-sm text-destructive">
              {submissionActionError}
            </p>{/if}
        </div>
      </Dialog.Body>
    {/if}
  </Dialog.Content>
</Dialog.Root>

<!-- Embed Code Dialog -->
<Dialog.Root bind:open={showEmbed}>
  <Dialog.Content class="sm:max-w-lg">
    <Dialog.Header>
      <Dialog.Title>Embed {selectedEmbedForm?.collectionLabel ?? "Form"}</Dialog.Title>
    </Dialog.Header>

    <Dialog.Body>
      <div class="min-w-0 max-w-full space-y-4">
        {#if selectedEmbedForm && !selectedEmbedForm.enabled}<p class="text-sm text-muted-foreground">
            Enable submissions in Settings before using this form.
          </p>{/if}
        <div class="flex gap-2">
          <button
            class="rounded-md px-3 py-1.5 text-sm transition-colors {embedFormat === 'html'
              ? 'bg-primary text-primary-foreground'
              : 'bg-muted text-muted-foreground'}"
            aria-pressed={embedFormat === "html"}
            onclick={() => (embedFormat = "html")}
          >
            HTML Form
          </button>
          <button
            class="rounded-md px-3 py-1.5 text-sm transition-colors {embedFormat === 'iframe'
              ? 'bg-primary text-primary-foreground'
              : 'bg-muted text-muted-foreground'}"
            aria-pressed={embedFormat === "iframe"}
            onclick={() => (embedFormat = "iframe")}
          >
            iFrame
          </button>
        </div>

        <div class="relative min-w-0 max-w-full">
          <textarea
            readonly
            wrap="off"
            aria-label="Embed code"
            rows={embedFormat === "iframe" ? 7 : 12}
            value={embedCode}
            class="block w-full min-w-0 max-w-full max-h-[min(16rem,40dvh)] resize-none overflow-auto rounded-lg bg-muted p-4 pr-14 text-xs font-mono focus-visible:outline-2 focus-visible:outline-ring"
          ></textarea>
          <Button
            variant="outline"
            size="sm"
            class="absolute right-2 top-2"
            aria-label="Copy embed code"
            onclick={async () => {
              try {
                await navigator.clipboard.writeText(embedCode);
                toast.success("Embed code copied");
              } catch {
                toast.error("Could not copy. Select and copy the code manually.");
              }
            }}
          >
            <Copy class="size-3" />
          </Button>
        </div>

        <p class="text-xs text-muted-foreground">
          {#if embedFormat === "html"}
            Paste this code into your website.
          {:else}
            Embeds the hosted form, including CAPTCHA and regional date inputs.
          {/if}
        </p>
      </div>
    </Dialog.Body>

    <Dialog.Footer>
      <Button variant="outline" onclick={() => (showEmbed = false)}>Close</Button>
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>

<!-- Form Builder Dialog -->
<Dialog.Root bind:open={showFormBuilder}>
  <Dialog.Content class="sm:max-w-xl">
    <Dialog.Header>
      <Dialog.Title>Form Fields</Dialog.Title>
      <Dialog.Description>Field changes also update the collection schema.</Dialog.Description>
    </Dialog.Header>

    <Dialog.Body>
      <div class="space-y-3">
        <fieldset disabled={savingSchema} class="min-w-0 space-y-3">
          {#if builderFields.length === 0}
            <div
              class="flex flex-col items-center justify-center rounded-lg border border-dashed py-8"
            >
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
                <div class="flex flex-wrap items-center gap-2 px-3 py-2">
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

                  <div class="min-w-0 flex-1 space-y-1">
                    <p class="break-words text-sm font-medium">{field.label || "Untitled"}</p>
                    <div class="flex flex-wrap gap-1">
                      {#if field.required}<Badge variant="outline" class="text-[10px]">
                          Required
                        </Badge>{/if}<Badge variant="secondary" class="text-[10px]">
                        {field.type}
                      </Badge>
                    </div>
                  </div>
                  <div class="ml-auto flex shrink-0 items-center gap-1">
                    <button
                      aria-label="Move {field.label} up"
                      class="flex size-7 items-center justify-center rounded hover:bg-muted disabled:opacity-30"
                      disabled={builderFields[0]?.id === field.id}
                      onclick={() => moveField(field.id, -1)}
                    >
                      ↑
                    </button>
                    <button
                      aria-label="Move {field.label} down"
                      class="flex size-7 items-center justify-center rounded hover:bg-muted disabled:opacity-30"
                      disabled={builderFields.at(-1)?.id === field.id}
                      onclick={() => moveField(field.id, 1)}
                    >
                      ↓
                    </button>
                    <button
                      class="flex size-7 items-center justify-center rounded text-muted-foreground hover:bg-muted hover:text-foreground"
                      aria-label="Edit {field.label || 'field'}"
                      aria-expanded={editingFieldId === field.id}
                      onclick={() => (editingFieldId = editingFieldId === field.id ? null : field.id)}
                    >
                      <Settings class="size-3.5" />
                    </button>
                    <button
                      class="flex size-7 items-center justify-center rounded text-muted-foreground hover:bg-destructive/10 hover:text-destructive"
                      aria-label="Remove {field.label || 'field'}"
                      onclick={() => removeBuilderField(field.id)}
                    >
                      <X class="size-3.5" />
                    </button>
                  </div>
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
                          <Select.Trigger aria-label="Type for {field.label}" class="h-8 text-xs">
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
                    {#if field.type === "select" || field.type === "multiselect"}
                      <div class="space-y-1">
                        <label for="fb-opts-{field.id}" class="text-xs font-medium">
                          Options (comma-separated)
                        </label>
                        <Input
                          id="fb-opts-{field.id}"
                          bind:value={field.optionsText}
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
        </fieldset>
        {#if schemaError}<p role="alert" class="text-sm text-destructive">{schemaError}</p>{/if}
      </div>
    </Dialog.Body>

    <Dialog.Footer>
      <Button disabled={savingSchema} variant="outline" onclick={() => (showFormBuilder = false)}>
        Cancel
      </Button>
      <Button disabled={savingSchema} onclick={() => void saveFormSchema()}>
        {savingSchema ? "Saving…" : "Save fields"}
      </Button>
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>
