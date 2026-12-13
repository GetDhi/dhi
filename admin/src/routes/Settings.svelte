<script lang="ts">
  import { untrack } from "svelte";
  import { defaults } from "$lib/regional/index.svelte";
  import TimezonePicker from "$lib/regional/TimezonePicker.svelte";
  import { preferredTimezone } from "$lib/regional/timezones";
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

  import * as Tabs from "$lib/components/ui/tabs";
  import * as Dialog from "$lib/components/ui/dialog";
  import * as AlertDialog from "$lib/components/ui/alert-dialog";
  import * as Tooltip from "$lib/components/ui/tooltip";
  import {
    Loader2,
    Save,
    Plus,
    Trash2,
    ArrowUp,
    ArrowDown,
    Globe,
    Download,
    Copy,
    Upload,
    Mail,
    CheckCircle,
    Clock,
    X,
    Check,
    Pencil,
    RefreshCw,
    ShieldAlert,
  } from "@lucide/svelte";
  import { assetsApi } from "$lib/api/assets";
  import * as Select from "$lib/components/ui/select";
  const tabNames = ["general", "appearance", "domains", "import-export", "comments", "email"];
  let activeTab = $state(new URLSearchParams(window.location.search).get("tab") || "general");
  const canManageSite = $derived(!!app.currentSpace?.capabilities?.manage_site);
  const canManageDomains = $derived(!!app.currentSpace?.capabilities?.manage_domains);
  const canExport = $derived(!!app.currentSpace?.capabilities?.export_data);
  const canTransfer = $derived(app.currentSpace?.role === "owner");
  const availableTabs = $derived(tabNames.filter(tab => tab === "domains" ? canManageDomains : tab === "import-export" || canManageSite));
  let savedForms = $state<Record<string, string>>({});
  function formState(tab: string): string {
    switch (tab) {
      case "general": return JSON.stringify([siteName, tagline, logoUrl, postsPerPage, timezone, dateFormat, timeFormat, seoTitleSuffix, seoDescription]);
      case "appearance": return JSON.stringify([themeKey, accentColor, themeShowSidebar, themeFooterText, themeCommentsLayout, themeCommentsShowCount, themeCommentsEyebrow, themeCommentsTitle, themeCommentsEmptyTitle, themeCommentsEmptyBody, themeCommentsFormEyebrow, themeCommentsFormTitle, themeCommentsSubmitLabel, themeCommentsReplyLabel, themeCommentsCancelReplyLabel, themeCommentsClosedTitle, themeCommentsSuccessPending, themeCommentsSuccessApproved, navItems]);
      case "comments": return JSON.stringify(currentCommentPolicy());
      case "email": return JSON.stringify([smtpFromName, smtpFrom, smtpReplyTo, smtpFooterText, smtpFooterHtml]);
      case "preferences": return adminTableDensity;
      default: return "";
    }
  }
  const generalDirty = $derived(savedForms.general !== formState("general"));
  const appearanceDirty = $derived(savedForms.appearance !== formState("appearance"));
  const commentsDirty = $derived(savedForms.comments !== formState("comments"));
  const emailDirty = $derived(savedForms.email !== formState("email"));
  const preferencesDirty = $derived(savedForms.preferences !== formState("preferences"));
  let loadError = $state("");
  let actionError = $state("");
  let actionScope = $state("");
  let domainError = $state("");
  let domainsLoadedFor = $state("");
  let organizationsError = $state("");
  let settingsRequest = 0;
  let settingsSlug = "";
  let domainRequest = 0;
  $effect(() => {
    if (!app.currentSpace?.capabilities) return;
    if (!availableTabs.includes(activeTab)) activeTab = availableTabs[0] ?? "import-export";
    const params = new URLSearchParams(window.location.search);
    params.set("tab", activeTab);
    window.history.replaceState(window.history.state, "", `${window.location.pathname}?${params}`);
    untrack(() => { actionError = ""; });
  });
  let loading = $state(true);
  // General settings
  let siteName = $state("");
  let tagline = $state("");
  let logoUrl = $state("");
  let timezone = $state("UTC");
  let dateFormat = $state("MMM D, YYYY");
  let timeFormat = $state<"12h" | "24h">("24h");
  let seoTitleSuffix = $state("");
  let seoDescription = $state("");
  let postsPerPage = $state(10);
  let savingGeneral = $state(false);
  let uploadingLogo = $state(false);
  const DATE_FORMATS = [
    { value: "MMM D, YYYY", label: "Jan 23, 2025" },
    { value: "DD/MM/YYYY", label: "23/01/2025" },
    { value: "MM/DD/YYYY", label: "01/23/2025 (US)" },
    { value: "YYYY-MM-DD", label: "2025-01-23 (ISO)" },
    { value: "D MMMM YYYY", label: "23 January 2025" },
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
  let themeCommentsSuccessApproved = $state(
    "Comment posted. Refresh the page if it does not appear immediately.",
  );
  let navItems = $state<NavigationItem[]>([]);
  let savingAppearance = $state(false);
  let adminTableDensity = $state<"compact" | "default" | "comfortable">("default");
  let savingAdminPreferences = $state(false);
  let preferencesError = $state("");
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
  let importInput = $state<HTMLInputElement>();
  let showImportConfirm = $state(false);
  let importPreview = $state<SpaceExport | null>(null);
  let importName = $state("");
  let importSlug = $state("");
  let importValidation = $state<ImportValidationResult | null>(null);
  let organizations = $state<Organization[]>([]);
  const targetOrganizations = $derived(organizations.filter(org => org.id !== auth.user?.organization?.id));
  let organizationsLoaded = $state(false);
  let organizationsLoading = $state(false);
  let transferTargetOrgSlug = $state("");
  let transferPreview = $state<SpaceTransferPreflight | null>(null);
  let transfering = $state(false);
  let loadingTransferPreview = $state(false);
  let showTransferConfirm = $state(false);
  // Email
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
    const slug = app.currentSpace?.slug;
    if (slug && slug !== settingsSlug) {
      settingsSlug = slug;
      untrack(() => { void loadSettings(slug); });
    }
  });
  $effect(() => {
    if (activeTab === "import-export" && canTransfer && !organizationsLoaded) {
      untrack(() => { void loadOrganizations(); });
    }
  });
  async function loadSettings(slug = app.currentSpace?.slug) {
    if (!slug) return;
    const request = ++settingsRequest;
    loading = true;
    loadError = "";
    actionError = "";
    domainsLoadedFor = "";
    domains = [];
    domainRequest++;
    showAddDomain = showDeleteDomain = showImportConfirm = showTransferConfirm = false;
    transferPreview = null;
    transferTargetOrgSlug = "";
    importFile = null;
    importPreview = null;
    importValidation = null;
    try {
      const { space } = await spacesApi.get(slug);
      if (request !== settingsRequest || app.currentSpace?.slug !== slug) return;
      preferencesError = "";
      const settings = (space.site ?? {}) as Partial<SiteSettings>;
      siteName = settings.site_name ?? space.name;
      tagline = settings.tagline ?? "";
      seoTitleSuffix = settings.seo?.title_suffix ?? "";
      seoDescription = settings.seo?.description ?? "";
      postsPerPage = settings.posts_per_page ?? 10;
      navItems = settings.navigation ?? [];
      themeKey = settings.theme?.key ?? "default";
      accentColor = (settings.theme?.settings?.accent_color as string) ?? "#6366f1";
      themeShowSidebar = !!settings.theme?.settings?.show_sidebar;
      themeFooterText = (settings.theme?.settings?.footer_text as string) ?? "";
      themeCommentsLayout =
        (settings.theme?.settings?.comments_layout as "split" | "stacked") ?? "split";
      themeCommentsShowCount = settings.theme?.settings?.comments_show_count !== false;
      themeCommentsEyebrow = (settings.theme?.settings?.comments_eyebrow as string) ?? "Discussion";
      themeCommentsTitle = (settings.theme?.settings?.comments_title as string) ?? "Comments";
      themeCommentsEmptyTitle =
        (settings.theme?.settings?.comments_empty_title as string) ?? "No approved comments yet";
      themeCommentsEmptyBody =
        (settings.theme?.settings?.comments_empty_body as string) ??
        "Be the first reader to join the conversation.";
      themeCommentsFormEyebrow =
        (settings.theme?.settings?.comments_form_eyebrow as string) ?? "Join in";
      themeCommentsFormTitle =
        (settings.theme?.settings?.comments_form_title as string) ?? "Leave a comment";
      themeCommentsSubmitLabel =
        (settings.theme?.settings?.comments_submit_label as string) ?? "Submit comment";
      themeCommentsReplyLabel =
        (settings.theme?.settings?.comments_reply_label as string) ?? "Reply";
      themeCommentsCancelReplyLabel =
        (settings.theme?.settings?.comments_cancel_reply_label as string) ?? "Cancel reply";
      themeCommentsClosedTitle =
        (settings.theme?.settings?.comments_closed_title as string) ?? "Comments are closed";
      themeCommentsSuccessPending =
        (settings.theme?.settings?.comments_success_pending as string) ??
        "Comment submitted. It will appear once approved.";
      themeCommentsSuccessApproved =
        (settings.theme?.settings?.comments_success_approved as string) ??
        "Comment posted. Refresh the page if it does not appear immediately.";
      adminTableDensity =
        auth.user?.preferences?.admin?.table_density === "compact" ||
        auth.user?.preferences?.admin?.table_density === "comfortable"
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
      timezone = preferredTimezone(settings.regional?.timezone ?? defaults.timezone);
      dateFormat = settings.regional?.date_format ?? defaults.date_format;
      timeFormat = settings.regional?.time_format ?? defaults.time_format;
      duplicateName = `${space.name} Copy`;
      duplicateSlug = duplicateSlugify(`${space.slug}-copy`);
      savedForms = Object.fromEntries(["general", "appearance", "comments", "email", "preferences"].map(tab => [tab, formState(tab)]));
    } catch (err) {
      if (request === settingsRequest) loadError = err instanceof Error ? err.message : "Failed to load settings";
    } finally {
      if (request === settingsRequest) loading = false;
    }
  }
  async function loadOrganizations() {
    organizationsLoading = true;
    organizationsError = "";
    try {
      const { organizations: next } = await authApi.organizations();
      organizations = next ?? [];
    } catch (err) {
      organizationsError = err instanceof Error ? err.message : "Failed to load organizations";
    } finally {
      organizationsLoading = false;
      organizationsLoaded = true;
    }
  }
  async function handleLogoUpload(e: Event) {
    const input = e.target as HTMLInputElement;
    const file = input.files?.[0];
    if (!file || !app.currentSpace || !canManageSite) return;
    const slug = app.currentSpace.slug;
    actionError = "";
    uploadingLogo = true;
    try {
      const res = await assetsApi.upload(slug, file);
      if (app.currentSpace?.slug !== slug) return;
      logoUrl = res.asset?.url ?? "";
      toast.success("Logo uploaded. Save changes to apply it.");
    } catch {
      toast.error("Failed to upload logo");
    } finally {
      uploadingLogo = false;
      input.value = "";
    }
  }
  async function saveGeneral() {
    if (!app.currentSpace || !canManageSite) return;
    actionError = "";
    if (!siteName.trim()) {
      actionError = "Enter a site name.";
      return;
    }
    savingGeneral = true;
    try {
      const { space } = await spacesApi.updateSite(app.currentSpace.slug, {
        regional: { timezone, date_format: dateFormat, time_format: timeFormat },
        site_name: siteName.trim(),
        tagline,
        logo_url: logoUrl,
        posts_per_page: postsPerPage,
        seo: {
          title_suffix: seoTitleSuffix,
          description: seoDescription,
        },
      });
      app.updateSpaceSite(space);
      savedForms.general = formState("general");
      toast.success("Settings saved");
    } catch (err) {
      actionError = err instanceof Error ? err.message : "Failed to save settings";
    } finally {
      savingGeneral = false;
    }
  }
  function validNavUrl(value: string) {
    return /^(\/(?!\/)|#|https?:\/\/|mailto:|tel:)/i.test(value.trim()) && !/[\s\x00-\x1f]/.test(value.trim());
  }
  function moveNavItem(index: number, direction: number) {
    const next = [...navItems];
    [next[index], next[index + direction]] = [next[index + direction], next[index]];
    navItems = next;
  }
  // Navigation helpers
  function addNavItem() {
    navItems = [...navItems, { label: "", url: "" }];
  }
  function removeNavItem(index: number) {
    navItems = navItems.filter((_, i) => i !== index);
  }
  function updateNavItem(index: number, field: "label" | "url", value: string) {
    navItems = navItems.map((item, i) => (i === index ? { ...item, [field]: value } : item));
  }
  async function saveAppearance() {
    if (!app.currentSpace || !canManageSite) return;
    actionError = "";
    if (navItems.some(item => !item.label.trim() || !validNavUrl(item.url))) {
      actionError = "Each navigation link needs a label and a URL starting with /, #, https://, http://, mailto:, or tel:.";
      return;
    }
    if (!/^#[0-9a-f]{6}$/i.test(accentColor)) {
      actionError = "Enter a six-digit hex color, such as #6366f1.";
      return;
    }
    savingAppearance = true;
    try {
      const { space } = await spacesApi.updateSite(app.currentSpace.slug, {
        theme: {
          key: themeKey,
          settings: {
            ...app.currentSpace.site?.theme?.settings,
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
        navigation: navItems.map(item => ({ label: item.label.trim(), url: item.url.trim() })),
      });
      app.updateSpaceSite(space);
      savedForms.appearance = formState("appearance");
      toast.success("Appearance saved");
    } catch (err) {
      actionError = err instanceof Error ? err.message : "Failed to save appearance";
    } finally {
      savingAppearance = false;
    }
  }
  async function saveAdminPreferences() {
    preferencesError = "";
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
      savedForms.preferences = formState("preferences");
      toast.success("Admin preferences saved");
    } catch (err) {
      preferencesError = err instanceof Error ? err.message : "Failed to save admin preferences";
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
    if (!app.currentSpace || !canManageSite) return;
    actionError = "";
    savingComments = true;
    try {
      const { space } = await spacesApi.updateSite(app.currentSpace.slug, {
        comments: currentCommentPolicy(),
      });
      app.updateSpaceSite(space);
      savedForms.comments = formState("comments");
      toast.success("Comment defaults saved");
    } catch (err) {
      actionError = err instanceof Error ? err.message : "Failed to save comment defaults";
    } finally {
      savingComments = false;
    }
  }
  // Domains
  async function loadDomains() {
    const slug = app.currentSpace?.slug;
    if (!slug || !canManageDomains) return;
    const request = ++domainRequest;
    domainsLoadedFor = slug;
    domainsLoading = true;
    domainError = "";
    try {
      const res = await spacesApi.listDomains(slug);
      if (request === domainRequest && slug === app.currentSpace?.slug) domains = res.domains ?? [];
    } catch (err) {
      if (request === domainRequest) domainError = err instanceof Error ? err.message : "Failed to load domains";
    } finally {
      if (request === domainRequest) domainsLoading = false;
    }
  }
  async function handleAddDomain() {
    if (!app.currentSpace || !canManageDomains || !newDomain.trim()) return;
    actionError = "";
    actionScope = "domains";
    addingDomain = true;
    try {
      if (editingDomain) {
        await spacesApi.updateDomain(app.currentSpace.slug, editingDomain.id, {
          domain: newDomain.trim().toLowerCase(),
          is_primary: newDomainPrimary,
        });
        toast.success("Domain updated");
      } else {
        await spacesApi.createDomain(app.currentSpace.slug, {
          domain: newDomain.trim().toLowerCase(),
          is_primary: newDomainPrimary,
        });
        toast.success("Domain added");
      }
      actionError = "";
      showAddDomain = false;
      editingDomain = null;
      newDomain = "";
      newDomainPrimary = false;
      await loadDomains();
    } catch (err) {
      actionError = err instanceof Error ? err.message : "Failed to add domain";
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
    if (!app.currentSpace || !canManageDomains) return;
    actionError = "";
    actionScope = "domains";
    verifyingDomain = domain.id;
    try {
      const res = await spacesApi.verifyDomain(app.currentSpace.slug, domain.id);
      const next = res.domain;
      domains = domains.map((item) => (item.id === next.id ? next : item));
      toast.success(next.verified_at ? "Domain verified" : "Verification check completed");
    } catch (err) {
      actionError = err instanceof Error ? err.message : "Failed to verify domain";
    } finally {
      verifyingDomain = null;
    }
  }
  async function refreshDomainHealth(domain: Domain) {
    if (!app.currentSpace || !canManageDomains) return;
    actionError = "";
    actionScope = "domains";
    refreshingDomain = domain.id;
    try {
      const res = await spacesApi.refreshDomainHealth(app.currentSpace.slug, domain.id);
      const next = res.domain;
      domains = domains.map((item) => (item.id === next.id ? next : item));
      toast.success("Domain health refreshed");
    } catch (err) {
      actionError = err instanceof Error ? err.message : "Failed to refresh domain health";
    } finally {
      refreshingDomain = null;
    }
  }
  async function deleteDomain() {
    if (!app.currentSpace || !canManageDomains || !deletingDomain) return;
    actionError = "";
    actionScope = "domains";
    deleteDomainPending = true;
    try {
      await spacesApi.deleteDomain(app.currentSpace.slug, deletingDomain.id);
      toast.success("Domain removed");
      deletingDomain = null;
      showDeleteDomain = false;
      await loadDomains();
    } catch (err) {
      actionError = err instanceof Error ? err.message : "Failed to remove domain";
    } finally {
      deleteDomainPending = false;
    }
  }
  // Export
  async function handleExport() {
    if (!app.currentSpace || !canExport) return;
    actionError = "";
    actionScope = "export";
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
      actionError = "Failed to export space. Try again.";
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
    if (!app.currentSpace || !canExport) return;
    actionError = "";
    actionScope = "duplicate";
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
      actionError = err instanceof Error ? err.message : "Failed to duplicate space";
    } finally {
      duplicating = false;
    }
  }
  async function prepareTransfer() {
    if (!app.currentSpace || !canTransfer || !transferTargetOrgSlug) return;
    actionError = "";
    actionScope = "transfer";
    loadingTransferPreview = true;
    try {
      const { transfer } = await spacesApi.transferPreflight(app.currentSpace.slug, {
        target_organization_slug: transferTargetOrgSlug,
      });
      transferPreview = transfer;
      showTransferConfirm = true;
    } catch (err) {
      actionError = err instanceof Error ? err.message : "Failed to prepare transfer";
    } finally {
      loadingTransferPreview = false;
    }
  }
  async function confirmTransfer() {
    if (!app.currentSpace || !canTransfer || !transferPreview || transferPreview.unresolved_count > 0) return;
    const targetSlug = transferPreview.target_organization_slug;
    actionError = "";
    actionScope = "transfer";
    transfering = true;
    try {
      await spacesApi.transfer(app.currentSpace.slug, {
        target_organization_slug: targetSlug,
      });
      showTransferConfirm = false;
      toast.success("Space transferred");
      app.reset();
      await auth.logout();
      navigate(`/login?org=${encodeURIComponent(targetSlug)}`);
    } catch (err) {
      actionError = err instanceof Error ? err.message : "Failed to transfer space";
    } finally {
      transfering = false;
    }
  }
  // Import
  function handleFileSelect(e: Event) {
    const input = e.target as HTMLInputElement;
    actionError = "";
    importFile = input.files?.[0] ?? null;
    importPreview = null;
    importValidation = null;
    showImportConfirm = false;
  }
  async function handleImport() {
    if (!importPreview || !importValidation?.valid || !importName.trim() || !/^[a-z0-9]+(?:-[a-z0-9]+)*$/.test(importSlug)) return;
    actionError = "";
    actionScope = "import";
    importing = true;
    try {
      await spacesApi.importSpace({ ...importPreview, space: { ...importPreview.space, name: importName.trim(), slug: importSlug } });
      if (importInput) importInput.value = "";
      toast.success("Space imported successfully");
      showImportConfirm = false;
      importFile = null;
      importPreview = null;
      importValidation = null;
      await app.loadSpaces();
    } catch (err) {
      actionError = err instanceof Error ? err.message : "Failed to import space";
    } finally {
      importing = false;
    }
  }
  async function analyzeImport() {
    if (!importFile) return;
    actionError = "";
    actionScope = "import";
    importing = true;
    try {
      const text = await importFile.text();
      const data = JSON.parse(text) as SpaceExport;
      const res = await spacesApi.validateImportSpace(data);
      importName = data.space?.name ?? "";
      importSlug = data.space?.slug ?? "";
      importPreview = data;
      importValidation = res.validation;
      showImportConfirm = true;
    } catch (err) {
      actionError = err instanceof SyntaxError
        ? "This file is not valid JSON. Choose a Dhi space export."
        : err instanceof Error ? err.message : "Failed to analyze import file";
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
    if (!app.currentSpace || !canManageSite) return;
    actionError = "";
    savingEmail = true;
    try {
      const { space } = await spacesApi.updateSite(app.currentSpace.slug, {
        email: {
          from_name: smtpFromName,
          from_email: smtpFrom,
          reply_to_email: smtpReplyTo,
          footer_text: smtpFooterText,
          footer_html: smtpFooterHtml,
        },
      });
      app.updateSpaceSite(space);
      savedForms.email = formState("email");
      toast.success("Email settings saved");
    } catch (err) {
      actionError = err instanceof Error ? err.message : "Failed to save email settings";
    } finally {
      savingEmail = false;
    }
  }
  // Load domains when switching to domains tab
  $effect(() => {
    if (activeTab === "domains" && canManageDomains && !loading && app.currentSpace && domainsLoadedFor !== app.currentSpace.slug) {
      untrack(() => { void loadDomains(); });
    }
  });
</script>

<div class="min-w-0 space-y-4">
  <div>
    <h1 class="text-2xl font-semibold tracking-tight">Settings</h1>
    <p class="text-sm text-muted-foreground">
      {app.currentSpace?.name ?? "Space settings"}
    </p>
  </div>

  <Tabs.Root value={activeTab} onValueChange={(v) => (activeTab = v)}>
    <Tabs.List class="admin-sticky-bar max-w-full overflow-x-auto justify-start">
      {#each availableTabs as tab}
        <Tabs.Trigger value={tab}>{({ general: "General", appearance: "Appearance", domains: "Domains", "import-export": "Import / Export", comments: "Comments", email: "Email" })[tab]}</Tabs.Trigger>
      {/each}
    </Tabs.List>
    {#if !app.currentSpace && !app.spacesLoading}
      <p class="py-6 text-sm text-muted-foreground">Choose a space to view its settings.</p>
    {:else if loading}
      <div role="status" class="flex min-h-64 items-center justify-center gap-2 text-sm text-muted-foreground"><Loader2 class="size-4 animate-spin" />Loading settings…</div>
    {:else if loadError}
      <div role="alert" class="py-6 space-y-3"><p class="text-sm text-destructive">{loadError}</p><Button variant="outline" onclick={() => loadSettings()}>Try again</Button></div>
    {:else}

      <!-- General tab -->
      <Tabs.Content value="general">
        <form
          onsubmit={(e) => {
            e.preventDefault();
            saveGeneral();
          }}
          class="mt-4 space-y-0"
        >
          <fieldset disabled={savingGeneral} class="min-w-0">
          <section class="settings-section">
            <div class="section-heading">
              <h2 class="text-sm font-semibold">Site identity</h2>

            </div>
            <div class="section-content space-y-4">
              <div class="grid gap-4 sm:grid-cols-2">
                <div class="space-y-2">
                  <label for="site-name" class="text-sm font-medium">Site name</label>
                  <Input id="site-name" placeholder="My site" required bind:value={siteName} />
                </div>
                <div class="space-y-2">
                  <label for="tagline" class="text-sm font-medium">Tagline</label>
                  <Input id="tagline" placeholder="A short description" bind:value={tagline} />
                </div>
              </div>
              <div class="space-y-2">
                <label for="posts-per-page" class="text-sm font-medium">Posts per page</label>
                <Input
                  id="posts-per-page"
                  type="number"
                  required step="1" min="1"
                  max="100"
                  bind:value={postsPerPage}
                  class="w-24"
                />
              </div>
            </div>
          </section>

          <!-- Logo -->
          <section class="settings-section">
            <div class="section-heading">
              <h2 class="text-sm font-semibold">Logo</h2>
              <p class="mt-1 text-sm text-muted-foreground">Upload a logo used in the public site header</p>
            </div>
            <div class="section-content space-y-3">
              {#if logoUrl}
                <div class="flex items-center gap-4">
                  <img
                    src={logoUrl}
                    alt="Site logo"
                    class="h-12 max-w-48 rounded border object-contain"
                  />
                  <Button variant="outline" size="sm" disabled={uploadingLogo} onclick={clearLogo}>Remove</Button>
                </div>
              {/if}
              <div>
                <input
                  aria-label="Upload site logo"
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
                  Save changes to apply the logo.
                </p>
              </div>
            </div>
          </section>

          <!-- Regional -->
          <section class="settings-section">
            <div class="section-heading">
              <h2 class="text-sm font-semibold">Regional settings</h2>
            </div>
            <div class="section-content space-y-4">
              <div class="grid gap-4 lg:grid-cols-3">
                <div class="space-y-2">
                  <label for="timezone" class="text-sm font-medium">Timezone</label>
                  <TimezonePicker id="timezone" bind:value={timezone} />
                </div>
                <div class="space-y-2">
                  <label for="date-format" class="text-sm font-medium">Date format</label>
                  <Select.Root
                    type="single"
                    value={dateFormat}
                    onValueChange={(v) => {
                      if (v) dateFormat = v;
                    }}
                  >
                    <Select.Trigger id="date-format" class="w-full">
                      {DATE_FORMATS.find((f) => f.value === dateFormat)?.label ?? dateFormat}
                    </Select.Trigger>
                    <Select.Content>
                      {#each DATE_FORMATS as fmt}
                        <Select.Item value={fmt.value}>{fmt.label}</Select.Item>
                      {/each}
                    </Select.Content>
                  </Select.Root>
                </div>
              <div class="space-y-2">
                <label for="time-format" class="text-sm font-medium">Time format</label>
                <select
                  id="time-format"
                  class="h-9 w-full rounded-md border bg-background px-3 text-sm"
                  bind:value={timeFormat}
                >
                  <option value="24h">24-hour · 14:30</option><option value="12h">
                    12-hour · 2:30 PM
                  </option>
                </select>
              </div>
              </div>
            </div>
          </section>

          <section class="settings-section">
            <div class="section-heading">
              <h2 class="text-sm font-semibold">SEO</h2>

            </div>
            <div class="section-content space-y-4">
              <div class="space-y-2">
                <label for="seo-suffix" class="text-sm font-medium">Title suffix</label>
                <Input id="seo-suffix" placeholder="My site" bind:value={seoTitleSuffix} />
                <p class="text-xs text-muted-foreground">
                  Page titles use “Title | Suffix”. Leave blank to omit the suffix.
                </p>
              </div>
              <div class="space-y-2">
                <label for="seo-desc" class="text-sm font-medium">Meta description</label>
                <Input
                  id="seo-desc"
                  placeholder="Default meta description for your site"
                  bind:value={seoDescription}
                />
              </div>
            </div>
          </section>

          <div class="flex flex-wrap items-center justify-end gap-3 py-4">
            {#if actionError}<p role="alert" class="mr-auto text-sm text-destructive">{actionError}</p>{/if}
            {#if generalDirty}<span class="text-xs text-muted-foreground">Unsaved changes</span>{/if}
            <Button type="submit" disabled={savingGeneral || uploadingLogo || !generalDirty}>
              {#if savingGeneral}
                <Loader2 class="mr-2 size-4 animate-spin" />
              {:else}
                <Save class="mr-2 size-4" />
              {/if}
              Save changes
            </Button>
          </div>
        </fieldset>
        </form>
      </Tabs.Content>

      <!-- Appearance tab -->
      <Tabs.Content value="appearance">
        <form class="mt-4 space-y-0" onsubmit={(e) => { e.preventDefault(); void saveAppearance(); }}>
          <fieldset disabled={savingAppearance} class="min-w-0">
          <section class="settings-section">
            <div class="section-heading"><h2 class="text-sm font-semibold">Public theme</h2></div>
            <div class="section-content space-y-4">
              <p class="text-sm">Default <Badge variant="outline">Active theme</Badge></p>
              <label class="flex items-center justify-between gap-4 text-sm">
                Show home page sidebar
                <Switch aria-label="Show home page sidebar" bind:checked={themeShowSidebar} />
              </label>
              <label class="block space-y-2"><span class="text-sm font-medium">Footer text</span><Input bind:value={themeFooterText} placeholder="Published with Dhi." /></label>
            </div>
          </section>

          <!-- Accent color -->
          <section class="settings-section">
            <div class="section-heading">
              <h2 class="text-sm font-semibold">Accent color</h2>
              <p class="mt-1 text-sm text-muted-foreground">
                Primary color used for buttons, links, and highlights
              </p>
            </div>
            <div class="section-content space-y-4">
              <div class="flex flex-wrap gap-2">
                {#each ACCENT_PRESETS as preset}
                  <Tooltip.Root>
                    <Tooltip.Trigger>
                      {#snippet child({ props })}
                        <button
                          type="button"
                          {...props}
                          aria-label={preset.label} aria-pressed={accentColor === preset.color}
                          class="group relative flex size-10 items-center justify-center rounded-full border-2 transition-transform hover:scale-110 {accentColor ===
                          preset.color
                            ? 'border-foreground'
                            : 'border-transparent'}"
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
                <label for="custom-color" class="text-sm font-medium">Custom</label>
                <div class="flex items-center gap-2">
                  <input
                    id="custom-color"
                    type="color"
                    bind:value={accentColor}
                    class="size-8 cursor-pointer rounded border-0 bg-transparent p-0"
                  />
                  <Input
                    value={accentColor}
                    oninput={(e) => (accentColor = (e.target as HTMLInputElement).value)}
                    aria-label="Accent hex color" class="w-28 font-mono text-sm" pattern={"#[0-9a-fA-F]{6}"} required
                    placeholder="#6366f1"
                  />
                </div>
              </div>
            </div>
          </section>

          <section class="settings-section">
            <div class="section-heading">
              <h2 class="text-sm font-semibold">Comment appearance</h2>
              <p class="mt-1 text-sm text-muted-foreground">
                Labels and messages shown on the public site.
              </p>
            </div>
            <div class="section-content space-y-4">
              <div class="grid gap-4 md:grid-cols-2">
                <div class="space-y-2">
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
                    <Select.Trigger aria-label="Comment layout" class="w-full">
                      {themeCommentsLayout === "stacked" ? "Stacked" : "Split"}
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

              <div class="py-2">
                <div class="flex items-start justify-between gap-4">
                  <div>
                    <p class="text-sm font-medium">Show comment count</p>
                    <p class="text-xs text-muted-foreground">
                      Display the total approved comment count in the discussion header.
                    </p>
                  </div>
                  <Switch aria-label="Show comment count" checked={themeCommentsShowCount}
                    onCheckedChange={(checked) => (themeCommentsShowCount = checked)}
                  />
                </div>
              </div>

              <details class="group">
                <summary class="cursor-pointer py-2 text-sm font-medium">Customize comment labels and messages</summary>
              <div class="mt-3 grid gap-4 md:grid-cols-2">
                <label class="space-y-2">
                  <span class="text-sm font-medium">Discussion overline</span>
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
                  <span class="text-sm font-medium">Form overline</span>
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
                <label class="space-y-2">
                  <span class="text-sm font-medium">Pending success message</span>
                  <Input bind:value={themeCommentsSuccessPending} />
                </label>
                <label class="space-y-2">
                  <span class="text-sm font-medium">Approved success message</span>
                  <Input bind:value={themeCommentsSuccessApproved} />
                </label>

              </div>
              </details>

            </div>
          </section>

          <!-- Navigation menu -->
          <section class="settings-section">
            <div class="section-heading">
              <h2 class="text-sm font-semibold">Navigation</h2>

            </div>
            <div class="section-content space-y-3">
              {#if navItems.length === 0}
                <p class="py-4 text-center text-sm text-muted-foreground">
                  No navigation links.
                </p>
              {:else}
                {#each navItems as item, i}
                  <div class="grid grid-cols-[1fr_auto] gap-2 sm:grid-cols-[1fr_1fr_auto]">
                    <div class="col-start-2 row-start-1 row-span-2 flex items-start gap-1 sm:col-start-3 sm:row-span-1">
                      <Button variant="ghost" size="icon-sm" aria-label={`Move link ${i + 1} up`} disabled={i === 0} onclick={() => moveNavItem(i, -1)}><ArrowUp class="size-4" /></Button>
                      <Button variant="ghost" size="icon-sm" aria-label={`Move link ${i + 1} down`} disabled={i === navItems.length - 1} onclick={() => moveNavItem(i, 1)}><ArrowDown class="size-4" /></Button>
                      <Button variant="ghost" size="icon-sm" aria-label={`Remove link ${i + 1}`} onclick={() => removeNavItem(i)}><X class="size-4" /></Button>
                    </div>
                    <Input
                      aria-label={`Link ${i + 1} label`}
                      placeholder="Label" required
                      value={item.label}
                      oninput={(e) =>
                        updateNavItem(i, "label", (e.target as HTMLInputElement).value)}
                      class="col-start-1 row-start-1"
                    />
                    <Input
                      aria-label={`Link ${i + 1} URL`}
                      placeholder="/about or https://example.com" required
                      value={item.url}
                      oninput={(e) => updateNavItem(i, "url", (e.target as HTMLInputElement).value)}
                      class="col-start-1 row-start-2 sm:col-start-2 sm:row-start-1"
                    />

                  </div>
                {/each}
              {/if}
              <Button variant="outline" size="sm" onclick={addNavItem} class="mt-2">
                <Plus class="mr-2 size-4" />
                Add item
              </Button>
            </div>
          </section>

          <div class="flex flex-wrap items-center justify-end gap-3 py-4">
            {#if actionError}<p role="alert" class="mr-auto text-sm text-destructive">{actionError}</p>{/if}
            {#if appearanceDirty}<span class="text-xs text-muted-foreground">Unsaved changes</span>{/if}
            <Button type="submit" disabled={savingAppearance || !appearanceDirty}>
              {#if savingAppearance}
                <Loader2 class="mr-2 size-4 animate-spin" />
              {:else}
                <Save class="mr-2 size-4" />
              {/if}
              Save appearance
            </Button>
          </div>
        </fieldset>
        </form>
          <section class="settings-section">
            <div class="section-heading">
              <h2 class="text-sm font-semibold">Admin preferences</h2>

            </div>
            <div class="section-content space-y-4">
              <div class="space-y-2">
                <span class="text-sm font-medium">Entry table density</span>
                <p class="text-xs text-muted-foreground">
                  Applies to your account. Collection preferences can override this default.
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
                  <Select.Trigger aria-label="Entry table density" class="w-full">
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
            <div class="flex flex-wrap items-center justify-end gap-3">
              {#if preferencesError}<p role="alert" class="mr-auto text-sm text-destructive">{preferencesError}</p>{/if}
              <Button onclick={saveAdminPreferences} disabled={savingAdminPreferences || !preferencesDirty}>
                {#if savingAdminPreferences}
                  <Loader2 class="mr-2 size-4 animate-spin" />
                {:else}
                  <Save class="mr-2 size-4" />
                {/if}
                Save admin preferences
              </Button>
            </div>
            </div>
          </section>
      </Tabs.Content>

      <!-- Domains tab -->
      <Tabs.Content value="domains">
        <div class="mt-4 space-y-0">
          <section class="settings-section">
            <div class="section-heading">
              <div class="flex items-center justify-between">
                <div>
                  <h2 class="text-sm font-semibold">Custom domains</h2>
                  <p class="mt-1 text-sm text-muted-foreground">Connect your own domain to this space</p>
                </div>

              </div>
            </div>
            <div class="section-content space-y-3">
                <Button
                  size="sm"
                  onclick={() => {
                    actionError = "";
                    editingDomain = null;
                    newDomain = "";
                    newDomainPrimary = false;
                    showAddDomain = true;
                  }}
                >
                  <Plus class="mr-2 size-4" />
                  Add domain
                </Button>
              {#if domainError}
                <div role="alert" class="space-y-3 py-4"><p class="text-sm text-destructive">{domainError}</p><Button variant="outline" onclick={loadDomains}>Try again</Button></div>
              {:else if domainsLoading}
                <div role="status" aria-label="Loading domains" class="flex items-center justify-center py-8">
                  <Loader2 class="size-5 animate-spin text-muted-foreground" />
                </div>
              {:else if domains.length === 0}
                <div class="flex flex-col items-center justify-center py-8 text-center">
                  <Globe class="mb-3 size-10 text-muted-foreground/50" />
                  <p class="text-sm text-muted-foreground">No custom domains configured.</p>
                </div>
              {:else}
                <div class="space-y-3">
                  {#each domains as domain}
                    <div class="flex min-w-0 flex-col gap-3 border-b py-4 xl:flex-row xl:justify-between">
                      <div class="flex min-w-0 items-start gap-3">
                        <Globe class="size-5 shrink-0 text-muted-foreground" />
                        <div>
                          <div class="flex flex-wrap items-center gap-2">
                            <p class="break-all font-medium">{domain.domain}</p>
                            {#if domain.is_primary}
                              <Badge variant="default" class="text-[10px]">Primary</Badge>
                            {/if}
                          </div>
                          <div class="flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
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
                            <span
                              class={`flex items-center gap-1 ${domainStatusTone(domain.health_status)}`}
                            >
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
                            <p class="mt-1 break-all font-mono">{domain.verification_host}</p>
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
                          disabled={!!verifyingDomain || !!refreshingDomain}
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
                          disabled={!!verifyingDomain || !!refreshingDomain}
                        >
                          {#if refreshingDomain === domain.id}
                            <Loader2 class="mr-1 size-3 animate-spin" />
                            Checking...
                          {:else}
                            <RefreshCw class="mr-1 size-3" />
                            Health
                          {/if}
                        </Button>
                        <Button
                          variant="ghost"
                          size="sm"
                          class="size-8 p-0"
                          aria-label={`Edit ${domain.domain}`}
                          onclick={() => { actionError = ""; openEditDomain(domain); }}
                        >
                          <Pencil class="size-4" />
                        </Button>
                        <Button
                          variant="ghost"
                          size="sm"
                          aria-label={`Remove ${domain.domain}`} class="size-8 p-0 text-destructive"
                          onclick={() => {
                            actionError = "";
                            deletingDomain = domain;
                            showDeleteDomain = true;
                          }}
                        >
                          <Trash2 class="size-4" />
                        </Button>
                      </div>
                    </div>
                  {/each}
                </div>
              {/if}
              {#if actionError && actionScope === "domains" && !showImportConfirm && !showTransferConfirm && !showAddDomain && !showDeleteDomain}<p role="alert" class="text-sm text-destructive">{actionError}</p>{/if}
            </div>
          </section>

          <p class="py-4 text-sm text-muted-foreground">Add the TXT record shown for each domain to verify ownership. Point its CNAME to your public Dhi hostname, or its A / AAAA record to your server address.</p>
        </div>
      </Tabs.Content>

      <!-- Import/Export tab -->
      <Tabs.Content value="import-export">
        <div class="mt-4 space-y-0">
          {#if canExport}
          <section class="settings-section">
            <div class="section-heading">
              <h2 class="text-sm font-semibold">
                <div class="flex items-center gap-2">
                  <Download class="size-5" />
                  Export space
                </div>
              </h2>
              <p class="mt-1 text-sm text-muted-foreground">
                Download collections, entries, and settings as JSON. Uploaded files are not included.
              </p>
            </div>
            <div class="section-content ">
              <Button onclick={handleExport} disabled={exporting} class="w-full sm:w-auto">
                {#if exporting}
                  <Loader2 class="mr-2 size-4 animate-spin" />
                  Exporting...
                {:else}
                  <Download class="mr-2 size-4" />
                  Export as JSON
                {/if}
              </Button>
              {#if actionError && actionScope === "export" && !showImportConfirm && !showTransferConfirm && !showAddDomain && !showDeleteDomain}<p role="alert" class="text-sm text-destructive">{actionError}</p>{/if}
            </div>
          </section>

          <section class="settings-section">
            <div class="section-heading">
              <h2 class="text-sm font-semibold">
                <div class="flex items-center gap-2">
                  <Copy class="size-5" />
                  Duplicate space
                </div>
              </h2>
              <p class="mt-1 text-sm text-muted-foreground">
                Copy content and settings in this organization. Media links keep using the original files.
              </p>
            </div>
            <div class="section-content space-y-3">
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
                disabled={duplicating ||
                  duplicateName.trim().length === 0 ||
                  duplicateSlug.trim().length === 0}
                class="w-full sm:w-auto"
              >
                {#if duplicating}
                  <Loader2 class="mr-2 size-4 animate-spin" />
                  Duplicating...
                {:else}
                  <Copy class="mr-2 size-4" />
                  Duplicate space
                {/if}
              </Button>
              {#if actionError && actionScope === "duplicate" && !showImportConfirm && !showTransferConfirm && !showAddDomain && !showDeleteDomain}<p role="alert" class="text-sm text-destructive">{actionError}</p>{/if}
            </div>
          </section>

          {/if}
          <section class="settings-section">
            <div class="section-heading">
              <h2 class="text-sm font-semibold">
                <div class="flex items-center gap-2">
                  <Upload class="size-5" />
                  Import space
                </div>
              </h2>
              <p class="mt-1 text-sm text-muted-foreground">
                Create a new space from a Dhi JSON export. Existing spaces are kept.
              </p>
            </div>
            <div class="section-content space-y-3">
              <input
                bind:this={importInput} aria-label="Import JSON file" disabled={importing}
                type="file"
                accept=".json,application/json"
                onchange={handleFileSelect}
                class="block w-full text-sm text-muted-foreground file:mr-4 file:rounded-md file:border-0 file:bg-primary file:px-4 file:py-2 file:text-sm file:font-medium file:text-primary-foreground hover:file:bg-primary/90"
              />
              {#if importFile}
                <div
                  class="flex items-center justify-between gap-3 rounded-lg border bg-muted/50 px-3 py-2"
                >
                  <span class="min-w-0 break-all text-sm">{importFile.name}</span>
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
              {#if actionError && actionScope === "import" && !showImportConfirm && !showTransferConfirm && !showAddDomain && !showDeleteDomain}<p role="alert" class="text-sm text-destructive">{actionError}</p>{/if}
            </div>
          </section>
          {#if canTransfer}
          <section class="settings-section">
            <div class="section-heading">
              <h2 class="text-sm font-semibold">
                <div class="flex items-center gap-2">
                  <RefreshCw class="size-5" />
                  Transfer space
                </div>
              </h2>
              <p class="mt-1 text-sm text-muted-foreground">
                Move this space to an organization you own. You will need to sign in again.
              </p>
            </div>
            <div class="section-content space-y-3">
              {#if organizationsLoading}
                <p role="status" class="text-sm text-muted-foreground">Loading organizations…</p>
              {:else if organizationsError}
                <p role="alert" class="text-sm text-destructive">{organizationsError}</p>
                <Button variant="outline" onclick={loadOrganizations}>Try again</Button>
              {:else if targetOrganizations.length === 0}
                <p class="text-sm text-muted-foreground">No other organizations available.</p>
              {:else}
              <div class="space-y-2">
                <label for="transfer-org" class="text-sm font-medium">Target organization</label>
                <Select.Root
                  type="single"
                  disabled={loadingTransferPreview || transfering}
                  value={transferTargetOrgSlug}
                  onValueChange={(value) => {
                    if (value) transferTargetOrgSlug = value;
                  }}
                >
                  <Select.Trigger id="transfer-org" class="w-full">
                    {organizations.find(
                      (organization) => organization.slug === transferTargetOrgSlug,
                    )?.name ?? "Select organization"}
                  </Select.Trigger>
                  <Select.Content>
                    {#each targetOrganizations as organization}
                      <Select.Item value={organization.slug}>{organization.name}</Select.Item>
                    {/each}
                  </Select.Content>
                </Select.Root>
              </div>
              <div class="rounded-md border bg-muted/30 px-3 py-3 text-sm text-muted-foreground">
                Every member and historical user must have a matching email in the target organization.
              </div>
              <Button
                onclick={prepareTransfer}
                disabled={loadingTransferPreview || transferTargetOrgSlug.length === 0}
                variant="outline"
                class="w-full sm:w-auto"
              >
                {#if loadingTransferPreview}
                  <Loader2 class="mr-2 size-4 animate-spin" />
                  Preparing transfer...
                {:else}
                  <RefreshCw class="mr-2 size-4" />
                  Review transfer plan
                {/if}
              </Button>
              {/if}
              {#if actionError && actionScope === "transfer" && !showImportConfirm && !showTransferConfirm && !showAddDomain && !showDeleteDomain}<p role="alert" class="text-sm text-destructive">{actionError}</p>{/if}
            </div>
          </section>
          {/if}
        </div>
      </Tabs.Content>

      <Tabs.Content value="comments">
        <form class="mt-4" onsubmit={(e) => { e.preventDefault(); void saveComments(); }}>
          <fieldset disabled={savingComments} class="min-w-0">
            <section class="settings-section">
              <div class="section-heading">
                <h2 class="text-sm font-semibold">Comment defaults</h2>
                <p class="mt-1 text-sm text-muted-foreground">Collections can inherit these defaults or set their own policy.</p>
              </div>
              <div class="section-content grid gap-5 sm:grid-cols-2">
                <div class="flex items-start justify-between gap-4 py-1">
                  <div>
                    <p class="text-sm font-medium">Enable comments</p>
                  </div>
                  <Switch aria-label="Enable comments" checked={commentsEnabled}  onCheckedChange={(value) => (commentsEnabled = value)} />
                </div>
                <label class="block space-y-2">
                  <span class="text-sm font-medium">Moderation</span>
                  <select class="h-9 w-full rounded-md border bg-background px-3 text-sm" bind:value={commentModerationMode}>
                    <option value="premoderated">Review before publishing</option>
                    <option value="auto_approve">Approve automatically</option>
                  </select>
                </label>
                <div class="flex items-start justify-between gap-4 py-1">
                  <div>
                    <p class="text-sm font-medium">Replies</p>
                  </div>
                  <Switch aria-label="Replies" checked={commentRepliesEnabled}  onCheckedChange={(value) => (commentRepliesEnabled = value)} />
                </div>
                <label class="block space-y-2">
                  <span class="text-sm font-medium">Maximum nesting depth</span>
                  <Input type="number" required step="1" min="1" max="8" bind:value={commentMaxNestingDepth} disabled={!commentRepliesEnabled}/>
                </label>
                <div class="space-y-2">
                  <label for="comments-close-days" class="text-sm font-medium">Close after days</label>
                  <Input id="comments-close-days" aria-describedby="comments-close-help" type="number" required step="1" min="0" bind:value={commentCloseAfterDays} />
                  <p id="comments-close-help" class="text-xs text-muted-foreground">0 keeps comments open.</p>
                </div>
                <div class="flex items-start justify-between gap-4 py-1">
                  <div>
                    <p class="text-sm font-medium">Published entries only</p>
                  </div>
                  <Switch aria-label="Published entries only" checked={commentPublishedOnly}  onCheckedChange={(value) => (commentPublishedOnly = value)} />
                </div>
              </div>
            </section>
            <section class="settings-section">
              <div class="section-heading">
                <h2 class="text-sm font-semibold">Participation</h2>
              </div>
              <div class="section-content grid gap-5 sm:grid-cols-2">
                <div class="flex items-start justify-between gap-4 py-1">
                  <div>
                    <p class="text-sm font-medium">Require login</p>
                    <p class="mt-1 text-xs text-muted-foreground">Only authenticated CMS users can comment.</p>
                  </div>
                  <Switch aria-label="Require login" checked={commentRequireLogin}  onCheckedChange={(value) => (commentRequireLogin = value)} />
                </div>
                <div class="flex items-start justify-between gap-4 py-1">
                  <div>
                    <p class="text-sm font-medium">Allow anonymous comments</p>
                  </div>
                  <Switch aria-label="Allow anonymous comments" checked={!commentRequireLogin && commentAnonymousAllowed} disabled={commentRequireLogin} onCheckedChange={(value) => (commentAnonymousAllowed = value)} />
                </div>
                <div class="flex items-start justify-between gap-4 py-1">
                  <div>
                    <p class="text-sm font-medium">Require email</p>
                  </div>
                  <Switch aria-label="Require email" checked={commentRequireLogin || commentEmailRequired} disabled={commentRequireLogin} onCheckedChange={(value) => (commentEmailRequired = value)} />
                </div>
              </div>
            </section>
            <section class="settings-section">
              <div class="section-heading">
                <h2 class="text-sm font-semibold">Spam protection</h2>
              </div>
              <div class="section-content grid gap-5 sm:grid-cols-2">
                <div class="flex items-start justify-between gap-4 py-1">
                  <div>
                    <p class="text-sm font-medium">Check for spam</p>
                    <p class="mt-1 text-xs text-muted-foreground">Detect duplicate and repeated submissions.</p>
                  </div>
                  <Switch aria-label="Check for spam" checked={commentSpamCheckEnabled}  onCheckedChange={(value) => (commentSpamCheckEnabled = value)} />
                </div>
                <label class="block space-y-2">
                  <span class="text-sm font-medium">Rate limit</span>
                  <select class="h-9 w-full rounded-md border bg-background px-3 text-sm" bind:value={commentRateLimit}>
                    <option value="relaxed">Relaxed</option>
                    <option value="standard">Standard</option>
                    <option value="strict">Strict</option>
                  </select>
                </label>
                <label class="block space-y-2">
                  <span class="text-sm font-medium">Maximum links per comment</span>
                  <Input type="number" required step="1" min="0" max="20" bind:value={commentMaxLinks} />
                </label>
              </div>
            </section>
            <section class="settings-section">
              <div class="section-heading">
                <h2 class="text-sm font-semibold">Notifications and automation</h2>
              </div>
              <div class="section-content grid gap-5 sm:grid-cols-2">
                <div class="flex items-start justify-between gap-4 py-1">
                  <div>
                    <p class="text-sm font-medium">Automation events</p>
                    <p class="mt-1 text-xs text-muted-foreground">Send comment events to flows and webhooks.</p>
                  </div>
                  <Switch aria-label="Automation events" checked={commentEmitAutomationEvents}  onCheckedChange={(value) => (commentEmitAutomationEvents = value)} />
                </div>
                <div class="flex items-start justify-between gap-4 py-1">
                  <div>
                    <p class="text-sm font-medium">Notification email</p>
                    <p class="mt-1 text-xs text-muted-foreground">Send new comments to the space reply-to or sender address.</p>
                  </div>
                  <Switch aria-label="Notification email" checked={commentNotificationEmailEnabled}  onCheckedChange={(value) => (commentNotificationEmailEnabled = value)} />
                </div>
              </div>
            </section>
            <div class="flex flex-wrap items-center justify-end gap-3 py-4">{#if actionError}<p role="alert" class="mr-auto text-sm text-destructive">{actionError}</p>{/if}{#if commentsDirty}<span class="text-xs text-muted-foreground">Unsaved changes</span>{/if}
              <Button type="submit" disabled={savingComments || !commentsDirty}>{#if savingComments}<Loader2 class="size-4 animate-spin" />{/if}{savingComments ? "Saving…" : "Save comment defaults"}</Button>
            </div>
          </fieldset>
        </form>
      </Tabs.Content>

      <!-- Email tab -->
      <Tabs.Content value="email">
        <form
          class="mt-4 space-y-0"
          onsubmit={(e) => {
            e.preventDefault();
            saveEmail();
          }}
        >
          <fieldset disabled={savingEmail} class="min-w-0">
          <section class="settings-section">
            <div class="section-heading">
              <h2 class="text-sm font-semibold">
                <div class="flex items-center gap-2">
                  <Mail class="size-5" />
                  Outgoing email
                </div>
              </h2>
              <p class="mt-1 text-sm text-muted-foreground">
                Sender and footers for this space. Email delivery is configured on the server.
              </p>
            </div>
            <div class="section-content space-y-4">

              <div class="grid gap-4 sm:grid-cols-2">
                <div class="space-y-2">
                  <label for="smtp-from-name" class="text-sm font-medium">From name</label>
                  <Input
                    id="smtp-from-name"
                    placeholder="Site name"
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
                <p class="text-xs text-muted-foreground">Appended to plain-text email bodies.</p>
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
                  Appended to HTML emails.
                </p>
              </div>
            </div>
          </section>

          <div class="flex flex-wrap items-center justify-end gap-3 py-4">
            {#if actionError}<p role="alert" class="mr-auto text-sm text-destructive">{actionError}</p>{/if}
            {#if emailDirty}<span class="text-xs text-muted-foreground">Unsaved changes</span>{/if}
            <Button type="submit" disabled={savingEmail || !emailDirty}>
              {#if savingEmail}
                <Loader2 class="mr-2 size-4 animate-spin" />
                Saving
              {:else}
                <Save class="mr-2 size-4" />
                Save email settings
              {/if}
            </Button>
          </div>
        </fieldset>
        </form>
      </Tabs.Content>
    {/if}
  </Tabs.Root>
</div>

<!-- Add domain dialog -->
<Dialog.Root bind:open={showAddDomain}>
  <Dialog.Content showCloseButton={!addingDomain} class="sm:max-w-md" onEscapeKeydown={(e) => { if (addingDomain) e.preventDefault(); }} onInteractOutside={(e) => { if (addingDomain) e.preventDefault(); }}>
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
        <Input id="domain-name" placeholder="blog.example.com" bind:value={newDomain} disabled={addingDomain} required />
      </div>
      <label class="flex items-center gap-2">
        <input type="checkbox" disabled={addingDomain} bind:checked={newDomainPrimary} class="size-4 rounded border" />
        <span class="text-sm">Set as primary domain</span>
      </label>
      {#if actionError}<p role="alert" class="text-sm text-destructive">{actionError}</p>{/if}
      <Dialog.Footer>
        <Button
          variant="outline"
          disabled={addingDomain}
          type="button"
          onclick={() => {
            showAddDomain = false;
            editingDomain = null;
            newDomain = "";
            newDomainPrimary = false;
          }}
        >
          Cancel
        </Button>
        <Button type="submit" disabled={addingDomain || !newDomain.trim()}>
          {addingDomain
            ? editingDomain
              ? "Saving..."
              : "Adding..."
            : editingDomain
              ? "Save domain"
              : "Add domain"}
        </Button>
      </Dialog.Footer>
    </form>
  </Dialog.Content>
</Dialog.Root>

<!-- Import confirmation -->
<AlertDialog.Root bind:open={showImportConfirm}>
  <AlertDialog.Content class="max-h-[85dvh] overflow-y-auto" onEscapeKeydown={(e) => { if (importing || transfering || deleteDomainPending) e.preventDefault(); }}>
    <AlertDialog.Header>
      <AlertDialog.Title>Import space</AlertDialog.Title>
      <AlertDialog.Description>
        This will create a new space from the reviewed export file. Existing spaces are not
        affected.
      </AlertDialog.Description>
    </AlertDialog.Header>
    {#if importValidation}
      <div class="space-y-4 text-sm">
        <div class="grid gap-3 sm:grid-cols-2">
          <label class="space-y-2"><span class="text-sm font-medium">Imported space name</span><Input bind:value={importName} disabled={importing} /></label>
          <div class="space-y-2">
            <label for="import-space-slug" class="text-sm font-medium">Imported space slug</label>
            <Input id="import-space-slug" aria-describedby="import-slug-help" bind:value={importSlug} disabled={importing} placeholder="my-imported-space" />
            <p id="import-slug-help" class="text-xs text-muted-foreground">Choose an unused slug. Lowercase letters, numbers, and hyphens.</p>
          </div>
        </div>
        <div class="grid gap-3 sm:grid-cols-2">
          <div class="rounded-lg border p-3">
            <p class="text-[11px] uppercase tracking-wide text-muted-foreground">Collections</p>
            <p class="mt-1 text-lg font-semibold">{importValidation.collections}</p>
          </div>
          <div class="rounded-lg border p-3">
            <p class="text-[11px] uppercase tracking-wide text-muted-foreground">Entries</p>
            <p class="mt-1 text-lg font-semibold">{importValidation.entries}</p>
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
    {#if actionError}<p role="alert" class="text-sm text-destructive">{actionError}</p>{/if}
    <AlertDialog.Footer>
      <AlertDialog.Cancel disabled={importing || transfering || deleteDomainPending}>Cancel</AlertDialog.Cancel>
      <Button onclick={handleImport} disabled={importing || !importValidation?.valid || !importName.trim() || !/^[a-z0-9]+(?:-[a-z0-9]+)*$/.test(importSlug)}>
        {importing ? "Importing..." : "Import"}
      </Button>
    </AlertDialog.Footer>
  </AlertDialog.Content>
</AlertDialog.Root>

<AlertDialog.Root bind:open={showTransferConfirm}>
  <AlertDialog.Content class="max-h-[85dvh] overflow-y-auto" onEscapeKeydown={(e) => { if (importing || transfering || deleteDomainPending) e.preventDefault(); }}>
    <AlertDialog.Header>
      <AlertDialog.Title>Transfer this space?</AlertDialog.Title>
      <AlertDialog.Description>
        This moves the space into {transferPreview?.target_organization_name ??
          "the selected organization"} and remaps every member and carried user reference by email.
      </AlertDialog.Description>
    </AlertDialog.Header>

    {#if transferPreview}
      <div class="max-h-80 space-y-3 overflow-y-auto rounded-md border px-3 py-3">
        <div class="flex items-center justify-between text-sm">
          <span class="font-medium">Transfer review</span>
          <Badge variant={transferPreview.unresolved_count === 0 ? "outline" : "destructive"}>
            {transferPreview.unresolved_count === 0
              ? "Ready"
              : `${transferPreview.unresolved_count} unresolved`}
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

    {#if actionError}<p role="alert" class="text-sm text-destructive">{actionError}</p>{/if}
    <AlertDialog.Footer>
      <AlertDialog.Cancel disabled={importing || transfering || deleteDomainPending}>Cancel</AlertDialog.Cancel>
      <Button
        onclick={confirmTransfer}
        disabled={transfering || (transferPreview?.unresolved_count ?? 1) > 0}
      >
        {transfering ? "Transferring..." : "Transfer space"}
      </Button>
    </AlertDialog.Footer>
  </AlertDialog.Content>
</AlertDialog.Root>

<AlertDialog.Root bind:open={showDeleteDomain}>
  <AlertDialog.Content class="max-h-[85dvh] overflow-y-auto" onEscapeKeydown={(e) => { if (importing || transfering || deleteDomainPending) e.preventDefault(); }}>
    <AlertDialog.Header>
      <AlertDialog.Title>Remove domain</AlertDialog.Title>
      <AlertDialog.Description>
        {#if deletingDomain}
          Remove <span class="font-medium">{deletingDomain.domain}</span> from this space?
        {/if}
      </AlertDialog.Description>
    </AlertDialog.Header>
    {#if actionError}<p role="alert" class="text-sm text-destructive">{actionError}</p>{/if}
    <AlertDialog.Footer>
      <AlertDialog.Cancel disabled={deleteDomainPending}
        onclick={() => {
          deletingDomain = null;
          showDeleteDomain = false;
        }}
      >
        Cancel
      </AlertDialog.Cancel>
      <Button onclick={deleteDomain} disabled={deleteDomainPending}>
        {deleteDomainPending ? "Removing..." : "Remove"}
      </Button>
    </AlertDialog.Footer>
  </AlertDialog.Content>
</AlertDialog.Root>

<style>
  .settings-section {
    display: grid;
    gap: 1rem;
    padding: 1.25rem 0;
    border-bottom: 1px solid var(--border);
    align-items: start;
  }
  .section-heading, .section-content { min-width: 0; }
  .section-content { width: 100%; }

  @media (min-width: 1024px) {
    .settings-section { grid-template-columns: minmax(10rem, 1fr) minmax(0, 3fr); gap: 2rem; }
    .section-content { max-width: 64rem; }
  }
</style>
