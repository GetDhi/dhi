<script lang="ts">
  import OrganizationAccess from "$lib/components/OrganizationAccess.svelte";
  import { untrack } from "svelte";
  import { authApi, type OrganizationTemplate, type User } from "$lib/api/auth";
  import { auth } from "$lib/stores/auth.svelte";
  import { app } from "$lib/stores/app.svelte";
  import { adminAddress, navigate } from "$lib/router";
  import { toast } from "$lib/stores/toast.svelte";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  import { Switch } from "$lib/components/ui/switch";
  import * as Dialog from "$lib/components/ui/dialog";

  let organization = $derived(auth.user?.organization);
  let owner = $derived(auth.user?.is_owner === true);
  let name = $state("");
  let description = $state("");
  let saving = $state(false);
  let saveError = $state("");
  let changed = $derived(
    name.trim() !== organization?.name ||
      description.trim() !== (organization?.description ?? ""),
  );
  let templates = $state<OrganizationTemplate[]>([]);
  let templatesLoading = $state(true);
  let templatesError = $state("");
  let loadVersion = 0;
  type Action = "create" | "duplicate" | "template" | "use";
  let action = $state<Action | null>(null);
  let selectedTemplate = $state<OrganizationTemplate | null>(null);
  let draftName = $state("");
  let draftPassword = $state("");
  let confirmPassword = $state("");
  let draftSlug = $state("");
  let draftDescription = $state("");
  let slugEdited = $state(false);
  let includeSpaces = $state(true);
  let includeMembers = $state(true);
  let includeProviders = $state(true);
  let busy = $state(false);
  let actionError = $state("");
  let title = $derived(
    action === "duplicate"
      ? "Duplicate organization"
      : action === "template"
        ? "Save as template"
        : action === "use"
          ? "Create from template"
          : "Create organization",
  );
  const textareaClass =
    "min-h-20 w-full rounded-md border bg-background px-3 py-2 text-sm focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring";

  $effect(() => {
    const current = organization;
    untrack(() => {
      name = current?.name ?? "";
      description = current?.description ?? "";
      saveError = "";
    });
  });

  $effect(() => {
    const id = organization?.id;
    const allowed = owner;
    untrack(() => {
      templates = [];
      if (id && allowed) void loadTemplates();
    });
    return () => {
      loadVersion++;
    };
  });

  function slugify(value: string) {
    return value
      .toLowerCase()
      .trim()
      .replace(/[^a-z0-9]+/g, "-")
      .replace(/^-|-$/g, "");
  }

  async function loadTemplates() {
    const version = ++loadVersion;
    templatesLoading = true;
    templatesError = "";
    try {
      const response = await authApi.organizationTemplates();
      if (version === loadVersion) templates = response.templates ?? [];
    } catch {
      if (version === loadVersion)
        templatesError = "Templates could not be loaded.";
    } finally {
      if (version === loadVersion) templatesLoading = false;
    }
  }

  async function saveOrganization(event: Event) {
    event.preventDefault();
    if (!owner || saving || busy || !name.trim() || !changed) return;
    saving = true;
    saveError = "";
    try {
      const { organization: updated } = await authApi.updateOrganization({
        name: name.trim(),
        description: description.trim(),
      });
      if (auth.user) auth.setUser({ ...auth.user, organization: updated });
      toast.success("Organization saved");
    } catch (error) {
      saveError =
        error instanceof Error
          ? error.message
          : "Organization could not be saved.";
    } finally {
      saving = false;
    }
  }

  function openAction(
    next: Action,
    template: OrganizationTemplate | null = null,
  ) {
    if (!owner || saving || busy) return;
    selectedTemplate = template;
    draftName =
      next === "duplicate"
        ? `${organization?.name ?? ""} Copy`
        : next === "template"
          ? `${organization?.name ?? ""} Template`
          : template
            ? `${template.name} Organization`
            : "";
    draftSlug = slugify(draftName);
    draftDescription =
      next === "create"
        ? ""
        : (template?.description ?? organization?.description ?? "");
    slugEdited = false;
    includeSpaces = true;
    includeMembers = true;
    includeProviders = true;
    actionError = "";
    draftPassword = ""; confirmPassword = "";
    action = next;
  }

  async function activateOrganization(user: User) {
    // The server has already changed the session; never allow a retry of creation
    // when only the subsequent space request fails.
    auth.setUser(user);
    app.reset();
    action = null;
    toast.success("Organization created");
    try {
      await app.loadSpaces();
      navigate(app.spaces.length ? "/" : "/spaces/new");
    } catch {
      toast.error(
        "Organization created, but spaces could not be loaded. Reload to try again.",
      );
      navigate("/");
    }
  }

  async function submitAction(event: Event) {
    event.preventDefault();
    if (!owner || busy || !action || !draftName.trim() || !draftSlug) return;
    if (action !== "template" && draftPassword !== confirmPassword) {actionError = "Passwords do not match."; return;}
    busy = true;
    actionError = "";
    const data = {
      name: draftName.trim(),
      slug: draftSlug,
      description: draftDescription.trim(),
      password: draftPassword,
    };
    try {
      if (action === "template") {
        const { template } = await authApi.createOrganizationTemplate({
          ...data,
          include_spaces: includeSpaces,
          include_providers: includeProviders,
        });
        templates = [...templates, template];
        action = null;
        toast.success("Template saved");
        void loadTemplates();
      } else {
        const created =
          action === "duplicate"
            ? await authApi.duplicateOrganization({
                ...data,
                include_spaces: includeSpaces,
                include_members: includeMembers,
                include_providers: includeProviders,
              })
            : action === "use" && selectedTemplate
              ? await authApi.createOrganizationFromTemplate(
                  selectedTemplate.id,
                  data,
                )
              : await authApi.createOrganization(data);
        draftPassword = ""; confirmPassword = "";
        if (created.mfa_enrollment_required && created.enrollment_token) {
          action = null;
          toast.success("Organization created. Set up two-factor authentication to continue.");
          navigate(`/login?add=1&org=${encodeURIComponent(created.user.organization.slug)}&enroll_token=${encodeURIComponent(created.enrollment_token)}`);
          return;
        }
        await activateOrganization(created.user);
      }
    } catch (error) {
      actionError =
        error instanceof Error
          ? error.message
          : "Could not complete this action.";
    } finally {
      busy = false;
    }
  }
</script>

<div class="min-w-0 space-y-6">
  <div class="flex flex-wrap items-center justify-between gap-3">
    <h1 class="text-2xl font-semibold tracking-tight">Organization</h1>
    {#if owner && adminAddress.shared}
      <div class="flex flex-wrap gap-2">
        <Button
          variant="outline"
          disabled={saving || busy}
          onclick={() => openAction("duplicate")}
        >
          Duplicate
        </Button>
        <Button disabled={saving || busy} onclick={() => openAction("create")}>
          Create organization
        </Button>
      </div>
    {/if}
  </div>

  {#if !owner}<p class="text-sm text-muted-foreground">
      Only organization owners can change these settings and manage templates.
    </p>{/if}
  <form class="max-w-2xl space-y-4" onsubmit={saveOrganization}>
    <fieldset disabled={!owner || saving || busy} class="min-w-0 space-y-4">
      <div class="grid gap-4 sm:grid-cols-2">
        <div class="space-y-2">
          <label for="org-name" class="text-sm font-medium">Name</label>
          <Input id="org-name" bind:value={name} required />
        </div>
        <div class="space-y-2">
          <label for="org-slug" class="text-sm font-medium">Slug</label>
          <Input
            id="org-slug"
            value={organization?.slug ?? ""}
            readonly
            aria-describedby="slug-help"
          />
          <p id="slug-help" class="text-xs text-muted-foreground">
            Used at sign-in. Cannot be changed.
          </p>
        </div>
      </div>
      <div class="space-y-2">
        <label for="org-description" class="text-sm font-medium">
          Description <span class="font-normal text-muted-foreground">
            (optional)
          </span>
        </label>
        <textarea
          id="org-description"
          bind:value={description}
          rows="3"
          class={textareaClass}></textarea>
      </div>
    </fieldset>
    {#if saveError}<p role="alert" class="text-sm text-destructive">
        {saveError}
      </p>{/if}
    {#if owner}
      <div class="flex justify-end">
        <Button
          type="submit"
          disabled={saving || busy || !changed || !name.trim()}
        >
          {saving ? "Saving…" : "Save changes"}
        </Button>
      </div>
    {/if}
  </form>

  {#if owner}
    <section
      class="min-w-0 space-y-3 border-t pt-5"
      aria-labelledby="templates-title"
    >
      <div class="flex flex-wrap items-center justify-between gap-3">
        <h2 id="templates-title" class="text-lg font-semibold">Templates</h2>
        <Button
          variant="outline"
          disabled={saving || busy}
          onclick={() => openAction("template")}
        >
          Save as template
        </Button>
      </div>
      <div aria-busy={templatesLoading} class="min-h-24 rounded-lg border">
        {#if templatesError}
          <div class="flex flex-wrap items-center justify-center gap-3 p-6">
            <p role="alert" class="text-sm text-destructive">
              {templatesError}
            </p>
            <Button variant="outline" onclick={loadTemplates}>Retry</Button>
          </div>
        {:else if templatesLoading}
          <p
            role="status"
            class="p-6 text-center text-sm text-muted-foreground"
          >
            Loading templates…
          </p>
        {:else if templates.length === 0}
          <p class="p-6 text-center text-sm text-muted-foreground">
            No templates yet. Save this organization as a reusable starting
            point.
          </p>
        {:else}
          <div class="divide-y">
            {#each templates as template (template.id)}
              <div
                class="flex flex-col gap-3 p-4 sm:flex-row sm:items-center sm:justify-between"
              >
                <div class="min-w-0 space-y-1 [overflow-wrap:anywhere]">
                  <p class="font-medium">
                    {template.name}
                    <span
                      class="ml-2 text-xs font-normal text-muted-foreground"
                    >
                      {template.slug}
                    </span>
                  </p>
                  {#if template.description}<p
                      class="text-sm text-muted-foreground whitespace-pre-wrap"
                    >
                      {template.description}
                    </p>{/if}
                  <p class="text-xs text-muted-foreground">
                    {template.space_count} space{template.space_count === 1
                      ? ""
                      : "s"} · {template.provider_count} provider configuration{template.provider_count ===
                    1
                      ? ""
                      : "s"}
                  </p>
                </div>
                <Button
                  variant="outline"
                  class="shrink-0 self-start sm:self-auto"
                  disabled={saving || busy || !adminAddress.shared}
                  aria-label={`Use template ${template.name}`}
                  onclick={() => openAction("use", template)}
                >
                  Use template
                </Button>
              </div>
            {/each}
          </div>
        {/if}
      </div>
    </section>
  {/if}
 {#if owner}<OrganizationAccess />{/if}
</div>

<Dialog.Root
  open={action !== null}
  onOpenChange={(open) => {
    if (!open && !busy) action = null;
  }}
>
  <Dialog.Content
    class="sm:max-w-lg"
    showCloseButton={!busy}
    escapeKeydownBehavior={busy ? "ignore" : "close"}
    interactOutsideBehavior={busy ? "ignore" : "close"}
  >
    <Dialog.Header>
      <Dialog.Title>{title}</Dialog.Title>
      <Dialog.Description class="[overflow-wrap:anywhere]">
        {#if action === "template"}Save the current organization’s security
          policy and selected settings. Members and credentials are excluded.
        {:else if action === "use"}Use {selectedTemplate?.name}. You’ll switch
          to the new organization as its owner.
        {:else if action === "duplicate"}Copy the current organization’s
          security policy and selected data. You’ll switch to the copy as its
          owner.
        {:else}You’ll switch to the new organization as its owner, with a separate account and an explicit password.{/if}
      </Dialog.Description>
    </Dialog.Header>
    <form onsubmit={submitAction}>
      <Dialog.Body>
        <fieldset disabled={busy} class="min-w-0 space-y-4">
          <div class="space-y-2">
            <label for="draft-name" class="text-sm font-medium">
              {action === "template" ? "Template name" : "Organization name"}
            </label>
            <Input
              id="draft-name"
              bind:value={draftName}
              oninput={(event) => {
                if (!slugEdited) draftSlug = slugify(event.currentTarget.value);
              }}
              required
            />
          </div>
          <div class="space-y-2">
            <label for="draft-slug" class="text-sm font-medium">Slug</label>
            <Input
              id="draft-slug"
              bind:value={draftSlug}
              oninput={(event) => {
                slugEdited = true;
                draftSlug = event.currentTarget.value
                  .toLowerCase()
                  .replace(/[^a-z0-9-]/g, "-");
              }}
              onblur={() => {
                draftSlug = slugify(draftSlug);
              }}
              pattern="[a-z0-9]+(-[a-z0-9]+)*"
              title="Use lowercase letters, numbers, and single hyphens between words."
              required
              aria-describedby="draft-slug-help"
            />
            <p id="draft-slug-help" class="text-xs text-muted-foreground">
              {action === "template"
                ? "A unique template identifier."
                : "A unique sign-in identifier. Cannot be changed later."}
            </p>
          </div>
          <div class="space-y-2">
            <label for="draft-description" class="text-sm font-medium">
              Description <span class="font-normal text-muted-foreground">
                (optional)
              </span>
            </label>
            <textarea
              id="draft-description"
              bind:value={draftDescription}
              rows="2"
              class={textareaClass}></textarea>
          </div>
          {#if action !== "template"}
            <div class="space-y-2"><label for="owner-email" class="text-sm font-medium">Owner email</label><Input id="owner-email" type="email" value={auth.user?.email ?? ""} readonly autocomplete="username" /></div>
            <div class="space-y-2"><label for="owner-password" class="text-sm font-medium">Password for the new organization</label><Input id="owner-password" type="password" bind:value={draftPassword} required autocomplete="new-password" /><p class="text-xs text-muted-foreground">This is a separate account. Its password is independent of your current account.</p></div>
            <div class="space-y-2"><label for="owner-password-confirm" class="text-sm font-medium">Confirm password</label><Input id="owner-password-confirm" type="password" bind:value={confirmPassword} required autocomplete="new-password" /></div>
          {/if}
          {#if action === "duplicate" || action === "template"}
            <div class="divide-y rounded-md border px-3">
              <div class="flex items-center justify-between gap-4 py-3">
                <div>
                  <label for="include-spaces" class="text-sm font-medium">
                    Include spaces
                  </label>
                  <p id="spaces-help" class="text-xs text-muted-foreground">
                    Site settings, content, collections, roles, and two-factor
                    policies. Copied spaces get new URLs.
                  </p>
                </div>
                <Switch
                  id="include-spaces"
                  bind:checked={includeSpaces}
                  aria-describedby="spaces-help"
                />
              </div>
              {#if action === "duplicate"}
                <div class="flex items-center justify-between gap-4 py-3">
                  <div>
                    <label for="include-members" class="text-sm font-medium">
                      Include members
                    </label>
                    <p id="members-help" class="text-xs text-muted-foreground">
                      Pending invitations. Members must accept and set a password before signing in.
                    </p>
                  </div>
                  <Switch
                    id="include-members"
                    bind:checked={includeMembers}
                    aria-describedby="members-help"
                  />
                </div>
              {/if}
              <div class="flex items-center justify-between gap-4 py-3">
                <div>
                  <label for="include-providers" class="text-sm font-medium">
                    Include sign-in providers
                  </label>
                  <p id="providers-help" class="text-xs text-muted-foreground">
                    Client IDs and provider settings only. Add secrets and enable
                    providers after creation.
                  </p>
                </div>
                <Switch
                  id="include-providers"
                  bind:checked={includeProviders}
                  aria-describedby="providers-help"
                />
              </div>
            </div>
          {/if}
          {#if includeSpaces && (action === "duplicate" || action === "template")}
            <p class="text-xs text-muted-foreground">
              Uploaded files and embedded links keep their original references.
            </p>
          {/if}
          {#if action !== "template" && action !== "create"}<p
              class="text-xs text-muted-foreground"
            >
              Sessions, linked accounts, and two-factor setup are not copied.
            </p>{/if}
        </fieldset>
        {#if actionError}<p
            role="alert"
            class="text-sm text-destructive [overflow-wrap:anywhere]"
          >
            {actionError}
          </p>{/if}
      </Dialog.Body>
      <Dialog.Footer>
        <Button
          variant="outline"
          disabled={busy}
          onclick={() => {
            action = null;
          }}
        >
          Cancel
        </Button>
        <Button
          type="submit"
          disabled={busy || !draftName.trim() || !draftSlug}
        >
          {busy
            ? action === "template"
              ? "Saving…"
              : "Creating…"
            : action === "template"
              ? "Save template"
              : action === "duplicate"
                ? "Duplicate organization"
                : "Create organization"}
        </Button>
      </Dialog.Footer>
    </form>
  </Dialog.Content>
</Dialog.Root>
