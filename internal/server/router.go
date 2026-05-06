package server

import (
	"database/sql"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"dhi/internal/analytics"
	"dhi/internal/assets"
	"dhi/internal/auth"
	"dhi/internal/automation"
	"dhi/internal/collaboration"
	"dhi/internal/communications"
	"dhi/internal/config"
	"dhi/internal/content"
	"dhi/internal/extensions"
	"dhi/internal/forms"
	adminhandler "dhi/internal/handler/admin"
	"dhi/internal/handler/api"
	"dhi/internal/handler/site"
	"dhi/internal/mail"
	"dhi/internal/permissions"
	"dhi/internal/schema"
	"dhi/internal/server/middleware"
	"dhi/internal/theme"
)

func NewRouter(cfg config.Config, logger *slog.Logger, db *sql.DB) (http.Handler, error) {
	mux := http.NewServeMux()
	authService := auth.NewService(db, cfg.Auth, cfg.App.Environment, cfg.App.SecretKey)
	mailService := mail.NewService(cfg.Email, logger)
	authHandler := api.NewAuthHandler(authService, mailService)
	extensionsService, err := extensions.NewService(db, cfg.Extensions.LocalDir)
	if err != nil {
		return nil, err
	}
	schema.SetDefaultExtensionProvider(extensionsService)
	assetService := assets.NewService(db, cfg.Assets)
	permissionsService := permissions.NewService(db)
	automationService := automation.NewService(db, mailService, extensionsService)
	extensionsHandler := api.NewExtensionsHandler(authService, automationService, extensionsService, permissionsService)
	assetsHandler := api.NewAssetsHandler(authService, assetService, automationService, permissionsService, cfg.Assets)
	schemaService := schema.NewService(db, extensionsService)
	collaborationService := collaboration.NewService(db, cfg.Database.URL, automationService)
	schemaHandler := api.NewSchemaHandler(authService, automationService, schemaService, permissionsService)
	contentService := content.NewService(db, assetService, permissionsService, collaborationService, extensionsService)
	contentHandler := api.NewContentHandler(authService, contentService, automationService, collaborationService, permissionsService)
	collaborationHandler := api.NewCollaborationHandler(authService, collaborationService, schemaService, contentService, permissionsService)
	launchReadinessHandler := api.NewLaunchReadinessHandler(authService, contentService, collaborationService, permissionsService, schemaService, extensionsService)
	formsService := forms.NewService(db, schemaService, contentService, mailService)
	formsHandler := api.NewFormsHandler(authService, formsService, permissionsService)
	commandSearchHandler := api.NewCommandSearchHandler(db, authService, contentService, permissionsService)
	analyticsService := analytics.NewService(db, cfg.App.SecretKey)
	analyticsHandler := api.NewAnalyticsHandler(authService, analyticsService, permissionsService)
	communicationsService := communications.NewService(db, automationService, contentService, mailService)
	communicationsHandler := api.NewCommunicationsHandler(authService, automationService, communicationsService, permissionsService)
	automationHandler := api.NewAutomationHandler(authService, automationService, permissionsService)
	permissionsHandler := api.NewPermissionsHandler(authService, automationService, permissionsService)
	themeService, err := theme.NewService()
	if err != nil {
		return nil, err
	}
	publicHandler := site.NewPublicHandler(schemaService, contentService, communicationsService, formsService, themeService, analyticsService)
	homeHandler := site.Home(cfg)
	authRateLimited := func(handler http.HandlerFunc) http.Handler {
		return middleware.RateLimit(cfg.Auth.RateLimitRequests, cfg.Auth.RateLimitWindow)(handler)
	}
	publicWriteRateLimited := func(limit int, window time.Duration, handler http.HandlerFunc) http.Handler {
		return middleware.RateLimit(limit, window)(handler)
	}

	mux.HandleFunc("GET /health", api.Health)
	mux.HandleFunc("GET /api/v1/runtime", api.Runtime)
	mux.HandleFunc("GET /uploads/{space}/{asset}/{filename}", site.AssetFile(assetService))
	mux.HandleFunc("GET /api/v1/auth/setup-status", authHandler.SetupStatus)
	mux.HandleFunc("GET /api/v1/auth/organizations", authHandler.ListOrganizations)
	mux.HandleFunc("PATCH /api/v1/auth/organization", authHandler.UpdateOrganization)
	mux.HandleFunc("POST /api/v1/auth/organization/duplicate", authHandler.DuplicateOrganization)
	mux.HandleFunc("POST /api/v1/auth/organizations", authHandler.CreateOrganization)
	mux.HandleFunc("GET /api/v1/auth/organization-templates", authHandler.ListOrganizationTemplates)
	mux.HandleFunc("POST /api/v1/auth/organization-templates", authHandler.CreateOrganizationTemplate)
	mux.HandleFunc("POST /api/v1/auth/organization-templates/{template}/organizations", authHandler.CreateOrganizationFromTemplate)
	mux.Handle("POST /api/v1/auth/setup", authRateLimited(authHandler.Setup))
	mux.Handle("POST /api/v1/auth/login", authRateLimited(authHandler.Login))
	mux.Handle("POST /api/v1/auth/logout", authRateLimited(authHandler.Logout))
	mux.HandleFunc("GET /api/v1/auth/me", authHandler.Me)
	mux.HandleFunc("GET /api/v1/auth/mfa", authHandler.MFAStatus)
	mux.Handle("POST /api/v1/auth/mfa/setup", authRateLimited(authHandler.BeginMFASetup))
	mux.HandleFunc("GET /api/v1/auth/mfa/setup/qr", authHandler.MFASetupQRCode)
	mux.Handle("POST /api/v1/auth/mfa/enable", authRateLimited(authHandler.EnableMFA))
	mux.Handle("POST /api/v1/auth/mfa/disable", authRateLimited(authHandler.DisableMFA))
	mux.Handle("POST /api/v1/auth/mfa/verify", authRateLimited(authHandler.VerifyMFA))
	mux.HandleFunc("GET /api/v1/auth/oauth/enabled", authHandler.ListEnabledOAuthProviders)
	mux.HandleFunc("GET /api/v1/auth/providers", authHandler.ListOAuthProviders)
	mux.Handle("PUT /api/v1/auth/providers/{provider}", authRateLimited(authHandler.UpdateOAuthProvider))
	mux.Handle("GET /api/v1/auth/oauth/{provider}/start", authRateLimited(authHandler.StartOAuth))
	mux.Handle("GET /api/v1/auth/oauth/{provider}/callback", authRateLimited(authHandler.OAuthCallback))
	mux.HandleFunc("GET /api/v1/auth/linked-accounts", authHandler.ListLinkedOAuthAccounts)
	mux.HandleFunc("DELETE /api/v1/auth/linked-accounts/{provider}", authHandler.UnlinkOAuthAccount)
	mux.HandleFunc("GET /api/v1/auth/policy", authHandler.GetSecurityPolicy)
	mux.Handle("PUT /api/v1/auth/policy", authRateLimited(authHandler.UpdateSecurityPolicy))
	mux.HandleFunc("GET /api/v1/auth/sessions", authHandler.ListSessions)
	mux.HandleFunc("DELETE /api/v1/auth/sessions/{session}", authHandler.RevokeSession)
	mux.HandleFunc("POST /api/v1/auth/sessions/revoke-others", authHandler.RevokeOtherSessions)
	mux.HandleFunc("PATCH /api/v1/auth/profile", authHandler.UpdateProfile)
	mux.Handle("POST /api/v1/auth/forgot-password", authRateLimited(authHandler.ForgotPassword))
	mux.Handle("POST /api/v1/auth/reset-password", authRateLimited(authHandler.ResetPassword))
	mux.Handle("POST /api/v1/auth/request-email-verification", authRateLimited(authHandler.RequestEmailVerification))
	mux.Handle("POST /api/v1/auth/verify-email", authRateLimited(authHandler.VerifyEmail))
	mux.Handle("POST /api/v1/auth/magic-link", authRateLimited(authHandler.RequestMagicLink))
	mux.Handle("GET /api/v1/auth/magic-link/verify", authRateLimited(authHandler.VerifyMagicLink))
	mux.HandleFunc("GET /api/v1/spaces", schemaHandler.ListSpaces)
	mux.HandleFunc("GET /api/v1/templates", schemaHandler.ListTemplates)
	mux.HandleFunc("POST /api/v1/import/space", schemaHandler.ImportSpace)
	mux.HandleFunc("POST /api/v1/import/space/validate", schemaHandler.ValidateImportSpace)
	mux.HandleFunc("POST /api/v1/spaces", schemaHandler.CreateSpace)
	mux.HandleFunc("POST /api/v1/spaces/{space}/duplicate", schemaHandler.DuplicateSpace)
	mux.HandleFunc("POST /api/v1/spaces/{space}/transfer/preflight", schemaHandler.TransferSpacePreflight)
	mux.HandleFunc("POST /api/v1/spaces/{space}/transfer", schemaHandler.TransferSpace)
	mux.HandleFunc("GET /api/v1/spaces/{space}", schemaHandler.GetSpace)
	mux.HandleFunc("PATCH /api/v1/spaces/{space}/site", schemaHandler.UpdateSite)
	mux.HandleFunc("GET /api/v1/spaces/{space}/domains", schemaHandler.ListDomains)
	mux.HandleFunc("POST /api/v1/spaces/{space}/domains", schemaHandler.CreateDomain)
	mux.HandleFunc("PUT /api/v1/spaces/{space}/domains/{domain}", schemaHandler.UpdateDomain)
	mux.HandleFunc("DELETE /api/v1/spaces/{space}/domains/{domain}", schemaHandler.DeleteDomain)
	mux.HandleFunc("POST /api/v1/spaces/{space}/domains/{domain}/verify", schemaHandler.VerifyDomain)
	mux.HandleFunc("POST /api/v1/spaces/{space}/domains/{domain}/health", schemaHandler.RefreshDomainHealth)
	mux.HandleFunc("GET /api/v1/spaces/{space}/export", schemaHandler.ExportSpace)
	mux.HandleFunc("GET /api/v1/spaces/{space}/collections", schemaHandler.ListCollections)
	mux.HandleFunc("POST /api/v1/spaces/{space}/collections", schemaHandler.CreateCollection)
	mux.HandleFunc("GET /api/v1/spaces/{space}/collections/{collection}", schemaHandler.GetCollection)
	mux.HandleFunc("PUT /api/v1/spaces/{space}/collections/{collection}", schemaHandler.UpdateCollection)
	mux.HandleFunc("PUT /api/v1/spaces/{space}/collections/{collection}/list-view", schemaHandler.UpdateCollectionListView)
	mux.HandleFunc("GET /api/v1/spaces/{space}/collections/{collection}/view-preference", schemaHandler.GetCollectionViewPreference)
	mux.HandleFunc("PUT /api/v1/spaces/{space}/collections/{collection}/view-preference", schemaHandler.UpdateCollectionViewPreference)
	mux.HandleFunc("DELETE /api/v1/spaces/{space}/collections/{collection}/view-preference", schemaHandler.DeleteCollectionViewPreference)
	mux.HandleFunc("DELETE /api/v1/spaces/{space}/collections/{collection}", schemaHandler.DeleteCollection)
	mux.HandleFunc("GET /api/v1/spaces/{space}/roles", permissionsHandler.ListRoles)
	mux.HandleFunc("POST /api/v1/spaces/{space}/roles", permissionsHandler.CreateRole)
	mux.HandleFunc("PUT /api/v1/spaces/{space}/roles/{role}", permissionsHandler.UpdateRole)
	mux.HandleFunc("PUT /api/v1/spaces/{space}/roles/{role}/scopes", permissionsHandler.UpdateRoleScopes)
	mux.HandleFunc("DELETE /api/v1/spaces/{space}/roles/{role}", permissionsHandler.DeleteRole)
	mux.HandleFunc("GET /api/v1/spaces/{space}/members", permissionsHandler.ListMembers)
	mux.HandleFunc("GET /api/v1/spaces/{space}/mfa-policy", permissionsHandler.GetMFAPolicy)
	mux.HandleFunc("POST /api/v1/spaces/{space}/members", permissionsHandler.AddMember)
	mux.HandleFunc("PUT /api/v1/spaces/{space}/mfa-policy", permissionsHandler.UpdateMFAPolicy)
	mux.HandleFunc("PATCH /api/v1/spaces/{space}/members/{member}", permissionsHandler.UpdateMemberRole)
	mux.HandleFunc("PATCH /api/v1/spaces/{space}/members/{member}/mfa-override", permissionsHandler.UpdateMemberMFAOverride)
	mux.HandleFunc("DELETE /api/v1/spaces/{space}/members/{member}", permissionsHandler.RemoveMember)
	mux.HandleFunc("GET /api/v1/spaces/{space}/api-keys", permissionsHandler.ListAPIKeys)
	mux.HandleFunc("POST /api/v1/spaces/{space}/api-keys", permissionsHandler.CreateAPIKey)
	mux.HandleFunc("DELETE /api/v1/spaces/{space}/api-keys/{key}", permissionsHandler.RevokeAPIKey)
	mux.HandleFunc("GET /api/v1/spaces/{space}/assets", assetsHandler.List)
	mux.HandleFunc("POST /api/v1/spaces/{space}/assets", assetsHandler.Create)
	mux.HandleFunc("GET /api/v1/spaces/{space}/assets/{asset}", assetsHandler.Get)
	mux.HandleFunc("PATCH /api/v1/spaces/{space}/assets/{asset}", assetsHandler.Update)
	mux.HandleFunc("DELETE /api/v1/spaces/{space}/assets/{asset}", assetsHandler.Delete)
	mux.HandleFunc("GET /api/v1/spaces/{space}/analytics", analyticsHandler.Overview)
	mux.HandleFunc("GET /api/v1/spaces/{space}/extensions", extensionsHandler.List)
	mux.HandleFunc("POST /api/v1/spaces/{space}/extensions/{extension}/install", extensionsHandler.Install)
	mux.HandleFunc("PUT /api/v1/spaces/{space}/extensions/{extension}", extensionsHandler.Update)
	mux.HandleFunc("DELETE /api/v1/spaces/{space}/extensions/{extension}", extensionsHandler.Delete)
	mux.HandleFunc("GET /api/v1/spaces/{space}/collaboration", collaborationHandler.Snapshot)
	mux.HandleFunc("GET /api/v1/spaces/{space}/launch-readiness", launchReadinessHandler.Summary)
	mux.HandleFunc("GET /api/v1/spaces/{space}/collaboration/settings", collaborationHandler.GetSettings)
	mux.HandleFunc("PUT /api/v1/spaces/{space}/collaboration/settings", collaborationHandler.UpdateSettings)
	mux.HandleFunc("GET /api/v1/spaces/{space}/realtime", collaborationHandler.Realtime)
	mux.HandleFunc("GET /api/v1/spaces/{space}/collaboration/document-realtime/{collection}/{entry}/{field}", collaborationHandler.DocumentRealtime)
	mux.HandleFunc("GET /api/v1/spaces/{space}/collaboration/entries/{collection}/{entry}/lease", collaborationHandler.GetLease)
	mux.HandleFunc("POST /api/v1/spaces/{space}/collaboration/entries/{collection}/{entry}/lease", collaborationHandler.AcquireLease)
	mux.HandleFunc("POST /api/v1/spaces/{space}/collaboration/entries/{collection}/{entry}/lease/renew", collaborationHandler.RenewLease)
	mux.HandleFunc("DELETE /api/v1/spaces/{space}/collaboration/entries/{collection}/{entry}/lease", collaborationHandler.ReleaseLease)
	mux.HandleFunc("GET /api/v1/spaces/{space}/collaboration/document-sessions/{collection}/{entry}/{field}", collaborationHandler.GetDocumentSession)
	mux.HandleFunc("PUT /api/v1/spaces/{space}/collaboration/document-sessions/{collection}/{entry}/{field}", collaborationHandler.PutDocumentSession)
	mux.HandleFunc("GET /api/v1/spaces/{space}/forms", formsHandler.ListDefinitions)
	mux.HandleFunc("POST /api/v1/spaces/{space}/forms", formsHandler.CreateForm)
	mux.HandleFunc("PUT /api/v1/spaces/{space}/forms/{collection}", formsHandler.UpdateConfig)
	mux.HandleFunc("PUT /api/v1/spaces/{space}/forms/{collection}/schema", formsHandler.UpdateSchema)
	mux.HandleFunc("GET /api/v1/spaces/{space}/form-submissions", formsHandler.ListSubmissions)
	mux.HandleFunc("PATCH /api/v1/spaces/{space}/form-submissions/{entry}", formsHandler.UpdateSubmissionStatus)
	mux.HandleFunc("DELETE /api/v1/spaces/{space}/form-submissions/{entry}", formsHandler.DeleteSubmission)
	mux.HandleFunc("GET /api/v1/spaces/{space}/command-search", commandSearchHandler.Search)
	mux.HandleFunc("GET /api/v1/spaces/{space}/search", contentHandler.SearchEntries)
	mux.HandleFunc("GET /api/v1/spaces/{space}/content/{collection}", contentHandler.ListEntries)
	mux.HandleFunc("POST /api/v1/spaces/{space}/content/{collection}", contentHandler.CreateEntry)
	mux.HandleFunc("GET /api/v1/spaces/{space}/content/{collection}/proposals", contentHandler.ListCollectionProposals)
	mux.HandleFunc("POST /api/v1/spaces/{space}/content/{collection}/proposals", contentHandler.CreateEntryProposal)
	mux.HandleFunc("GET /api/v1/spaces/{space}/content/{collection}/proposals/by-id/{proposal}", contentHandler.GetEntryProposal)
	mux.HandleFunc("PATCH /api/v1/spaces/{space}/content/{collection}/proposals/by-id/{proposal}", contentHandler.UpdateEntryProposal)
	mux.HandleFunc("GET /api/v1/spaces/{space}/content/{collection}/proposals/by-id/{proposal}/diff", contentHandler.DiffEntryProposal)
	mux.HandleFunc("GET /api/v1/spaces/{space}/content/{collection}/proposals/by-id/{proposal}/events", contentHandler.ListEntryProposalEvents)
	mux.HandleFunc("POST /api/v1/spaces/{space}/content/{collection}/proposals/by-id/{proposal}/submit", contentHandler.SubmitEntryProposal)
	mux.HandleFunc("POST /api/v1/spaces/{space}/content/{collection}/proposals/by-id/{proposal}/merge", contentHandler.MergeEntryProposal)
	mux.HandleFunc("POST /api/v1/spaces/{space}/content/{collection}/proposals/by-id/{proposal}/reject", contentHandler.RejectEntryProposal)
	mux.HandleFunc("POST /api/v1/spaces/{space}/content/{collection}/proposals/by-id/{proposal}/reopen", contentHandler.ReopenEntryProposal)
	mux.HandleFunc("GET /api/v1/spaces/{space}/content/{collection}/{entry}", contentHandler.GetEntry)
	mux.HandleFunc("PUT /api/v1/spaces/{space}/content/{collection}/{entry}", contentHandler.PutEntry)
	mux.HandleFunc("PATCH /api/v1/spaces/{space}/content/{collection}/{entry}", contentHandler.PatchEntry)
	mux.HandleFunc("DELETE /api/v1/spaces/{space}/content/{collection}/{entry}", contentHandler.DeleteEntry)
	mux.HandleFunc("GET /api/v1/spaces/{space}/content/{collection}/{entry}/proposals", contentHandler.ListEntryProposals)
	mux.HandleFunc("POST /api/v1/spaces/{space}/content/{collection}/{entry}/proposals", contentHandler.CreateEntryProposal)
	mux.HandleFunc("GET /api/v1/spaces/{space}/content/{collection}/{entry}/proposals/{proposal}", contentHandler.GetEntryProposal)
	mux.HandleFunc("PATCH /api/v1/spaces/{space}/content/{collection}/{entry}/proposals/{proposal}", contentHandler.UpdateEntryProposal)
	mux.HandleFunc("GET /api/v1/spaces/{space}/content/{collection}/{entry}/proposals/{proposal}/diff", contentHandler.DiffEntryProposal)
	mux.HandleFunc("GET /api/v1/spaces/{space}/content/{collection}/{entry}/proposals/{proposal}/events", contentHandler.ListEntryProposalEvents)
	mux.HandleFunc("POST /api/v1/spaces/{space}/content/{collection}/{entry}/proposals/{proposal}/submit", contentHandler.SubmitEntryProposal)
	mux.HandleFunc("POST /api/v1/spaces/{space}/content/{collection}/{entry}/proposals/{proposal}/rebase", contentHandler.RebaseEntryProposal)
	mux.HandleFunc("POST /api/v1/spaces/{space}/content/{collection}/{entry}/proposals/{proposal}/conflicts/resolve", contentHandler.ResolveEntryProposalConflicts)
	mux.HandleFunc("POST /api/v1/spaces/{space}/content/{collection}/{entry}/proposals/{proposal}/merge", contentHandler.MergeEntryProposal)
	mux.HandleFunc("POST /api/v1/spaces/{space}/content/{collection}/{entry}/proposals/{proposal}/reject", contentHandler.RejectEntryProposal)
	mux.HandleFunc("POST /api/v1/spaces/{space}/content/{collection}/{entry}/proposals/{proposal}/reopen", contentHandler.ReopenEntryProposal)
	mux.HandleFunc("GET /api/v1/spaces/{space}/content/{collection}/{entry}/translations", contentHandler.ListTranslations)
	mux.HandleFunc("POST /api/v1/spaces/{space}/content/{collection}/translations", contentHandler.CreateTranslation)
	mux.HandleFunc("GET /api/v1/spaces/{space}/content/{collection}/{entry}/versions", contentHandler.ListEntryVersions)
	mux.HandleFunc("GET /api/v1/spaces/{space}/content/{collection}/{entry}/versions/live", contentHandler.GetLiveEntryVersion)
	mux.HandleFunc("GET /api/v1/spaces/{space}/content/{collection}/{entry}/versions/{version}", contentHandler.GetEntryVersion)
	mux.HandleFunc("GET /api/v1/spaces/{space}/content/{collection}/{entry}/versions/{left}/diff/{right}", contentHandler.DiffEntryVersions)
	mux.HandleFunc("POST /api/v1/spaces/{space}/content/{collection}/{entry}/versions/{version}/restore", contentHandler.RestoreEntryVersion)
	mux.HandleFunc("POST /api/v1/spaces/{space}/content/{collection}/{entry}/schedule", contentHandler.ScheduleEntry)
	mux.HandleFunc("GET /api/v1/spaces/{space}/comments/{collection}/{entry}", communicationsHandler.ListComments)
	mux.HandleFunc("GET /api/v1/spaces/{space}/comments", communicationsHandler.ListModerationComments)
	mux.HandleFunc("PATCH /api/v1/spaces/{space}/comments/{comment}", communicationsHandler.ModerateComment)
	mux.HandleFunc("GET /api/v1/spaces/{space}/newsletter/issues", communicationsHandler.ListIssues)
	mux.HandleFunc("POST /api/v1/spaces/{space}/newsletter/issues", communicationsHandler.SendNewsletter)
	mux.HandleFunc("GET /api/v1/spaces/{space}/newsletter/issues/{issue}/deliveries", communicationsHandler.ListIssueDeliveries)
	mux.HandleFunc("GET /api/v1/public/spaces/{space}/comments/{collection}/{entry}", communicationsHandler.PublicListComments)
	mux.Handle("POST /api/v1/public/spaces/{space}/comments/{collection}/{entry}", publicWriteRateLimited(10, time.Minute, communicationsHandler.PublicCreateComment))
	mux.Handle("POST /api/v1/public/spaces/{space}/newsletter/subscribe", publicWriteRateLimited(5, time.Minute, communicationsHandler.PublicSubscribe))
	mux.HandleFunc("GET /api/v1/public/spaces/{space}/newsletter/unsubscribe", communicationsHandler.PublicUnsubscribe)
	mux.HandleFunc("GET /api/v1/public/spaces/{space}/forms/{collection}", formsHandler.PublicForm)
	mux.Handle("POST /api/v1/public/spaces/{space}/forms/{collection}/submit", publicWriteRateLimited(10, time.Minute, formsHandler.PublicSubmit))
	mux.HandleFunc("GET /api/v1/spaces/{space}/webhooks", automationHandler.ListWebhooks)
	mux.HandleFunc("GET /api/v1/spaces/{space}/automation/catalog", automationHandler.Catalog)
	mux.HandleFunc("POST /api/v1/spaces/{space}/webhooks", automationHandler.CreateWebhook)
	mux.HandleFunc("PUT /api/v1/spaces/{space}/webhooks/{webhook}", automationHandler.UpdateWebhook)
	mux.HandleFunc("DELETE /api/v1/spaces/{space}/webhooks/{webhook}", automationHandler.DeleteWebhook)
	mux.HandleFunc("GET /api/v1/spaces/{space}/webhooks/{webhook}/logs", automationHandler.ListWebhookLogs)
	mux.HandleFunc("POST /api/v1/spaces/{space}/webhooks/{webhook}/test", automationHandler.TestWebhook)
	mux.HandleFunc("GET /api/v1/spaces/{space}/flows", automationHandler.ListFlows)
	mux.HandleFunc("POST /api/v1/spaces/{space}/flows", automationHandler.CreateFlow)
	mux.HandleFunc("GET /api/v1/spaces/{space}/flows/{flow}/runs", automationHandler.ListFlowRuns)
	mux.HandleFunc("GET /api/v1/spaces/{space}/audit-logs", automationHandler.ListAuditLogs)

	admin, err := adminhandler.New()
	if err != nil {
		return nil, err
	}
	mux.Handle("GET /admin/", http.StripPrefix("/admin", admin))
	mux.Handle("GET /admin", http.RedirectHandler("/admin/", http.StatusPermanentRedirect))

	root := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			homeHandler(w, r)
			return
		}
		if isReservedPath(r.URL.Path) {
			mux.ServeHTTP(w, r)
			return
		}
		if publicHandler.TryServe(w, r) {
			return
		}
		http.NotFound(w, r)
	})

	return middleware.Chain(
		root,
		middleware.RequestID,
		middleware.Recover(logger),
		middleware.Logger(logger),
		middleware.CORS,
		middleware.Negotiate,
	), nil
}

func isReservedPath(path string) bool {
	switch {
	case path == "/":
		return true
	case path == "/health":
		return true
	case strings.HasPrefix(path, "/admin"):
		return true
	case strings.HasPrefix(path, "/api/"):
		return true
	case strings.HasPrefix(path, "/uploads/"):
		return true
	default:
		return false
	}
}
