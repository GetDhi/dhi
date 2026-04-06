<script lang="ts">
  import { authApi, type OrganizationTemplate } from "$lib/api/auth";
  import { auth } from "$lib/stores/auth.svelte";
  import { app } from "$lib/stores/app.svelte";
  import { navigate } from "$lib/router";
  import { toast } from "$lib/stores/toast.svelte";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  import { Badge } from "$lib/components/ui/badge";
  import { Switch } from "$lib/components/ui/switch";
  import * as Card from "$lib/components/ui/card";
  import * as Dialog from "$lib/components/ui/dialog";

  let name = $state(auth.user?.organization?.name ?? "");
  let slug = $state(auth.user?.organization?.slug ?? "");
  let description = $state(auth.user?.organization?.description ?? "");
  let saving = $state(false);

  let newName = $state("");
  let newSlug = $state("");
  let newDescription = $state("");
  let creating = $state(false);

  let duplicateName = $state("");
  let duplicateSlug = $state("");
  let duplicateDescription = $state("");
  let duplicateIncludeSpaces = $state(true);
  let duplicateIncludeMembers = $state(true);
  let duplicateIncludeProviders = $state(true);
  let duplicating = $state(false);

  let templateName = $state("");
  let templateSlug = $state("");
  let templateDescription = $state("");
  let templateIncludeSpaces = $state(true);
  let templateIncludeProviders = $state(true);
  let savingTemplate = $state(false);

  let templates = $state<OrganizationTemplate[]>([]);
  let templatesLoading = $state(false);

  let createFromTemplateOpen = $state(false);
  let selectedTemplate = $state<OrganizationTemplate | null>(null);
  let templateOrgName = $state("");
  let templateOrgSlug = $state("");
  let templateOrgDescription = $state("");
  let creatingFromTemplate = $state(false);

  $effect(() => {
    if (auth.user?.organization) {
      name = auth.user.organization.name;
      slug = auth.user.organization.slug;
      description = auth.user.organization.description ?? "";
      if (!duplicateName) {
        duplicateName = `${auth.user.organization.name} Copy`;
      }
      if (!duplicateSlug) {
        duplicateSlug = slugify(`${auth.user.organization.slug}-copy`);
      }
      if (!templateName) {
        templateName = `${auth.user.organization.name} Template`;
      }
      if (!templateSlug) {
        templateSlug = slugify(`${auth.user.organization.slug}-template`);
      }
      if (!templateDescription) {
        templateDescription = auth.user.organization.description ?? "";
      }
    }
  });

  $effect(() => {
    if (!auth.isAuthenticated) return;
    void loadTemplates();
  });

  function slugify(value: string) {
    return value
      .toLowerCase()
      .trim()
      .replace(/[^a-z0-9]+/g, "-")
      .replace(/^-|-$/g, "");
  }

  async function loadTemplates() {
    templatesLoading = true;
    try {
      const { templates: next } = await authApi.organizationTemplates();
      templates = next ?? [];
    } catch {
      templates = [];
    } finally {
      templatesLoading = false;
    }
  }

  async function activateOrganization(user: import("$lib/api/auth").User, successMessage: string) {
    auth.setUser(user);
    app.reset();
    await app.loadSpaces();
    toast.success(successMessage);
    navigate(app.spaces.length > 0 ? "/" : "/spaces/new");
  }

  async function saveOrganization(e: Event) {
    e.preventDefault();
    saving = true;
    try {
      const { organization } = await authApi.updateOrganization({
        name,
        description,
      });
      if (auth.user) {
        auth.setUser({
          ...auth.user,
          organization,
        });
      }
      toast.success("Organization updated");
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to update organization");
    } finally {
      saving = false;
    }
  }

  async function createOrganization(e: Event) {
    e.preventDefault();
    creating = true;
    try {
      const { user } = await authApi.createOrganization({
        name: newName,
        slug: newSlug || slugify(newName),
        description: newDescription,
      });
      await activateOrganization(user, "Organization created");
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to create organization");
    } finally {
      creating = false;
    }
  }

  async function duplicateOrganization(e: Event) {
    e.preventDefault();
    duplicating = true;
    try {
      const { user } = await authApi.duplicateOrganization({
        name: duplicateName,
        slug: duplicateSlug || slugify(duplicateName),
        description: duplicateDescription,
        include_spaces: duplicateIncludeSpaces,
        include_members: duplicateIncludeMembers,
        include_providers: duplicateIncludeProviders,
      });
      await activateOrganization(user, "Organization duplicated");
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to duplicate organization");
    } finally {
      duplicating = false;
    }
  }

  async function saveTemplate(e: Event) {
    e.preventDefault();
    savingTemplate = true;
    try {
      const { template } = await authApi.createOrganizationTemplate({
        name: templateName,
        slug: templateSlug || slugify(templateName),
        description: templateDescription,
        include_spaces: templateIncludeSpaces,
        include_providers: templateIncludeProviders,
      });
      templates = [...templates, template].sort((a, b) => a.created_at.localeCompare(b.created_at));
      toast.success("Template saved");
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to save template");
    } finally {
      savingTemplate = false;
    }
  }

  function openTemplateDialog(template: OrganizationTemplate) {
    selectedTemplate = template;
    templateOrgName = `${template.name} Workspace`;
    templateOrgSlug = slugify(template.slug);
    templateOrgDescription = template.description ?? "";
    createFromTemplateOpen = true;
  }

  async function createFromTemplate(e: Event) {
    e.preventDefault();
    if (!selectedTemplate) return;
    creatingFromTemplate = true;
    try {
      const { user } = await authApi.createOrganizationFromTemplate(selectedTemplate.id, {
        name: templateOrgName,
        slug: templateOrgSlug || slugify(templateOrgName),
        description: templateOrgDescription,
      });
      createFromTemplateOpen = false;
      await activateOrganization(user, "Organization created from template");
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to create organization from template");
    } finally {
      creatingFromTemplate = false;
    }
  }
</script>

<div class="mx-auto max-w-5xl space-y-6">
  <div class="space-y-2">
    <div class="flex items-center gap-3">
      <h1 class="text-2xl font-semibold tracking-tight">Organization</h1>
      <Badge variant="outline">Auth boundary</Badge>
    </div>
    <p class="text-sm text-muted-foreground">
      Manage the organization that owns this account directory, its auth policy,
      and the spaces inside it.
    </p>
  </div>

  <div class="grid gap-6 lg:grid-cols-[1.1fr_0.9fr]">
    <Card.Root>
      <Card.Header>
        <Card.Title>Current organization</Card.Title>
        <Card.Description>
          Update the name and description shown throughout the admin.
        </Card.Description>
      </Card.Header>
      <Card.Content>
        <form class="flex flex-col gap-4" onsubmit={saveOrganization}>
          <div class="flex flex-col gap-2">
            <label for="org-name" class="text-sm font-medium">Name</label>
            <Input id="org-name" bind:value={name} required />
          </div>

          <div class="flex flex-col gap-2">
            <label for="org-slug" class="text-sm font-medium">Slug</label>
            <Input id="org-slug" value={slug} disabled />
          </div>

          <div class="flex flex-col gap-2">
            <label for="org-description" class="text-sm font-medium">Description</label>
            <textarea
              id="org-description"
              bind:value={description}
              rows="4"
              class="min-h-24 w-full rounded-md border bg-background px-3 py-2 text-sm ring-offset-background placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2"
            ></textarea>
          </div>

          <div class="flex justify-end">
            <Button type="submit" disabled={saving}>
              {saving ? "Saving..." : "Save organization"}
            </Button>
          </div>
        </form>
      </Card.Content>
    </Card.Root>

    <Card.Root>
      <Card.Header>
        <Card.Title>Create another organization</Card.Title>
        <Card.Description>
          Start a separate auth boundary for another client, project, or team.
        </Card.Description>
      </Card.Header>
      <Card.Content>
        <form class="flex flex-col gap-4" onsubmit={createOrganization}>
          <div class="flex flex-col gap-2">
            <label for="new-org-name" class="text-sm font-medium">Name</label>
            <Input
              id="new-org-name"
              bind:value={newName}
              oninput={() => {
                if (!newSlug.trim()) newSlug = slugify(newName);
              }}
              required
            />
          </div>

          <div class="flex flex-col gap-2">
            <label for="new-org-slug" class="text-sm font-medium">Slug</label>
            <Input
              id="new-org-slug"
              bind:value={newSlug}
              oninput={() => (newSlug = slugify(newSlug))}
              required
            />
          </div>

          <div class="flex flex-col gap-2">
            <label for="new-org-description" class="text-sm font-medium">Description</label>
            <textarea
              id="new-org-description"
              bind:value={newDescription}
              rows="4"
              class="min-h-24 w-full rounded-md border bg-background px-3 py-2 text-sm ring-offset-background placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2"
            ></textarea>
          </div>

          <div class="rounded-md border bg-muted/30 px-3 py-3 text-sm text-muted-foreground">
            Your current owner account is added to the new organization so you can
            finish setup there immediately.
          </div>

          <Button type="submit" class="w-full" disabled={creating}>
            {creating ? "Creating..." : "Create organization"}
          </Button>
        </form>
      </Card.Content>
    </Card.Root>
  </div>

  <div class="grid gap-6 lg:grid-cols-[1fr_1fr]">
    <Card.Root>
      <Card.Header>
        <Card.Title>Duplicate current organization</Card.Title>
        <Card.Description>
          Clone this organization into a new isolated auth boundary.
        </Card.Description>
      </Card.Header>
      <Card.Content>
        <form class="flex flex-col gap-4" onsubmit={duplicateOrganization}>
          <div class="flex flex-col gap-2">
            <label for="duplicate-name" class="text-sm font-medium">Name</label>
            <Input
              id="duplicate-name"
              bind:value={duplicateName}
              oninput={() => {
                if (!duplicateSlug.trim()) duplicateSlug = slugify(duplicateName);
              }}
              required
            />
          </div>

          <div class="flex flex-col gap-2">
            <label for="duplicate-slug" class="text-sm font-medium">Slug</label>
            <Input
              id="duplicate-slug"
              bind:value={duplicateSlug}
              oninput={() => (duplicateSlug = slugify(duplicateSlug))}
              required
            />
          </div>

          <div class="flex flex-col gap-2">
            <label for="duplicate-description" class="text-sm font-medium">Description</label>
            <textarea
              id="duplicate-description"
              bind:value={duplicateDescription}
              rows="3"
              class="min-h-20 w-full rounded-md border bg-background px-3 py-2 text-sm ring-offset-background placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2"
            ></textarea>
          </div>

          <div class="flex flex-col gap-3 rounded-md border px-3 py-3">
            <div class="flex items-center justify-between gap-4">
              <div class="space-y-1">
                <p class="text-sm font-medium">Copy spaces</p>
                <p class="text-xs text-muted-foreground">Bring over site settings, collections, entries, roles, and per-space 2FA policy.</p>
              </div>
              <Switch bind:checked={duplicateIncludeSpaces} />
            </div>

            <div class="flex items-center justify-between gap-4">
              <div class="space-y-1">
                <p class="text-sm font-medium">Copy members</p>
                <p class="text-xs text-muted-foreground">Create separate organization accounts for current members. They will need to reset their passwords before first sign-in.</p>
              </div>
              <Switch bind:checked={duplicateIncludeMembers} disabled={!duplicateIncludeSpaces} />
            </div>

            <div class="flex items-center justify-between gap-4">
              <div class="space-y-1">
                <p class="text-sm font-medium">Copy provider placeholders</p>
                <p class="text-xs text-muted-foreground">Bring over client IDs and OIDC metadata without carrying client secrets.</p>
              </div>
              <Switch bind:checked={duplicateIncludeProviders} />
            </div>
          </div>

          <Button type="submit" disabled={duplicating}>
            {duplicating ? "Duplicating..." : "Duplicate organization"}
          </Button>
        </form>
      </Card.Content>
    </Card.Root>

    <Card.Root>
      <Card.Header>
        <Card.Title>Save current organization as template</Card.Title>
        <Card.Description>
          Capture this organization’s policy and optionally its spaces as a reusable starting point.
        </Card.Description>
      </Card.Header>
      <Card.Content>
        <form class="flex flex-col gap-4" onsubmit={saveTemplate}>
          <div class="flex flex-col gap-2">
            <label for="template-name" class="text-sm font-medium">Template name</label>
            <Input
              id="template-name"
              bind:value={templateName}
              oninput={() => {
                if (!templateSlug.trim()) templateSlug = slugify(templateName);
              }}
              required
            />
          </div>

          <div class="flex flex-col gap-2">
            <label for="template-slug" class="text-sm font-medium">Template slug</label>
            <Input
              id="template-slug"
              bind:value={templateSlug}
              oninput={() => (templateSlug = slugify(templateSlug))}
              required
            />
          </div>

          <div class="flex flex-col gap-2">
            <label for="template-description" class="text-sm font-medium">Description</label>
            <textarea
              id="template-description"
              bind:value={templateDescription}
              rows="3"
              class="min-h-20 w-full rounded-md border bg-background px-3 py-2 text-sm ring-offset-background placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2"
            ></textarea>
          </div>

          <div class="flex flex-col gap-3 rounded-md border px-3 py-3">
            <div class="flex items-center justify-between gap-4">
              <div class="space-y-1">
                <p class="text-sm font-medium">Include spaces</p>
                <p class="text-xs text-muted-foreground">Store site structure, content, roles, and 2FA policy for each current space.</p>
              </div>
              <Switch bind:checked={templateIncludeSpaces} />
            </div>

            <div class="flex items-center justify-between gap-4">
              <div class="space-y-1">
                <p class="text-sm font-medium">Include provider placeholders</p>
                <p class="text-xs text-muted-foreground">Store OAuth client IDs and OIDC metadata without secrets.</p>
              </div>
              <Switch bind:checked={templateIncludeProviders} />
            </div>
          </div>

          <Button type="submit" disabled={savingTemplate}>
            {savingTemplate ? "Saving..." : "Save template"}
          </Button>
        </form>
      </Card.Content>
    </Card.Root>
  </div>

  <Card.Root>
    <Card.Header>
      <Card.Title>Organization templates</Card.Title>
      <Card.Description>
        Reuse saved organization structures without sharing credentials, sessions, MFA state, or provider secrets.
      </Card.Description>
    </Card.Header>
    <Card.Content>
      {#if templatesLoading}
        <p class="text-sm text-muted-foreground">Loading templates...</p>
      {:else if templates.length === 0}
        <p class="text-sm text-muted-foreground">No organization templates saved yet.</p>
      {:else}
        <div class="flex flex-col gap-3">
          {#each templates as template}
            <div class="flex flex-col gap-3 rounded-md border px-4 py-4 sm:flex-row sm:items-start sm:justify-between">
              <div class="space-y-2">
                <div class="flex items-center gap-2">
                  <p class="font-medium">{template.name}</p>
                  <Badge variant="outline">{template.slug}</Badge>
                </div>
                {#if template.description}
                  <p class="text-sm text-muted-foreground">{template.description}</p>
                {/if}
                <div class="flex flex-wrap gap-2 text-xs text-muted-foreground">
                  <span>{template.space_count} space{template.space_count === 1 ? "" : "s"}</span>
                  <span>{template.provider_count} provider placeholder{template.provider_count === 1 ? "" : "s"}</span>
                </div>
              </div>

              <Button variant="outline" onclick={() => openTemplateDialog(template)}>
                Use template
              </Button>
            </div>
          {/each}
        </div>
      {/if}
    </Card.Content>
  </Card.Root>
</div>

<Dialog.Root bind:open={createFromTemplateOpen}>
  <Dialog.Content class="sm:max-w-lg">
    <Dialog.Header>
      <Dialog.Title>Create organization from template</Dialog.Title>
      <Dialog.Description>
        {#if selectedTemplate}
          Start a new organization from {selectedTemplate.name}. Secrets, sessions, MFA state, and linked accounts are not copied.
        {/if}
      </Dialog.Description>
    </Dialog.Header>

    <form class="flex flex-col gap-4" onsubmit={createFromTemplate}>
      <div class="flex flex-col gap-2">
        <label for="template-org-name" class="text-sm font-medium">Organization name</label>
        <Input
          id="template-org-name"
          bind:value={templateOrgName}
          oninput={() => {
            if (!templateOrgSlug.trim()) templateOrgSlug = slugify(templateOrgName);
          }}
          required
        />
      </div>

      <div class="flex flex-col gap-2">
        <label for="template-org-slug" class="text-sm font-medium">Slug</label>
        <Input
          id="template-org-slug"
          bind:value={templateOrgSlug}
          oninput={() => (templateOrgSlug = slugify(templateOrgSlug))}
          required
        />
      </div>

      <div class="flex flex-col gap-2">
        <label for="template-org-description" class="text-sm font-medium">Description</label>
        <textarea
          id="template-org-description"
          bind:value={templateOrgDescription}
          rows="3"
          class="min-h-20 w-full rounded-md border bg-background px-3 py-2 text-sm ring-offset-background placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2"
        ></textarea>
      </div>

      <Dialog.Footer>
        <Button variant="outline" type="button" onclick={() => (createFromTemplateOpen = false)}>
          Cancel
        </Button>
        <Button type="submit" disabled={creatingFromTemplate || !selectedTemplate}>
          {creatingFromTemplate ? "Creating..." : "Create organization"}
        </Button>
      </Dialog.Footer>
    </form>
  </Dialog.Content>
</Dialog.Root>
