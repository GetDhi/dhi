<script lang="ts">
  import { app } from "$lib/stores/app.svelte";
  import { auth } from "$lib/stores/auth.svelte";
  import { toast } from "$lib/stores/toast.svelte";
  import {
    spacesApi,
    type SiteSettings,
    type NavigationItem,
    type Domain,
    type SpaceExport,
    type ImportValidationResult,
    type SpaceTransferPreflight,
    type CommentPolicy,
  } from "$lib/api/spaces";
  import { authApi, type Organization } from "$lib/api/auth";
  import { navigate } from "$lib/router";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  import { Badge } from "$lib/components/ui/badge";
  import { Switch } from "$lib/components/ui/switch";
  import { Separator } from "$lib/components/ui/separator";
  import * as Card from "$lib/components/ui/card";
  import * as Tabs from "$lib/components/ui/tabs";
  import * as Dialog from "$lib/components/ui/dialog";
  import * as AlertDialog from "$lib/components/ui/alert-dialog";
  import * as Tooltip from "$lib/components/ui/tooltip";
  import {
    Loader2,
    Save,
    Plus,
    Trash2,
    GripVertical,
    Globe,
    Download,
    Copy,
    Upload,
    Mail,
    CheckCircle,
    Clock,
    ExternalLink,
    X,
    Paintbrush,
    Check,
    Pencil,
    RefreshCw,
    ShieldAlert,
  } from "@lucide/svelte";

  import { assetsApi } from "$lib/api/assets";
  import * as Select from "$lib/components/ui/select";

  let activeTab = $state("general");
  let loading = $state(true);

  // General settings
  let siteName = $state("");
  let tagline = $state("");
  let logoUrl = $state("");
  let timezone = $state("UTC");
  let dateFormat = $state("MMM D, YYYY");
  let seoTitleSuffix = $state("");
  let seoDescription = $state("");
  let postsPerPage = $state(10);
  let proposalBaseSnapshotRetentionDays = $state(90);
  let savingGeneral = $state(false);
  let uploadingLogo = $state(false);

  const TIMEZONES = [
    "UTC", "America/New_York", "America/Chicago", "America/Denver",
    "America/Los_Angeles", "Europe/London", "Europe/Paris", "Europe/Berlin",
    "Asia/Tokyo", "Asia/Shanghai", "Asia/Kolkata", "Asia/Dubai",
    "Australia/Sydney", "Pacific/Auckland",
  ];

  const DATE_FORMATS = [
    { value: "MMM D, YYYY", label: "Jan 1, 2025" },
    { value: "DD/MM/YYYY", label: "01/01/2025" },
    { value: "MM/DD/YYYY", label: "01/01/2025 (US)" },
    { value: "YYYY-MM-DD", label: "2025-01-01 (ISO)" },
    { value: "D MMMM YYYY", label: "1 January 2025" },
  ];

  // Appearance
  let themeKey = $state("default");
  let accentColor = $state("#6366f1");
  let themeShowSidebar = $state(false);
  let themeFooterText = $state("");
  let themeCommentsLayout = $state<"split" | "stacked">("split");
  let themeCommentsShowCount = $state(true);
  let themeCommentsEyebrow = $state("Discussion");
  let themeCommentsTitle = $state("Comments");
  let themeCommentsEmptyTitle = $state("No approved comments yet");
  let themeCommentsEmptyBody = $state("Be the first reader to join the conversation.");
  let themeCommentsFormEyebrow = $state("Join in");
  let themeCommentsFormTitle = $state("Leave a comment");
  let themeCommentsSubmitLabel = $state("Submit comment");
  let themeCommentsReplyLabel = $state("Reply");
  let themeCommentsCancelReplyLabel = $state("Cancel reply");
  let themeCommentsClosedTitle = $state("Comments are closed");
  let themeCommentsSuccessPending = $state("Comment submitted. It will appear once approved.");
  let themeCommentsSuccessApproved = $state("Comment posted. Refresh the page if it does not appear immediately.");
  let navItems = $state<NavigationItem[]>([]);
  let savingAppearance = $state(false);
  let adminTableDensity = $state<"compact" | "default" | "comfortable">("default");
  let savingAdminPreferences = $state(false);

  const LIVE_THEME_OPTIONS = [
    {
      key: "default",
      label: "Default",
      description: "Clean, minimal publishing theme for blogs, pages, and links",
    },
  ];

  const PLANNED_THEME_OPTIONS = [
    {
      key: "editorial",
      label: "Editorial",
      description: "Magazine-style layout planned for a later theme pass",
    },
    {
      key: "docs",
      label: "Documentation",
      description: "Technical docs theme planned for a later theme pass",
    },
    {
      key: "portfolio",
      label: "Portfolio",
      description: "Visual showcase theme planned for a later theme pass",
    },
    {
      key: "storefront",
      label: "Storefront",
      description: "Product-focused theme planned for a later theme pass",
    },
  ];

  const ACCENT_PRESETS = [
    { color: "#6366f1", label: "Indigo" },
    { color: "#3b82f6", label: "Blue" },
    { color: "#10b981", label: "Emerald" },
    { color: "#f59e0b", label: "Amber" },
    { color: "#ef4444", label: "Red" },
    { color: "#ec4899", label: "Pink" },
    { color: "#8b5cf6", label: "Violet" },
    { color: "#06b6d4", label: "Cyan" },
    { color: "#f97316", label: "Orange" },
    { color: "#64748b", label: "Slate" },
  ];

  // Domains
  let domains = $state<Domain[]>([]);
  let domainsLoading = $state(false);
  let showAddDomain = $state(false);
  let editingDomain = $state<Domain | null>(null);
  let newDomain = $state("");
  let newDomainPrimary = $state(false);
  let addingDomain = $state(false);
  let deletingDomain = $state<Domain | null>(null);
  let deleteDomainPending = $state(false);
  let showDeleteDomain = $state(false);

  // Domain verification
  let verifyingDomain = $state<string | null>(null);
  let refreshingDomain = $state<string | null>(null);

  // Import/Export
  let exporting = $state(false);
  let duplicating = $state(false);
  let duplicateName = $state("");
  let duplicateSlug = $state("");
  let importFile = $state<File | null>(null);
  let importing = $state(false);
  let showImportConfirm = $state(false);
  let importPreview = $state<SpaceExport | null>(null);
  let importValidation = $state<ImportValidationResult | null>(null);
  let organizations = $state<Organization[]>([]);
  let organizationsLoaded = $state(false);
  let organizationsLoading = $state(false);
  let transferTargetOrgSlug = $state("");
  let transferPreview = $state<SpaceTransferPreflight | null>(null);
  let transfering = $state(false);
  let loadingTransferPreview = $state(false);
  let showTransferConfirm = $state(false);

  // Email
  let smtpHost = $state("");
  let smtpFrom = $state("");
  let smtpFromName = $state("");
  let smtpReplyTo = $state("");
  let smtpFooterText = $state("");
  let smtpFooterHtml = $state("");
  let savingEmail = $state(false);
  let savingComments = $state(false);

  let commentsEnabled = $state(true);
  let commentModerationMode = $state<"premoderated" | "auto_approve">("premoderated");
  let commentRepliesEnabled = $state(true);
  let commentMaxNestingDepth = $state(3);
  let commentAnonymousAllowed = $state(true);
  let commentEmailRequired = $state(true);
  let commentRateLimit = $state<"relaxed" | "standard" | "strict">("standard");
  let commentMaxLinks = $state(2);
  let commentSpamCheckEnabled = $state(true);
  let commentCloseAfterDays = $state(0);
  let commentRequireLogin = $state(false);
  let commentPublishedOnly = $state(true);
  let commentEmitAutomationEvents = $state(true);
  let commentNotificationEmailEnabled = $state(false);

  $effect(() => {
    if (app.currentSpace) {
      loadSettings();
    }
  });

  $effect(() => {
    if (!organizationsLoaded && !organizationsLoading) {
      void loadOrganizations();
    }
  });

  async function loadSettings() {
    loading = true;
    try {
      const { space } = await spacesApi.get(app.currentSpace!.slug);
      const settings = (space.site ?? {}) as Partial<SiteSettings>;
      siteName = settings.site_name ?? space.name;
      tagline = settings.tagline ?? "";
      seoTitleSuffix = settings.seo?.title_suffix ?? "";
      seoDescription = settings.seo?.description ?? "";
      postsPerPage = settings.posts_per_page ?? 10;
      proposalBaseSnapshotRetentionDays = Math.max(0, settings.proposals?.base_snapshot_retention_days ?? 90);
      navItems = settings.navigation ?? [];
      themeKey = settings.theme?.key ?? "default";
      accentColor =
        (settings.theme?.settings?.accent_color as string) ?? "#6366f1";
      themeShowSidebar = !!settings.theme?.settings?.show_sidebar;
      themeFooterText = (settings.theme?.settings?.footer_text as string) ?? "";
      themeCommentsLayout =
        ((settings.theme?.settings?.comments_layout as "split" | "stacked") ??
          "split");
      themeCommentsShowCount =
        settings.theme?.settings?.comments_show_count !== false;
      themeCommentsEyebrow =
        (settings.theme?.settings?.comments_eyebrow as string) ?? "Discussion";
      themeCommentsTitle =
        (settings.theme?.settings?.comments_title as string) ?? "Comments";
      themeCommentsEmptyTitle =
        (settings.theme?.settings?.comments_empty_title as string) ??
        "No approved comments yet";
      themeCommentsEmptyBody =
        (settings.theme?.settings?.comments_empty_body as string) ??
        "Be the first reader to join the conversation.";
      themeCommentsFormEyebrow =
        (settings.theme?.settings?.comments_form_eyebrow as string) ??
        "Join in";
      themeCommentsFormTitle =
        (settings.theme?.settings?.comments_form_title as string) ??
        "Leave a comment";
      themeCommentsSubmitLabel =
        (settings.theme?.settings?.comments_submit_label as string) ??
        "Submit comment";
      themeCommentsReplyLabel =
        (settings.theme?.settings?.comments_reply_label as string) ?? "Reply";
      themeCommentsCancelReplyLabel =
        (settings.theme?.settings?.comments_cancel_reply_label as string) ??
        "Cancel reply";
      themeCommentsClosedTitle =
        (settings.theme?.settings?.comments_closed_title as string) ??
        "Comments are closed";
      themeCommentsSuccessPending =
        (settings.theme?.settings?.comments_success_pending as string) ??
        "Comment submitted. It will appear once approved.";
      themeCommentsSuccessApproved =
        (settings.theme?.settings?.comments_success_approved as string) ??
        "Comment posted. Refresh the page if it does not appear immediately.";
      adminTableDensity =
        auth.user?.preferences?.admin?.table_density === "compact"
          || auth.user?.preferences?.admin?.table_density === "comfortable"
          ? auth.user.preferences.admin.table_density
          : "default";
      logoUrl = settings.logo_url ?? "";
      smtpFromName = settings.email?.from_name ?? settings.site_name ?? space.name;
      smtpFrom = settings.email?.from_email ?? "";
      smtpReplyTo = settings.email?.reply_to_email ?? "";
      smtpFooterText = settings.email?.footer_text ?? "";
      smtpFooterHtml = settings.email?.footer_html ?? "";
      const comments = settings.comments ?? defaultCommentPolicy();
      commentsEnabled = comments.enabled;
      commentModerationMode = comments.moderation_mode;
      commentRepliesEnabled = comments.replies_enabled;
      commentMaxNestingDepth = comments.max_nesting_depth;
      commentAnonymousAllowed = comments.anonymous_allowed;
      commentEmailRequired = comments.email_required;
      commentRateLimit = comments.rate_limit;
      commentMaxLinks = comments.max_links;
      commentSpamCheckEnabled = comments.spam_check_enabled;
      commentCloseAfterDays = comments.close_after_days;
      commentRequireLogin = comments.require_login;
      commentPublishedOnly = comments.published_only;
      commentEmitAutomationEvents = comments.emit_automation_events;
      commentNotificationEmailEnabled = comments.notification_email_enabled;
      timezone = "UTC";
      dateFormat = "MMM D, YYYY";
      duplicateName = `${space.name} Copy`;
      duplicateSlug = duplicateSlugify(`${space.slug}-copy`);
    } catch {
      toast.error("Failed to load settings");
    } finally {
      loading = false;
    }
  }

  async function loadOrganizations() {
    organizationsLoading = true;
    try {
      const { organizations: next } = await authApi.organizations();
      organizations = next ?? [];
    } catch {
      organizations = [];
    } finally {
      organizationsLoading = false;
      organizationsLoaded = true;
    }
  }

  async function handleLogoUpload(e: Event) {
    const input = e.target as HTMLInputElement;
    const file = input.files?.[0];
    if (!file || !app.currentSpace) return;
    uploadingLogo = true;
    try {
      const res = await assetsApi.upload(app.currentSpace.slug, file);
      logoUrl = res.asset?.url ?? "";
      toast.success("Logo uploaded");
    } catch {
      toast.error("Failed to upload logo");
    } finally {
      uploadingLogo = false;
    }
  }

  async function saveGeneral() {
    if (!app.currentSpace) return;
    savingGeneral = true;
    try {
      await spacesApi.updateSite(app.currentSpace.slug, {
        site_name: siteName,
        tagline,
        logo_url: logoUrl,
        posts_per_page: postsPerPage,
        proposals: {
          base_snapshot_retention_days: Math.max(0, Number(proposalBaseSnapshotRetentionDays) || 0),
        },
        seo: {
          title_suffix: seoTitleSuffix,
          description: seoDescription,
        },
      });
      toast.success("Settings saved");
    } catch (err) {
      toast.error(
        err instanceof Error ? err.message : "Failed to save settings",
      );
    } finally {
      savingGeneral = false;
    }
  }

  // Navigation helpers
  function addNavItem() {
    navItems = [...navItems, { label: "", url: "" }];
  }

  function removeNavItem(index: number) {
    navItems = navItems.filter((_, i) => i !== index);
  }

  function updateNavItem(
    index: number,
    field: "label" | "url",
    value: string,
  ) {
    navItems = navItems.map((item, i) =>
      i === index ? { ...item, [field]: value } : item,
    );
  }

  async function saveAppearance() {
    if (!app.currentSpace) return;
    savingAppearance = true;
    try {
      await spacesApi.updateSite(app.currentSpace.slug, {
        theme: {
          key: themeKey,
          settings: {
            accent_color: accentColor,
            show_sidebar: themeShowSidebar,
            footer_text: themeFooterText,
            comments_layout: themeCommentsLayout,
            comments_show_count: themeCommentsShowCount,
            comments_eyebrow: themeCommentsEyebrow,
            comments_title: themeCommentsTitle,
            comments_empty_title: themeCommentsEmptyTitle,
            comments_empty_body: themeCommentsEmptyBody,
            comments_form_eyebrow: themeCommentsFormEyebrow,
            comments_form_title: themeCommentsFormTitle,
            comments_submit_label: themeCommentsSubmitLabel,
            comments_reply_label: themeCommentsReplyLabel,
            comments_cancel_reply_label: themeCommentsCancelReplyLabel,
            comments_closed_title: themeCommentsClosedTitle,
            comments_success_pending: themeCommentsSuccessPending,
            comments_success_approved: themeCommentsSuccessApproved,
          },
        },
        navigation: navItems.filter((n) => n.label && n.url),
      });
      toast.success("Appearance saved");
    } catch (err) {
      toast.error(
        err instanceof Error ? err.message : "Failed to save appearance",
      );
    } finally {
      savingAppearance = false;
    }
  }

  async function saveAdminPreferences() {
    savingAdminPreferences = true;
    try {
      const { user } = await authApi.updateProfile({
        preferences: {
          admin: {
            table_density: adminTableDensity,
          },
        },
      });
      auth.setUser(user);
      toast.success("Admin preferences saved");
    } catch (err) {
      toast.error(
        err instanceof Error ? err.message : "Failed to save admin preferences",
      );
    } finally {
      savingAdminPreferences = false;
    }
  }

  function defaultCommentPolicy(): CommentPolicy {
    return {
      enabled: true,
      moderation_mode: "premoderated",
      replies_enabled: true,
      max_nesting_depth: 3,
      anonymous_allowed: true,
      email_required: true,
      rate_limit: "standard",
      max_links: 2,
      spam_check_enabled: true,
      close_after_days: 0,
      require_login: false,
      published_only: true,
      emit_automation_events: true,
      notification_email_enabled: false,
    };
  }

  function currentCommentPolicy(): CommentPolicy {
    return {
      enabled: commentsEnabled,
      moderation_mode: commentModerationMode,
      replies_enabled: commentRepliesEnabled,
      max_nesting_depth: commentRepliesEnabled ? commentMaxNestingDepth : 1,
      anonymous_allowed: commentRequireLogin ? false : commentAnonymousAllowed,
      email_required: commentRequireLogin ? true : commentEmailRequired,
      rate_limit: commentRateLimit,
      max_links: commentMaxLinks,
      spam_check_enabled: commentSpamCheckEnabled,
      close_after_days: commentCloseAfterDays,
      require_login: commentRequireLogin,
      published_only: commentPublishedOnly,
      emit_automation_events: commentEmitAutomationEvents,
      notification_email_enabled: commentNotificationEmailEnabled,
    };
  }

  async function saveComments() {
    if (!app.currentSpace) return;
    savingComments = true;
    try {
      await spacesApi.updateSite(app.currentSpace.slug, {
        comments: currentCommentPolicy(),
      });
      toast.success("Comment defaults saved");
    } catch (err) {
      toast.error(
        err instanceof Error ? err.message : "Failed to save comment defaults",
      );
    } finally {
      savingComments = false;
    }
  }

  // Domains
  async function loadDomains() {
    if (!app.currentSpace) return;
    domainsLoading = true;
    try {
      const res = await spacesApi.listDomains(app.currentSpace.slug);
      domains = res.domains ?? [];
    } catch {
      toast.error("Failed to load domains");
    } finally {
      domainsLoading = false;
    }
  }

  async function handleAddDomain() {
    if (!app.currentSpace || !newDomain) return;
    addingDomain = true;
    try {
      if (editingDomain) {
        await spacesApi.updateDomain(app.currentSpace.slug, editingDomain.id, {
          domain: newDomain,
          is_primary: newDomainPrimary,
        });
        toast.success("Domain updated");
      } else {
        await spacesApi.createDomain(app.currentSpace.slug, {
          domain: newDomain,
          is_primary: newDomainPrimary,
        });
        toast.success("Domain added");
      }
      showAddDomain = false;
      editingDomain = null;
      newDomain = "";
      newDomainPrimary = false;
      await loadDomains();
    } catch (err) {
      toast.error(
        err instanceof Error ? err.message : "Failed to add domain",
      );
    } finally {
      addingDomain = false;
    }
  }

  function openEditDomain(domain: Domain) {
    editingDomain = domain;
    newDomain = domain.domain;
    newDomainPrimary = domain.is_primary;
    showAddDomain = true;
  }

  async function verifyDomain(domain: Domain) {
    if (!app.currentSpace) return;
    verifyingDomain = domain.id;
    try {
      const res = await spacesApi.verifyDomain(app.currentSpace.slug, domain.id);
      const next = res.domain;
      domains = domains.map((item) => (item.id === next.id ? next : item));
      toast.success(next.verified_at ? "Domain verified" : "Verification check completed");
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to verify domain");
    } finally {
      verifyingDomain = null;
    }
  }

  async function refreshDomainHealth(domain: Domain) {
    if (!app.currentSpace) return;
    refreshingDomain = domain.id;
    try {
      const res = await spacesApi.refreshDomainHealth(app.currentSpace.slug, domain.id);
      const next = res.domain;
      domains = domains.map((item) => (item.id === next.id ? next : item));
      toast.success("Domain health refreshed");
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to refresh domain health");
    } finally {
      refreshingDomain = null;
    }
  }

  async function deleteDomain() {
    if (!app.currentSpace || !deletingDomain) return;
    deleteDomainPending = true;
    try {
      await spacesApi.deleteDomain(app.currentSpace.slug, deletingDomain.id);
      toast.success("Domain removed");
      deletingDomain = null;
      showDeleteDomain = false;
      await loadDomains();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to remove domain");
    } finally {
      deleteDomainPending = false;
    }
  }

  // Export
  async function handleExport() {
    if (!app.currentSpace) return;
    exporting = true;
    try {
      const res = await spacesApi.exportSpace(app.currentSpace.slug);
      const blob = new Blob([JSON.stringify(res.export, null, 2)], {
        type: "application/json",
      });
      const url = URL.createObjectURL(blob);
      const a = document.createElement("a");
      a.href = url;
      a.download = `${app.currentSpace.slug}-export.json`;
      a.click();
      URL.revokeObjectURL(url);
      toast.success("Space exported");
    } catch {
      toast.error("Failed to export space");
    } finally {
      exporting = false;
    }
  }

  function duplicateSlugify(value: string) {
    return value
      .toLowerCase()
      .trim()
      .replace(/[^a-z0-9]+/g, "-")
      .replace(/^-|-$/g, "");
  }

  async function duplicateCurrentSpace() {
    if (!app.currentSpace) return;
    duplicating = true;
    try {
      const { space } = await spacesApi.duplicate(app.currentSpace.slug, {
        name: duplicateName,
        slug: duplicateSlug,
      });
      await app.loadSpaces();
      await app.switchSpace(space);
      toast.success("Space duplicated");
      navigate("/settings");
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to duplicate space");
    } finally {
      duplicating = false;
    }
  }

  async function prepareTransfer() {
    if (!app.currentSpace || !transferTargetOrgSlug) return;
    loadingTransferPreview = true;
    try {
      const { transfer } = await spacesApi.transferPreflight(app.currentSpace.slug, {
        target_organization_slug: transferTargetOrgSlug,
      });
      transferPreview = transfer;
      showTransferConfirm = true;
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to prepare transfer");
    } finally {
      loadingTransferPreview = false;
    }
  }

  async function confirmTransfer() {
    if (!app.currentSpace || !transferTargetOrgSlug) return;
    transfering = true;
    try {
      await spacesApi.transfer(app.currentSpace.slug, {
        target_organization_slug: transferTargetOrgSlug,
      });
      toast.success("Space transferred");
      app.reset();
      await auth.logout();
      navigate(`/login?org=${encodeURIComponent(transferTargetOrgSlug)}`);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to transfer space");
    } finally {
      transfering = false;
      showTransferConfirm = false;
    }
  }

  // Import
  function handleFileSelect(e: Event) {
    const input = e.target as HTMLInputElement;
    importFile = input.files?.[0] ?? null;
    importPreview = null;
    importValidation = null;
    showImportConfirm = false;
  }

  async function handleImport() {
    if (!importPreview || !importValidation?.valid) return;
    importing = true;
    try {
      await spacesApi.importSpace(importPreview);
      toast.success("Space imported successfully");
      showImportConfirm = false;
      importFile = null;
      importPreview = null;
      importValidation = null;
      await app.loadSpaces();
    } catch (err) {
      toast.error(
        err instanceof Error ? err.message : "Failed to import space",
      );
    } finally {
      importing = false;
    }
  }

  async function analyzeImport() {
    if (!importFile) return;
    importing = true;
    try {
      const text = await importFile.text();
      const data = JSON.parse(text) as SpaceExport;
      const res = await spacesApi.validateImportSpace(data);
      importPreview = data;
      importValidation = res.validation;
      showImportConfirm = true;
    } catch (err) {
      toast.error(
        err instanceof Error ? err.message : "Failed to analyze import file",
      );
    } finally {
      importing = false;
    }
  }

  function domainStatusTone(status: Domain["health_status"]): string {
    switch (status) {
      case "healthy":
        return "text-green-600";
      case "misconfigured":
        return "text-red-600";
      case "degraded":
        return "text-amber-600";
      default:
        return "text-muted-foreground";
    }
  }

  function clearLogo() {
    logoUrl = "";
  }

  async function saveEmail() {
    if (!app.currentSpace) return;
    savingEmail = true;
    try {
      await spacesApi.updateSite(app.currentSpace.slug, {
        email: {
          from_name: smtpFromName,
          from_email: smtpFrom,
          reply_to_email: smtpReplyTo,
          footer_text: smtpFooterText,
          footer_html: smtpFooterHtml,
        },
      });
      toast.success("Email settings saved");
    } catch (err) {
      toast.error(
        err instanceof Error ? err.message : "Failed to save email settings",
      );
    } finally {
      savingEmail = false;
    }
  }

  // Load domains when switching to domains tab
  $effect(() => {
    if (activeTab === "domains" && app.currentSpace && domains.length === 0) {
      loadDomains();
    }
  });
</script>

<div class="space-y-6">
  <div>
    <h1 class="text-2xl font-semibold tracking-tight">Settings</h1>
    <p class="text-sm text-muted-foreground">
      Configure {app.currentSpace?.name ?? "your space"}
    </p>
  </div>

  {#if loading}
    <div class="flex items-center justify-center py-16">
      <Loader2 class="size-6 animate-spin text-muted-foreground" />
    </div>
  {:else}
    <Tabs.Root value={activeTab} onValueChange={(v) => (activeTab = v)}>
      <Tabs.List class="admin-sticky-bar">
        <Tabs.Trigger value="general">General</Tabs.Trigger>
        <Tabs.Trigger value="appearance">Appearance</Tabs.Trigger>
        <Tabs.Trigger value="domains">Domains</Tabs.Trigger>
        <Tabs.Trigger value="import-export">Import / Export</Tabs.Trigger>
        <Tabs.Trigger value="comments">Comments</Tabs.Trigger>
        <Tabs.Trigger value="email">Email</Tabs.Trigger>
      </Tabs.List>

      <!-- General tab -->
      <Tabs.Content value="general">
        <form
          onsubmit={(e) => {
            e.preventDefault();
            saveGeneral();
          }}
          class="mt-6 space-y-6"
        >
          <Card.Root>
            <Card.Header>
              <Card.Title>Site Identity</Card.Title>
              <Card.Description>
                Basic information about your site
              </Card.Description>
            </Card.Header>
            <Card.Content class="space-y-4">
              <div class="grid gap-4 sm:grid-cols-2">
                <div class="space-y-2">
                  <label for="site-name" class="text-sm font-medium"
                    >Site Name</label
                  >
                  <Input
                    id="site-name"
                    placeholder="My Site"
                    bind:value={siteName}
                  />
                </div>
                <div class="space-y-2">
                  <label for="tagline" class="text-sm font-medium"
                    >Tagline</label
                  >
                  <Input
                    id="tagline"
                    placeholder="A short description"
                    bind:value={tagline}
                  />
                </div>
              </div>
              <div class="space-y-2">
                <label for="posts-per-page" class="text-sm font-medium"
                  >Posts per page</label
                >
                <Input
                  id="posts-per-page"
                  type="number"
                  min="1"
                  max="100"
                  bind:value={postsPerPage}
                  class="w-24"
                />
              </div>
            </Card.Content>
          </Card.Root>

          <!-- Logo -->
          <Card.Root>
            <Card.Header>
              <Card.Title>Logo</Card.Title>
              <Card.Description>
                Upload a logo used in the public site header
              </Card.Description>
            </Card.Header>
            <Card.Content class="space-y-3">
              {#if logoUrl}
                <div class="flex items-center gap-4">
                  <img
                    src={logoUrl.startsWith("/") ? logoUrl : `/${logoUrl}`}
                    alt="Site logo"
                    class="h-12 rounded border object-contain"
                  />
                  <Button
                    variant="outline"
                    size="sm"
                    onclick={clearLogo}
                  >
                    Remove
                  </Button>
                </div>
              {/if}
              <div>
                <input
                  type="file"
                  accept="image/*"
                  onchange={handleLogoUpload}
                  class="block w-full text-sm text-muted-foreground file:mr-4 file:rounded-md file:border-0 file:bg-primary file:px-4 file:py-2 file:text-sm file:font-medium file:text-primary-foreground hover:file:bg-primary/90"
                  disabled={uploadingLogo}
                />
                {#if uploadingLogo}
                  <p class="mt-1 flex items-center gap-1 text-xs text-muted-foreground">
                    <Loader2 class="size-3 animate-spin" />
                    Uploading...
                  </p>
                {/if}
                <p class="mt-2 text-xs text-muted-foreground">
                  Save the general settings after upload to publish this logo to the live site header.
                </p>
              </div>
            </Card.Content>
          </Card.Root>

          <Card.Root>
            <Card.Header>
              <Card.Title>Proposal Retention</Card.Title>
              <Card.Description>
                Default audit retention for proposal conflict bases after merge or rejection
              </Card.Description>
            </Card.Header>
            <Card.Content class="space-y-3">
              <div class="space-y-2">
                <label for="proposal-retention" class="text-sm font-medium">Base snapshot retention</label>
                <div class="flex max-w-sm items-center gap-3">
                  <Input
                    id="proposal-retention"
                    type="number"
                    min="0"
                    bind:value={proposalBaseSnapshotRetentionDays}
                    class="w-28"
                  />
                  <span class="text-sm text-muted-foreground">days</span>
                </div>
                <p class="text-xs leading-5 text-muted-foreground">
                  Used by collections that inherit the space default. Set to 0 to keep decided proposal base snapshots indefinitely.
                </p>
              </div>
            </Card.Content>
          </Card.Root>

          <!-- Regional -->
          <Card.Root>
            <Card.Header>
              <Card.Title>Regional Settings</Card.Title>
              <Card.Description>
                Planned operator preferences for future site and workflow formatting
              </Card.Description>
            </Card.Header>
            <Card.Content class="space-y-4">
              <div class="grid gap-4 sm:grid-cols-2">
                <div class="space-y-2">
                  <label for="timezone" class="text-sm font-medium">Timezone</label>
                  <Select.Root
                    type="single"
                    value={timezone}
                    onValueChange={(v) => { if (v) timezone = v; }}
                  >
                    <Select.Trigger class="w-full">
                      {timezone}
                    </Select.Trigger>
                    <Select.Content>
                      {#each TIMEZONES as tz}
                        <Select.Item value={tz}>{tz}</Select.Item>
                      {/each}
                    </Select.Content>
                  </Select.Root>
                </div>
                <div class="space-y-2">
                  <label for="date-format" class="text-sm font-medium">Date format</label>
                  <Select.Root
                    type="single"
                    value={dateFormat}
                    onValueChange={(v) => { if (v) dateFormat = v; }}
                  >
                    <Select.Trigger class="w-full">
                      {DATE_FORMATS.find((f) => f.value === dateFormat)?.label ?? dateFormat}
                    </Select.Trigger>
                    <Select.Content>
                      {#each DATE_FORMATS as fmt}
                        <Select.Item value={fmt.value}>{fmt.label}</Select.Item>
                      {/each}
                    </Select.Content>
                  </Select.Root>
                </div>
              </div>
              <div class="rounded-lg border border-dashed p-3">
                <p class="text-xs text-muted-foreground">
                  These regional controls stay visible for the future product surface, but they are not persisted yet.
                  Save on this page currently applies site identity, logo, SEO, navigation, and theme only.
                </p>
              </div>
            </Card.Content>
          </Card.Root>

          <Card.Root>
            <Card.Header>
              <Card.Title>SEO</Card.Title>
              <Card.Description>
                Search engine optimization defaults
              </Card.Description>
            </Card.Header>
            <Card.Content class="space-y-4">
              <div class="space-y-2">
                <label for="seo-suffix" class="text-sm font-medium"
                  >Title suffix</label
                >
                <Input
                  id="seo-suffix"
                  placeholder="| My Site"
                  bind:value={seoTitleSuffix}
                />
                <p class="text-xs text-muted-foreground">
                  Appended to page titles, e.g. "My Post | My Site"
                </p>
              </div>
              <div class="space-y-2">
                <label for="seo-desc" class="text-sm font-medium"
                  >Meta description</label
                >
                <Input
                  id="seo-desc"
                  placeholder="Default meta description for your site"
                  bind:value={seoDescription}
                />
              </div>
            </Card.Content>
          </Card.Root>

          <div class="flex justify-end">
            <Button type="submit" disabled={savingGeneral}>
              {#if savingGeneral}
                <Loader2 class="mr-2 size-4 animate-spin" />
              {:else}
                <Save class="mr-2 size-4" />
              {/if}
              Save changes
            </Button>
          </div>
        </form>
      </Tabs.Content>

      <!-- Appearance tab -->
      <Tabs.Content value="appearance">
        <div class="mt-6 space-y-6">
          <!-- Theme selection -->
          <Card.Root>
            <Card.Header>
              <Card.Title>
                <div class="flex items-center gap-2">
                  <Paintbrush class="size-5" />
                  Theme
                </div>
              </Card.Title>
              <Card.Description>
                Choose a theme for your public-facing site
              </Card.Description>
            </Card.Header>
            <Card.Content>
              <div class="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
                {#each LIVE_THEME_OPTIONS as theme}
                  <button
                    type="button"
                    class="relative rounded-lg border-2 p-4 text-left transition-colors hover:bg-muted/50 {themeKey === theme.key ? 'border-primary bg-primary/5' : 'border-transparent bg-muted/30'}"
                    onclick={() => (themeKey = theme.key)}
                  >
                    {#if themeKey === theme.key}
                      <div class="absolute right-2 top-2">
                        <Check class="size-4 text-primary" />
                      </div>
                    {/if}
                    <p class="font-medium">{theme.label}</p>
                    <p class="mt-1 text-xs text-muted-foreground">
                      {theme.description}
                    </p>
                  </button>
                {/each}
              </div>
              <div class="mt-5 space-y-3 rounded-lg border border-dashed p-4">
                <div>
                  <p class="text-sm font-medium">Planned theme directions</p>
                  <p class="text-xs text-muted-foreground">
                    These designs remain visible in the admin as future-facing roadmap work, but they are not selectable until real theme packages ship.
                  </p>
                </div>
                <div class="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
                  {#each PLANNED_THEME_OPTIONS as theme}
                    <div class="rounded-lg border bg-muted/20 p-4 opacity-75">
                      <div class="mb-2 inline-flex rounded-full border px-2 py-0.5 text-[10px] font-medium uppercase tracking-wide text-muted-foreground">
                        Planned
                      </div>
                      <p class="font-medium">{theme.label}</p>
                      <p class="mt-1 text-xs text-muted-foreground">
                        {theme.description}
                      </p>
                    </div>
                  {/each}
                </div>
              </div>
            </Card.Content>
          </Card.Root>

          <!-- Accent color -->
          <Card.Root>
            <Card.Header>
              <Card.Title>Accent Color</Card.Title>
              <Card.Description>
                Primary color used for buttons, links, and highlights
              </Card.Description>
            </Card.Header>
            <Card.Content class="space-y-4">
              <div class="flex flex-wrap gap-2">
                {#each ACCENT_PRESETS as preset}
                  <Tooltip.Root>
                    <Tooltip.Trigger>
                      {#snippet child({ props })}
                        <button
                          type="button"
                          {...props}
                          aria-label={preset.label}
                          class="group relative flex size-10 items-center justify-center rounded-full border-2 transition-transform hover:scale-110 {accentColor === preset.color ? 'border-foreground' : 'border-transparent'}"
                          style="background-color: {preset.color}"
                          onclick={() => (accentColor = preset.color)}
                        >
                          {#if accentColor === preset.color}
                            <Check class="size-4 text-white" />
                          {/if}
                        </button>
                      {/snippet}
                    </Tooltip.Trigger>
                    <Tooltip.Content>{preset.label}</Tooltip.Content>
                  </Tooltip.Root>
                {/each}
              </div>
              <div class="flex items-center gap-3">
                <label for="custom-color" class="text-sm font-medium"
                  >Custom</label
                >
                <div class="flex items-center gap-2">
                  <input
                    id="custom-color"
                    type="color"
                    bind:value={accentColor}
                    class="size-8 cursor-pointer rounded border-0 bg-transparent p-0"
                  />
                  <Input
                    value={accentColor}
                    oninput={(e) =>
                      (accentColor = (e.target as HTMLInputElement).value)}
                    class="w-28 font-mono text-sm"
                    placeholder="#6366f1"
                  />
                </div>
              </div>
            </Card.Content>
          </Card.Root>

          <Card.Root>
            <Card.Header>
              <Card.Title>Admin Preferences</Card.Title>
              <Card.Description>
                Personal operator preferences for how entry tables feel inside the admin.
              </Card.Description>
            </Card.Header>
            <Card.Content class="space-y-4">
              <div class="space-y-2">
                <span class="text-sm font-medium">Entry table density</span>
                <p class="text-xs text-muted-foreground">
                  Sets your default scan density for entry tables across the admin. Individual collections can still override it for you if needed.
                </p>
                <Select.Root
                  type="single"
                  value={adminTableDensity}
                  onValueChange={(value) => {
                    if (value === "compact" || value === "default" || value === "comfortable") {
                      adminTableDensity = value;
                    }
                  }}
                >
                  <Select.Trigger>
                    {adminTableDensity === "compact"
                      ? "Compact"
                      : adminTableDensity === "comfortable"
                        ? "Comfortable"
                        : "Default"}
                  </Select.Trigger>
                  <Select.Content>
                    <Select.Item value="compact">Compact</Select.Item>
                    <Select.Item value="default">Default</Select.Item>
                    <Select.Item value="comfortable">Comfortable</Select.Item>
                  </Select.Content>
                </Select.Root>
              </div>
            </Card.Content>
            <div class="flex justify-end px-6 pb-6">
              <Button onclick={saveAdminPreferences} disabled={savingAdminPreferences}>
                {#if savingAdminPreferences}
                  <Loader2 class="mr-2 size-4 animate-spin" />
                {:else}
                  <Save class="mr-2 size-4" />
                {/if}
                Save admin preferences
              </Button>
            </div>
          </Card.Root>

          <Card.Root>
            <Card.Header>
              <Card.Title>Comment Component</Card.Title>
              <Card.Description>
                Configure the built-in comment partial for themes that want a production-ready drop-in without custom frontend work.
              </Card.Description>
            </Card.Header>
            <Card.Content class="space-y-4">
              <div class="grid gap-4 md:grid-cols-2">
                <div class="rounded-lg border p-4">
                  <div class="flex items-start justify-between gap-4">
                    <div>
                      <p class="text-sm font-medium">Show sidebar</p>
                      <p class="text-xs text-muted-foreground">
                        Keep the default home page sidebar visible in this theme.
                      </p>
                    </div>
                    <Switch
                      checked={themeShowSidebar}
                      onCheckedChange={(checked) => (themeShowSidebar = checked)}
                    />
                  </div>
                </div>
                <div class="space-y-2 rounded-lg border p-4">
                  <p class="text-sm font-medium">Comment layout</p>
                  <Select.Root
                    type="single"
                    value={themeCommentsLayout}
                    onValueChange={(value) => {
                      if (value) {
                        themeCommentsLayout = value as "split" | "stacked";
                      }
                    }}
                  >
                    <Select.Trigger class="w-full">
                      {themeCommentsLayout === "stacked"
                        ? "Stacked"
                        : "Split"}
                    </Select.Trigger>
                    <Select.Content>
                      <Select.Item value="split">Split</Select.Item>
                      <Select.Item value="stacked">Stacked</Select.Item>
                    </Select.Content>
                  </Select.Root>
                  <p class="text-xs text-muted-foreground">
                    Split keeps discussion and form side by side. Stacked uses one column.
                  </p>
                </div>
              </div>

              <div class="rounded-lg border p-4">
                <div class="flex items-start justify-between gap-4">
                  <div>
                    <p class="text-sm font-medium">Show comment count</p>
                    <p class="text-xs text-muted-foreground">
                      Display the total approved comment count in the discussion header.
                    </p>
                  </div>
                  <Switch
                    checked={themeCommentsShowCount}
                    onCheckedChange={(checked) => (themeCommentsShowCount = checked)}
                  />
                </div>
              </div>

              <div class="grid gap-4 md:grid-cols-2">
                <label class="space-y-2">
                  <span class="text-sm font-medium">Discussion eyebrow</span>
                  <Input bind:value={themeCommentsEyebrow} />
                </label>
                <label class="space-y-2">
                  <span class="text-sm font-medium">Discussion title</span>
                  <Input bind:value={themeCommentsTitle} />
                </label>
                <label class="space-y-2">
                  <span class="text-sm font-medium">Empty-state title</span>
                  <Input bind:value={themeCommentsEmptyTitle} />
                </label>
                <label class="space-y-2">
                  <span class="text-sm font-medium">Empty-state body</span>
                  <Input bind:value={themeCommentsEmptyBody} />
                </label>
                <label class="space-y-2">
                  <span class="text-sm font-medium">Form eyebrow</span>
                  <Input bind:value={themeCommentsFormEyebrow} />
                </label>
                <label class="space-y-2">
                  <span class="text-sm font-medium">Form title</span>
                  <Input bind:value={themeCommentsFormTitle} />
                </label>
                <label class="space-y-2">
                  <span class="text-sm font-medium">Submit label</span>
                  <Input bind:value={themeCommentsSubmitLabel} />
                </label>
                <label class="space-y-2">
                  <span class="text-sm font-medium">Reply label</span>
                  <Input bind:value={themeCommentsReplyLabel} />
                </label>
                <label class="space-y-2">
                  <span class="text-sm font-medium">Cancel reply label</span>
                  <Input bind:value={themeCommentsCancelReplyLabel} />
                </label>
                <label class="space-y-2">
                  <span class="text-sm font-medium">Closed title</span>
                  <Input bind:value={themeCommentsClosedTitle} />
                </label>
                <label class="space-y-2 md:col-span-2">
                  <span class="text-sm font-medium">Pending success message</span>
                  <Input bind:value={themeCommentsSuccessPending} />
                </label>
                <label class="space-y-2 md:col-span-2">
                  <span class="text-sm font-medium">Approved success message</span>
                  <Input bind:value={themeCommentsSuccessApproved} />
                </label>
                <label class="space-y-2 md:col-span-2">
                  <span class="text-sm font-medium">Theme footer text</span>
                  <Input
                    bind:value={themeFooterText}
                    placeholder="Published with Dhi."
                  />
                </label>
              </div>

              <div class="rounded-lg border border-dashed p-4">
                <p class="text-sm font-medium">Variable contract</p>
                <p class="mt-1 text-xs text-muted-foreground">
                  The comment partial first looks for `--comment-*` variables, then common theme variables like `--primary`, `--secondary`, `--accent`, and `--border`, and finally falls back to its built-in light and dark defaults. Theme developers can map their own design tokens into the comment namespace without rewriting the component.
                </p>
              </div>
            </Card.Content>
          </Card.Root>

          <!-- Navigation menu -->
          <Card.Root>
            <Card.Header>
              <Card.Title>Navigation Menu</Card.Title>
              <Card.Description>
                Define the links shown in your site's navigation
              </Card.Description>
            </Card.Header>
            <Card.Content class="space-y-3">
              {#if navItems.length === 0}
                <p class="py-4 text-center text-sm text-muted-foreground">
                  No navigation items. Add one to get started.
                </p>
              {:else}
                {#each navItems as item, i}
                  <div class="flex items-center gap-2">
                    <GripVertical
                      class="size-4 shrink-0 cursor-grab text-muted-foreground"
                    />
                    <Input
                      placeholder="Label"
                      value={item.label}
                      oninput={(e) =>
                        updateNavItem(
                          i,
                          "label",
                          (e.target as HTMLInputElement).value,
                        )}
                      class="flex-1"
                    />
                    <Input
                      placeholder="/path or https://..."
                      value={item.url}
                      oninput={(e) =>
                        updateNavItem(
                          i,
                          "url",
                          (e.target as HTMLInputElement).value,
                        )}
                      class="flex-1"
                    />
                    <Button
                      variant="ghost"
                      size="sm"
                      class="size-8 shrink-0 p-0 text-destructive hover:text-destructive"
                      onclick={() => removeNavItem(i)}
                    >
                      <X class="size-4" />
                    </Button>
                  </div>
                {/each}
              {/if}
              <Button
                variant="outline"
                size="sm"
                onclick={addNavItem}
                class="mt-2"
              >
                <Plus class="mr-2 size-4" />
                Add item
              </Button>
            </Card.Content>
          </Card.Root>

          <div class="flex justify-end">
            <Button onclick={saveAppearance} disabled={savingAppearance}>
              {#if savingAppearance}
                <Loader2 class="mr-2 size-4 animate-spin" />
              {:else}
                <Save class="mr-2 size-4" />
              {/if}
              Save appearance
            </Button>
          </div>
        </div>
      </Tabs.Content>

      <!-- Domains tab -->
      <Tabs.Content value="domains">
        <div class="mt-6 space-y-6">
          <Card.Root>
            <Card.Header>
              <div class="flex items-center justify-between">
                <div>
                  <Card.Title>Custom Domains</Card.Title>
                  <Card.Description>
                    Connect your own domain to this space
                  </Card.Description>
                </div>
                <Button
                  size="sm"
                  onclick={() => {
                    editingDomain = null;
                    newDomain = "";
                    newDomainPrimary = false;
                    showAddDomain = true;
                  }}
                >
                  <Plus class="mr-2 size-4" />
                  Add domain
                </Button>
              </div>
            </Card.Header>
            <Card.Content>
              {#if domainsLoading}
                <div class="flex items-center justify-center py-8">
                  <Loader2
                    class="size-5 animate-spin text-muted-foreground"
                  />
                </div>
              {:else if domains.length === 0}
                <div
                  class="flex flex-col items-center justify-center py-8 text-center"
                >
                  <Globe class="mb-3 size-10 text-muted-foreground/50" />
                  <p class="text-sm text-muted-foreground">
                    No custom domains configured.
                  </p>
                </div>
              {:else}
                <div class="space-y-3">
                  {#each domains as domain}
                    <div
                      class="flex items-start justify-between rounded-lg border p-4"
                    >
                      <div class="flex items-center gap-3">
                        <Globe class="size-5 text-muted-foreground" />
                        <div>
                          <div class="flex items-center gap-2">
                            <p class="font-medium">{domain.domain}</p>
                            {#if domain.is_primary}
                              <Badge variant="default" class="text-[10px]"
                                >Primary</Badge
                              >
                            {/if}
                          </div>
                          <div class="flex items-center gap-2 text-xs text-muted-foreground">
                            {#if domain.verified_at}
                              <span class="flex items-center gap-1 text-green-600">
                                <CheckCircle class="size-3" />
                                Verified
                              </span>
                            {:else}
                              <span class="flex items-center gap-1 text-amber-600">
                                <Clock class="size-3" />
                                Pending verification
                              </span>
                            {/if}
                            <span class={`flex items-center gap-1 ${domainStatusTone(domain.health_status)}`}>
                              <ShieldAlert class="size-3" />
                              {domain.health_status}
                            </span>
                          </div>
                          {#if domain.health_message}
                            <p class="mt-1 text-xs text-muted-foreground">
                              {domain.health_message}
                            </p>
                          {/if}
                          <div class="mt-3 rounded-lg bg-muted/40 p-3 text-xs">
                            <p class="font-medium text-foreground">Verification TXT record</p>
                            <p class="mt-1 font-mono">{domain.verification_host}</p>
                            <p class="mt-1 break-all font-mono">{domain.verification_value}</p>
                          </div>
                        </div>
                      </div>
                      <div class="flex items-center gap-1">
                        <Button
                          variant="outline"
                          size="sm"
                          class="h-7 text-xs"
                          onclick={() => verifyDomain(domain)}
                          disabled={verifyingDomain === domain.id}
                        >
                          {#if verifyingDomain === domain.id}
                            <Loader2 class="mr-1 size-3 animate-spin" />
                            Checking...
                          {:else}
                            <CheckCircle class="mr-1 size-3" />
                            Verify
                          {/if}
                        </Button>
                        <Button
                          variant="outline"
                          size="sm"
                          class="h-7 text-xs"
                          onclick={() => refreshDomainHealth(domain)}
                          disabled={refreshingDomain === domain.id}
                        >
                          {#if refreshingDomain === domain.id}
                            <Loader2 class="mr-1 size-3 animate-spin" />
                            Checking...
                          {:else}
                            <RefreshCw class="mr-1 size-3" />
                            Health
                          {/if}
                        </Button>
                        <Button variant="ghost" size="sm" class="size-8 p-0" onclick={() => openEditDomain(domain)}>
                          <Pencil class="size-4" />
                        </Button>
                        <Button variant="ghost" size="sm" class="size-8 p-0 text-destructive" onclick={() => {
                          deletingDomain = domain;
                          showDeleteDomain = true;
                        }}>
                          <Trash2 class="size-4" />
                        </Button>
                      </div>
                    </div>
                  {/each}
                </div>
              {/if}
            </Card.Content>
          </Card.Root>

          <Card.Root>
            <Card.Header>
              <Card.Title>
                <div class="flex items-center gap-2">
                  <RefreshCw class="size-5" />
                  Transfer Space
                </div>
              </Card.Title>
              <Card.Description>
                Move this space to another organization after reviewing every remapped member and historical user reference.
              </Card.Description>
            </Card.Header>
            <Card.Content class="space-y-3">
              <div class="space-y-2">
                <label for="transfer-org" class="text-sm font-medium">Target organization</label>
                <Select.Root type="single" value={transferTargetOrgSlug} onValueChange={(value) => { if (value) transferTargetOrgSlug = value; }}>
                  <Select.Trigger id="transfer-org" class="w-full">
                    {organizations.find((organization) => organization.slug === transferTargetOrgSlug)?.name ?? "Select organization"}
                  </Select.Trigger>
                  <Select.Content>
                    {#each organizations.filter((organization) => organization.id !== auth.user?.organization?.id) as organization}
                      <Select.Item value={organization.slug}>{organization.name}</Select.Item>
                    {/each}
                  </Select.Content>
                </Select.Root>
              </div>
              <div class="rounded-md border bg-muted/30 px-3 py-3 text-sm text-muted-foreground">
                Transfer is a high-impact operation. The move only succeeds if every carried user reference can be matched by email in the target organization.
              </div>
              <Button
                onclick={prepareTransfer}
                disabled={loadingTransferPreview || transferTargetOrgSlug.length === 0}
                variant="outline"
                class="w-full"
              >
                {#if loadingTransferPreview}
                  <Loader2 class="mr-2 size-4 animate-spin" />
                  Preparing transfer...
                {:else}
                  <RefreshCw class="mr-2 size-4" />
                  Review transfer plan
                {/if}
              </Button>
            </Card.Content>
          </Card.Root>

          <Card.Root>
            <Card.Header>
              <Card.Title>DNS Configuration</Card.Title>
            </Card.Header>
            <Card.Content>
              <div class="rounded-lg bg-muted/50 p-4">
                <p class="mb-2 text-sm font-medium">
                  Point your domain to Dhi
                </p>
                <div class="space-y-2 text-sm text-muted-foreground">
                  <p>
                    Add a <code class="rounded bg-muted px-1.5 py-0.5 font-mono text-xs">CNAME</code> record pointing to your Dhi instance:
                  </p>
                  <div
                    class="flex items-center gap-4 rounded border bg-background px-3 py-2 font-mono text-xs"
                  >
                    <span class="text-muted-foreground">CNAME</span>
                    <span>→</span>
                    <span class="font-medium"
                      >{window.location.hostname}</span
                    >
                  </div>
                  <p>
                    Or use an <code class="rounded bg-muted px-1.5 py-0.5 font-mono text-xs">A</code> record if your DNS provider doesn't support CNAME at the apex.
                  </p>
                </div>
              </div>
            </Card.Content>
          </Card.Root>
        </div>
      </Tabs.Content>

      <!-- Import/Export tab -->
      <Tabs.Content value="import-export">
        <div class="mt-6 grid gap-6 sm:grid-cols-2 lg:grid-cols-3">
          <Card.Root>
            <Card.Header>
              <Card.Title>
                <div class="flex items-center gap-2">
                  <Download class="size-5" />
                  Export Space
                </div>
              </Card.Title>
              <Card.Description>
                Download this space as a JSON file including collections,
                entries, and settings.
              </Card.Description>
            </Card.Header>
            <Card.Content>
              <Button onclick={handleExport} disabled={exporting} class="w-full">
                {#if exporting}
                  <Loader2 class="mr-2 size-4 animate-spin" />
                  Exporting...
                {:else}
                  <Download class="mr-2 size-4" />
                  Export as JSON
                {/if}
              </Button>
            </Card.Content>
          </Card.Root>

          <Card.Root>
            <Card.Header>
              <Card.Title>
                <div class="flex items-center gap-2">
                  <Copy class="size-5" />
                  Duplicate Space
                </div>
              </Card.Title>
              <Card.Description>
                Clone this space into another space in the current organization.
              </Card.Description>
            </Card.Header>
            <Card.Content class="space-y-3">
              <div class="space-y-2">
                <label for="duplicate-name" class="text-sm font-medium">New space name</label>
                <Input id="duplicate-name" bind:value={duplicateName} />
              </div>
              <div class="space-y-2">
                <label for="duplicate-slug" class="text-sm font-medium">New space slug</label>
                <Input
                  id="duplicate-slug"
                  bind:value={duplicateSlug}
                  oninput={() => (duplicateSlug = duplicateSlugify(duplicateSlug))}
                />
              </div>
              <Button
                onclick={duplicateCurrentSpace}
                disabled={duplicating || duplicateName.trim().length === 0 || duplicateSlug.trim().length === 0}
                class="w-full"
              >
                {#if duplicating}
                  <Loader2 class="mr-2 size-4 animate-spin" />
                  Duplicating...
                {:else}
                  <Copy class="mr-2 size-4" />
                  Duplicate space
                {/if}
              </Button>
            </Card.Content>
          </Card.Root>

          <Card.Root>
            <Card.Header>
              <Card.Title>
                <div class="flex items-center gap-2">
                  <Upload class="size-5" />
                  Import Space
                </div>
              </Card.Title>
              <Card.Description>
                Review the file first, then import it into a new space with clear validation feedback.
              </Card.Description>
            </Card.Header>
            <Card.Content class="space-y-3">
              <input
                type="file"
                accept=".json,application/json"
                onchange={handleFileSelect}
                class="block w-full text-sm text-muted-foreground file:mr-4 file:rounded-md file:border-0 file:bg-primary file:px-4 file:py-2 file:text-sm file:font-medium file:text-primary-foreground hover:file:bg-primary/90"
              />
              {#if importFile}
                <div
                  class="flex items-center justify-between rounded-lg border bg-muted/50 px-3 py-2"
                >
                  <span class="text-sm">{importFile.name}</span>
                  <span class="text-xs text-muted-foreground">
                    {(importFile.size / 1024).toFixed(1)} KB
                  </span>
                </div>
                <Button
                  onclick={analyzeImport}
                  variant="outline"
                  disabled={importing}
                  class="w-full"
                >
                  {#if importing}
                    <Loader2 class="mr-2 size-4 animate-spin" />
                    Analyzing...
                  {:else}
                    <Upload class="mr-2 size-4" />
                    Review import file
                  {/if}
                </Button>
              {/if}
            </Card.Content>
          </Card.Root>
        </div>
      </Tabs.Content>

      <Tabs.Content value="comments">
        <div class="mt-6 space-y-6">
          <Card.Root>
            <Card.Header>
              <Card.Title>Comment Defaults</Card.Title>
              <Card.Description>
                Set the default public comment behavior for this space. Collections can inherit this policy or override it.
              </Card.Description>
            </Card.Header>
            <Card.Content class="space-y-4">
              <div class="grid gap-4 md:grid-cols-2">
                <div class="rounded-lg border p-4">
                  <div class="flex items-start justify-between gap-4">
                    <div>
                      <p class="text-sm font-medium">Enable comments</p>
                      <p class="text-xs text-muted-foreground">Turn comments on or off by default for collections in this space.</p>
                    </div>
                    <Switch checked={commentsEnabled} onCheckedChange={(checked) => (commentsEnabled = checked)} />
                  </div>
                </div>
                <div class="rounded-lg border p-4">
                  <div class="flex items-start justify-between gap-4">
                    <div>
                      <p class="text-sm font-medium">Replies</p>
                      <p class="text-xs text-muted-foreground">Allow threaded replies unless a collection overrides this.</p>
                    </div>
                    <Switch checked={commentRepliesEnabled} onCheckedChange={(checked) => (commentRepliesEnabled = checked)} />
                  </div>
                </div>
                <div class="space-y-2 rounded-lg border p-4">
                  <p class="text-sm font-medium">Moderation mode</p>
                  <Select.Root
                    type="single"
                    value={commentModerationMode}
                    onValueChange={(value) => {
                      if (value) {
                        commentModerationMode = value as
                          | "premoderated"
                          | "auto_approve";
                      }
                    }}
                  >
                    <Select.Trigger class="w-full">
                      {commentModerationMode === "auto_approve"
                        ? "Auto approve"
                        : "Pre-moderated"}
                    </Select.Trigger>
                    <Select.Content>
                      <Select.Item value="premoderated">Pre-moderated</Select.Item>
                      <Select.Item value="auto_approve">Auto approve</Select.Item>
                    </Select.Content>
                  </Select.Root>
                </div>
                <div class="space-y-2 rounded-lg border p-4">
                  <p class="text-sm font-medium">Rate limit strictness</p>
                  <Select.Root
                    type="single"
                    value={commentRateLimit}
                    onValueChange={(value) => {
                      if (value) {
                        commentRateLimit = value as
                          | "relaxed"
                          | "standard"
                          | "strict";
                      }
                    }}
                  >
                    <Select.Trigger class="w-full">
                      {commentRateLimit[0].toUpperCase() + commentRateLimit.slice(1)}
                    </Select.Trigger>
                    <Select.Content>
                      <Select.Item value="relaxed">Relaxed</Select.Item>
                      <Select.Item value="standard">Standard</Select.Item>
                      <Select.Item value="strict">Strict</Select.Item>
                    </Select.Content>
                  </Select.Root>
                </div>
              </div>

              <div class="grid gap-4 md:grid-cols-3">
                <label class="space-y-2 rounded-lg border p-4">
                  <span class="text-sm font-medium">Max nesting depth</span>
                  <Input type="number" min="1" max="8" bind:value={commentMaxNestingDepth} disabled={!commentRepliesEnabled} />
                </label>
                <label class="space-y-2 rounded-lg border p-4">
                  <span class="text-sm font-medium">Max links per comment</span>
                  <Input type="number" min="0" max="20" bind:value={commentMaxLinks} />
                </label>
                <label class="space-y-2 rounded-lg border p-4">
                  <span class="text-sm font-medium">Close after days</span>
                  <Input type="number" min="0" bind:value={commentCloseAfterDays} />
                  <p class="text-xs text-muted-foreground">Use 0 to leave comments open.</p>
                </label>
              </div>

              <div class="grid gap-4 md:grid-cols-2">
                <div class="rounded-lg border p-4"><div class="flex items-start justify-between gap-4"><div><p class="text-sm font-medium">Allow anonymous comments</p><p class="text-xs text-muted-foreground">Visitors can comment without a CMS session.</p></div><Switch checked={commentAnonymousAllowed} disabled={commentRequireLogin} onCheckedChange={(checked) => (commentAnonymousAllowed = checked)} /></div></div>
                <div class="rounded-lg border p-4"><div class="flex items-start justify-between gap-4"><div><p class="text-sm font-medium">Require email</p><p class="text-xs text-muted-foreground">Collect email addresses for public commenters.</p></div><Switch checked={commentEmailRequired} onCheckedChange={(checked) => (commentEmailRequired = checked)} /></div></div>
                <div class="rounded-lg border p-4"><div class="flex items-start justify-between gap-4"><div><p class="text-sm font-medium">Spam heuristics</p><p class="text-xs text-muted-foreground">Block duplicate bodies and suspicious repeated submissions.</p></div><Switch checked={commentSpamCheckEnabled} onCheckedChange={(checked) => (commentSpamCheckEnabled = checked)} /></div></div>
                <div class="rounded-lg border p-4"><div class="flex items-start justify-between gap-4"><div><p class="text-sm font-medium">Require login</p><p class="text-xs text-muted-foreground">Only authenticated CMS users can comment.</p></div><Switch checked={commentRequireLogin} onCheckedChange={(checked) => (commentRequireLogin = checked)} /></div></div>
                <div class="rounded-lg border p-4"><div class="flex items-start justify-between gap-4"><div><p class="text-sm font-medium">Published entries only</p><p class="text-xs text-muted-foreground">Restrict public comments to published content.</p></div><Switch checked={commentPublishedOnly} onCheckedChange={(checked) => (commentPublishedOnly = checked)} /></div></div>
                <div class="rounded-lg border p-4"><div class="flex items-start justify-between gap-4"><div><p class="text-sm font-medium">Automation events</p><p class="text-xs text-muted-foreground">Emit comment events for flows and webhooks.</p></div><Switch checked={commentEmitAutomationEvents} onCheckedChange={(checked) => (commentEmitAutomationEvents = checked)} /></div></div>
                <div class="rounded-lg border p-4"><div class="flex items-start justify-between gap-4"><div><p class="text-sm font-medium">Notification email</p><p class="text-xs text-muted-foreground">Send a new-comment email to the space reply-to or sender address.</p></div><Switch checked={commentNotificationEmailEnabled} onCheckedChange={(checked) => (commentNotificationEmailEnabled = checked)} /></div></div>
              </div>

              <div class="flex justify-end">
                <Button onclick={saveComments} disabled={savingComments}>
                  {savingComments ? "Saving..." : "Save comment defaults"}
                </Button>
              </div>
            </Card.Content>
          </Card.Root>
        </div>
      </Tabs.Content>

      <!-- Email tab -->
      <Tabs.Content value="email">
        <form
          class="mt-6 space-y-6"
          onsubmit={(e) => {
            e.preventDefault();
            saveEmail();
          }}
        >
          <Card.Root>
            <Card.Header>
              <Card.Title>
                <div class="flex items-center gap-2">
                  <Mail class="size-5" />
                  Outgoing Email
                </div>
              </Card.Title>
              <Card.Description>
                Configure the sender identity and footer used for newsletters and other space-level email flows
              </Card.Description>
            </Card.Header>
            <Card.Content class="space-y-4">
              <div class="rounded-lg border border-dashed p-3">
                <p class="text-xs text-muted-foreground">
                  SMTP transport still comes from server configuration. These settings are persisted per space and control how outgoing email identifies itself.
                </p>
              </div>
              <div class="grid gap-4 sm:grid-cols-2">
                <div class="space-y-2">
                  <label for="smtp-from-name" class="text-sm font-medium">From name</label>
                  <Input
                    id="smtp-from-name"
                    placeholder="Lineage Academy"
                    bind:value={smtpFromName}
                  />
                </div>
                <div class="space-y-2">
                  <label for="smtp-from" class="text-sm font-medium">From address</label>
                  <Input
                    id="smtp-from"
                    type="email"
                    placeholder="newsletter@example.com"
                    bind:value={smtpFrom}
                  />
                </div>
              </div>
              <div class="grid gap-4 sm:grid-cols-2">
                <div class="space-y-2">
                  <label for="smtp-reply-to" class="text-sm font-medium">Reply-to address</label>
                  <Input
                    id="smtp-reply-to"
                    type="email"
                    placeholder="editor@example.com"
                    bind:value={smtpReplyTo}
                  />
                </div>
                <div class="space-y-2">
                  <label for="smtp-host" class="text-sm font-medium">SMTP transport</label>
                  <Input
                    id="smtp-host"
                    placeholder="Server-managed transport"
                    bind:value={smtpHost}
                    disabled
                  />
                </div>
              </div>
              <div class="space-y-2">
                <label for="smtp-footer-text" class="text-sm font-medium">Footer text</label>
                <textarea
                  id="smtp-footer-text"
                  bind:value={smtpFooterText}
                  rows={4}
                  class="w-full rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                  placeholder="You are receiving this because you subscribed to updates from this space."
                ></textarea>
                <p class="text-xs text-muted-foreground">
                  Appended to plain-text email bodies.
                </p>
              </div>
              <div class="space-y-2">
                <label for="smtp-footer-html" class="text-sm font-medium">Footer HTML</label>
                <textarea
                  id="smtp-footer-html"
                  bind:value={smtpFooterHtml}
                  rows={5}
                  class="w-full rounded-md border border-input bg-background px-3 py-2 font-mono text-sm ring-offset-background placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                  placeholder="<p>You are receiving this because you subscribed to updates from this space.</p>"
                ></textarea>
                <p class="text-xs text-muted-foreground">
                  Appended to HTML email bodies. Keep this short and sender-focused.
                </p>
              </div>
            </Card.Content>
          </Card.Root>

          <p class="text-xs text-muted-foreground">
            SMTP credentials remain server-managed, but sender identity, reply-to, and footer content now persist per space and are used by newsletters and subscription emails.
          </p>

          <div class="flex justify-end">
            <Button type="submit" disabled={savingEmail}>
              {#if savingEmail}
                <Loader2 class="mr-2 size-4 animate-spin" />
                Saving
              {:else}
                <Save class="mr-2 size-4" />
                Save email settings
              {/if}
            </Button>
          </div>
        </form>
      </Tabs.Content>
    </Tabs.Root>
  {/if}
</div>

<!-- Add domain dialog -->
<Dialog.Root bind:open={showAddDomain}>
  <Dialog.Content class="sm:max-w-md">
    <Dialog.Header>
      <Dialog.Title>{editingDomain ? "Edit custom domain" : "Add custom domain"}</Dialog.Title>
      <Dialog.Description>
        Enter your domain name. Verification instructions will be generated automatically.
      </Dialog.Description>
    </Dialog.Header>
    <form
      onsubmit={(e) => {
        e.preventDefault();
        handleAddDomain();
      }}
      class="space-y-4"
    >
      <div class="space-y-2">
        <label for="domain-name" class="text-sm font-medium">Domain</label>
        <Input
          id="domain-name"
          placeholder="blog.example.com"
          bind:value={newDomain}
          required
        />
      </div>
      <label class="flex items-center gap-2">
        <input
          type="checkbox"
          bind:checked={newDomainPrimary}
          class="size-4 rounded border"
        />
        <span class="text-sm">Set as primary domain</span>
      </label>
      <Dialog.Footer>
        <Button
          variant="outline"
          type="button"
          onclick={() => {
            showAddDomain = false;
            editingDomain = null;
            newDomain = "";
            newDomainPrimary = false;
          }}>Cancel</Button
        >
        <Button type="submit" disabled={addingDomain || !newDomain}>
          {addingDomain ? (editingDomain ? "Saving..." : "Adding...") : (editingDomain ? "Save domain" : "Add domain")}
        </Button>
      </Dialog.Footer>
    </form>
  </Dialog.Content>
</Dialog.Root>

<!-- Import confirmation -->
<AlertDialog.Root bind:open={showImportConfirm}>
  <AlertDialog.Content>
    <AlertDialog.Header>
      <AlertDialog.Title>Import space</AlertDialog.Title>
      <AlertDialog.Description>
        This will create a new space from the reviewed export file. Existing spaces are not affected.
      </AlertDialog.Description>
    </AlertDialog.Header>
    {#if importValidation}
      <div class="space-y-4 text-sm">
        <div class="grid gap-3 sm:grid-cols-3">
          <div class="rounded-lg border p-3">
            <p class="text-[11px] uppercase tracking-wide text-muted-foreground">Collections</p>
            <p class="mt-1 text-lg font-semibold">{importValidation.collections}</p>
          </div>
          <div class="rounded-lg border p-3">
            <p class="text-[11px] uppercase tracking-wide text-muted-foreground">Entries</p>
            <p class="mt-1 text-lg font-semibold">{importValidation.entries}</p>
          </div>
          <div class="rounded-lg border p-3">
            <p class="text-[11px] uppercase tracking-wide text-muted-foreground">Target slug</p>
            <p class="mt-1 text-sm font-semibold">{importValidation.suggested.slug || "—"}</p>
          </div>
        </div>
        {#if importValidation.warnings?.length}
          <div class="rounded-lg border border-amber-200 bg-amber-50 p-3 text-amber-900">
            <p class="font-medium">Warnings</p>
            <ul class="mt-2 list-disc space-y-1 pl-5 text-xs">
              {#each importValidation.warnings as warning}
                <li>{warning}</li>
              {/each}
            </ul>
          </div>
        {/if}
        {#if importValidation.errors?.length}
          <div class="rounded-lg border border-red-200 bg-red-50 p-3 text-red-900">
            <p class="font-medium">Errors</p>
            <ul class="mt-2 list-disc space-y-1 pl-5 text-xs">
              {#each importValidation.errors as error}
                <li>{error}</li>
              {/each}
            </ul>
          </div>
        {/if}
      </div>
    {/if}
    <AlertDialog.Footer>
      <AlertDialog.Cancel>Cancel</AlertDialog.Cancel>
      <AlertDialog.Action onclick={handleImport} disabled={importing || !importValidation?.valid}>
        {importing ? "Importing..." : "Import"}
      </AlertDialog.Action>
    </AlertDialog.Footer>
  </AlertDialog.Content>
</AlertDialog.Root>

<AlertDialog.Root bind:open={showTransferConfirm}>
  <AlertDialog.Content>
    <AlertDialog.Header>
      <AlertDialog.Title>Transfer this space?</AlertDialog.Title>
      <AlertDialog.Description>
        This moves the space into {transferPreview?.target_organization_name ?? "the selected organization"} and remaps every member and carried user reference by email.
      </AlertDialog.Description>
    </AlertDialog.Header>

    {#if transferPreview}
      <div class="max-h-80 space-y-3 overflow-y-auto rounded-md border px-3 py-3">
        <div class="flex items-center justify-between text-sm">
          <span class="font-medium">Transfer review</span>
          <Badge variant={transferPreview.unresolved_count === 0 ? "outline" : "destructive"}>
            {transferPreview.unresolved_count === 0 ? "Ready" : `${transferPreview.unresolved_count} unresolved`}
          </Badge>
        </div>
        {#each transferPreview.member_mappings as mapping}
          <div class="rounded-md border px-3 py-2 text-sm">
            <div class="flex items-center justify-between gap-3">
              <div class="min-w-0">
                <p class="truncate font-medium">{mapping.name}</p>
                <p class="truncate text-muted-foreground">{mapping.email}</p>
              </div>
              <Badge variant={mapping.status === "ready" ? "outline" : "destructive"}>
                {mapping.status}
              </Badge>
            </div>
            <div class="mt-2 text-xs text-muted-foreground">
              {#if mapping.is_member}
                Current role: {mapping.role || "member"}
              {:else}
                Historical reference carried by this space
              {/if}
              {#if mapping.target_name}
                {" "}• Target account: {mapping.target_name}
              {/if}
            </div>
          </div>
        {/each}
      </div>
    {/if}

    <AlertDialog.Footer>
      <AlertDialog.Cancel>Cancel</AlertDialog.Cancel>
      <AlertDialog.Action
        onclick={confirmTransfer}
        disabled={transfering || (transferPreview?.unresolved_count ?? 1) > 0}
      >
        {transfering ? "Transferring..." : "Transfer space"}
      </AlertDialog.Action>
    </AlertDialog.Footer>
  </AlertDialog.Content>
</AlertDialog.Root>

<AlertDialog.Root bind:open={showDeleteDomain}>
  <AlertDialog.Content>
    <AlertDialog.Header>
      <AlertDialog.Title>Remove domain</AlertDialog.Title>
      <AlertDialog.Description>
        {#if deletingDomain}
          Remove <span class="font-medium">{deletingDomain.domain}</span> from this space?
        {/if}
      </AlertDialog.Description>
    </AlertDialog.Header>
    <AlertDialog.Footer>
      <AlertDialog.Cancel onclick={() => {
        deletingDomain = null;
        showDeleteDomain = false;
      }}>Cancel</AlertDialog.Cancel>
      <AlertDialog.Action onclick={deleteDomain} disabled={deleteDomainPending}>
        {deleteDomainPending ? "Removing..." : "Remove"}
      </AlertDialog.Action>
    </AlertDialog.Footer>
  </AlertDialog.Content>
</AlertDialog.Root>
