package server

import (
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"dhi/internal/analytics"
	"dhi/internal/assets"
	"dhi/internal/auth"
	"dhi/internal/automation"
	"dhi/internal/blogsamples"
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
	"dhi/internal/staticexport"
	"dhi/internal/theme"
)

func NewRouter(cfg config.Config, logger *slog.Logger, db *sql.DB) (http.Handler, error) {
	cfg = config.ForRuntime(cfg)
	if cfg.Auth.SharedAdminURL != "" {
		if _, err := auth.ParseAdminURL(cfg.Auth.SharedAdminURL); err != nil {
			return nil, err
		}
	}
	if cfg.Auth.SharedAdminURL != "" && db != nil {
		shared, _ := auth.ParseAdminURL(cfg.Auth.SharedAdminURL)
		var conflict bool
		if err := db.QueryRow(`SELECT EXISTS(SELECT 1 FROM organizations WHERE admin_host=$1) OR EXISTS(SELECT 1 FROM domains WHERE lower(domain)=$2)`, shared.Host, shared.Hostname()).Scan(&conflict); err != nil {
			return nil, err
		}
		if conflict {
			return nil, errors.New("shared CMS hostname is already assigned to an organization CMS or website")
		}
	}
	mux := newDeveloperMux()
	var resetSchedule demoResetSchedule
	if cfg.Demo.Enabled {
		var err error
		resetSchedule, err = newDemoResetSchedule(cfg.Demo)
		if err != nil {
			return nil, err
		}
		mux.demo = newDemoPolicy(db, resetSchedule)
	}
	authService := auth.NewService(db, cfg.Auth, cfg.App.Environment, cfg.App.SecretKey)
	if mux.demo != nil {
		mux.demo.auth = authService
	}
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
	if cfg.Demo.Enabled {
		automationService.DisableExecution()
	}
	extensionsHandler := api.NewExtensionsHandler(authService, automationService, extensionsService, permissionsService)
	assetsHandler := api.NewAssetsHandler(authService, assetService, automationService, permissionsService, cfg.Assets)
	schemaService := schema.NewService(db, extensionsService)
	schemaHandler := api.NewSchemaHandler(authService, automationService, schemaService, permissionsService)
	contentService := content.NewService(db, assetService, permissionsService, extensionsService)
	contentHandler := api.NewContentHandler(authService, contentService, automationService, permissionsService)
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
	staticService, err := staticexport.NewService(db, &site.StaticExporter{Public: publicHandler, Assets: assetService}, cfg.App.SecretKey)
	if err != nil {
		return nil, err
	}
	staticHandler := api.NewStaticExportHandler(authService, permissionsService, staticService)
	homeHandler := site.Home(cfg)
	authRateLimited := func(handler http.HandlerFunc) http.Handler {
		return middleware.RateLimit(cfg.Auth.RateLimitRequests, cfg.Auth.RateLimitWindow)(handler)
	}
	publicWriteRateLimited := func(limit int, window time.Duration, handler http.HandlerFunc) http.Handler {
		return middleware.RateLimit(limit, window)(handler)
	}

	mux.HandleFunc("GET /api/v1/demo", demoStatus(cfg.Demo.Enabled, resetSchedule))
	if cfg.Demo.Enabled {
		mux.Handle("POST /api/v1/auth/demo", authRateLimited(demoLogin(authHandler)))
	}
	mux.HandleFunc("GET /health", api.Health)
	mux.HandleFunc("GET /api/v1/runtime", api.Runtime)
	mux.HandleFunc("GET /uploads/{space}/{asset}/{filename}", site.AssetFile(assetService))
	mux.HandleFunc("GET /uploads/{asset}", site.AssetReference(authService, assetService))
	mux.HandleFunc("GET /api/v1/auth/setup-status", authHandler.SetupStatus)
	mux.HandleFunc("GET /api/v1/auth/organizations", authHandler.ListOrganizations)
	mux.HandleFunc("GET /api/v1/auth/organizations/search", authHandler.SearchOrganizations)
	mux.HandleFunc("GET /api/v1/auth/organizations/resolve", authHandler.LoginOrganization)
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
	mux.Handle("GET /api/v1/auth/reset-password/details", authRateLimited(authHandler.PasswordResetDetails))
	mux.HandleFunc("GET /api/v1/auth/accounts", authHandler.Accounts)
	mux.Handle("POST /api/v1/auth/accounts/switch", authRateLimited(authHandler.SwitchAccount))
	mux.Handle("POST /api/v1/auth/logout-all", authRateLimited(authHandler.LogoutAll))
	mux.HandleFunc("GET /api/v1/auth/admin-address", authHandler.AdminAddress)
	mux.HandleFunc("PUT /api/v1/auth/admin-address", authHandler.AdminAddress)
	mux.Handle("POST /api/v1/auth/admin-address/verify", authRateLimited(authHandler.AdminAddress))
	mux.HandleFunc("DELETE /api/v1/auth/admin-address", authHandler.AdminAddress)
	mux.HandleFunc("GET /api/v1/auth/invitations", authHandler.Invitations)
	mux.Handle("POST /api/v1/auth/invitations/{user}/send", authRateLimited(authHandler.SendInvitation))
	mux.HandleFunc("DELETE /api/v1/auth/invitations/{user}", authHandler.RevokeInvitation)
	mux.Handle("GET /api/v1/auth/invitation", authRateLimited(authHandler.InvitationDetails))
	mux.Handle("POST /api/v1/auth/invitation/accept", authRateLimited(authHandler.AcceptInvitation))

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
	mux.HandleFunc("POST /api/v1/spaces/{space}/blog/upgrade", schemaHandler.UpgradeBlog)
	mux.HandleFunc("POST /api/v1/spaces/{space}/blog/samples", schemaHandler.AddBlogSamples(blogsamples.NewService(db, schemaService, contentService, assetService)))
	mux.HandleFunc("GET /api/v1/spaces/{space}/appearance", schemaHandler.AppearanceManifest)
	mux.HandleFunc("POST /api/v1/spaces/{space}/appearance/preview", schemaHandler.AppearancePreview(publicHandler.PreviewAppearance))
	mux.HandleFunc("GET /api/v1/spaces/{space}/domains", schemaHandler.ListDomains)
	mux.HandleFunc("POST /api/v1/spaces/{space}/domains", schemaHandler.CreateDomain)
	mux.HandleFunc("PUT /api/v1/spaces/{space}/domains/{domain}", schemaHandler.UpdateDomain)
	mux.HandleFunc("DELETE /api/v1/spaces/{space}/domains/{domain}", schemaHandler.DeleteDomain)
	mux.HandleFunc("POST /api/v1/spaces/{space}/domains/{domain}/verify", schemaHandler.VerifyDomain)
	mux.HandleFunc("POST /api/v1/spaces/{space}/domains/{domain}/health", schemaHandler.RefreshDomainHealth)
	mux.HandleFunc("GET /api/v1/spaces/{space}/export", schemaHandler.ExportSpace)
	mux.HandleFunc("GET /api/v1/spaces/{space}/static-export/routes", staticHandler.Routes)
	mux.HandleFunc("GET /api/v1/spaces/{space}/static-export/builds", staticHandler.Builds)
	mux.HandleFunc("POST /api/v1/spaces/{space}/static-export/builds", staticHandler.CreateBuild)
	mux.HandleFunc("GET /api/v1/spaces/{space}/static-export/builds/{build}/download", staticHandler.Download)
	mux.HandleFunc("DELETE /api/v1/spaces/{space}/static-export/builds/{build}", staticHandler.DeleteBuild)
	mux.HandleFunc("GET /api/v1/spaces/{space}/static-export/targets", staticHandler.Targets)
	mux.HandleFunc("POST /api/v1/spaces/{space}/static-export/targets", staticHandler.SaveTarget)
	mux.HandleFunc("PUT /api/v1/spaces/{space}/static-export/targets/{target}", staticHandler.SaveTarget)
	mux.HandleFunc("DELETE /api/v1/spaces/{space}/static-export/targets/{target}", staticHandler.DeleteTarget)
	mux.HandleFunc("POST /api/v1/spaces/{space}/static-export/targets/{target}/deploy", staticHandler.Deploy)
	mux.HandleFunc("GET /api/v1/spaces/{space}/static-export/deployments", staticHandler.Deployments)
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
	mux.HandleFunc("GET /api/v1/spaces/{space}/assets/folders", assetsHandler.ListFolders)
	mux.HandleFunc("POST /api/v1/spaces/{space}/assets/folders", assetsHandler.CreateFolder)
	mux.HandleFunc("PATCH /api/v1/spaces/{space}/assets/folders/{folder}", assetsHandler.UpdateFolder)
	mux.HandleFunc("DELETE /api/v1/spaces/{space}/assets/folders/{folder}", assetsHandler.DeleteFolder)
	mux.HandleFunc("POST /api/v1/spaces/{space}/assets/move", assetsHandler.MoveAssets)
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
	mux.HandleFunc("GET /api/v1/spaces/{space}/content/{collection}/{entry}", contentHandler.GetEntry)
	mux.HandleFunc("PUT /api/v1/spaces/{space}/content/{collection}/{entry}", contentHandler.PutEntry)
	mux.HandleFunc("PATCH /api/v1/spaces/{space}/content/{collection}/{entry}", contentHandler.PatchEntry)
	mux.HandleFunc("DELETE /api/v1/spaces/{space}/content/{collection}/{entry}", contentHandler.DeleteEntry)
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
	mux.HandleFunc("POST /api/v1/spaces/{space}/comments/moderate", communicationsHandler.BulkModerateComments)
	mux.HandleFunc("PATCH /api/v1/spaces/{space}/comments/{comment}", communicationsHandler.ModerateComment)
	mux.HandleFunc("GET /api/v1/spaces/{space}/subscribers", communicationsHandler.ListSubscribers)
	mux.HandleFunc("POST /api/v1/spaces/{space}/subscribers/import", communicationsHandler.ImportSubscribers)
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
	mux.HandleFunc("PUT /api/v1/spaces/{space}/flows/{flow}", automationHandler.UpdateFlow)
	mux.HandleFunc("DELETE /api/v1/spaces/{space}/flows/{flow}", automationHandler.DeleteFlow)
	mux.HandleFunc("GET /api/v1/spaces/{space}/flows/{flow}/runs", automationHandler.ListFlowRuns)
	mux.HandleFunc("GET /api/v1/spaces/{space}/audit-logs", automationHandler.ListAuditLogs)

	if err := mux.mountDeveloperTools(authService, permissionsService); err != nil {
		return nil, err
	}

	admin, err := adminhandler.New()
	if err != nil {
		return nil, err
	}

	root := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		address := auth.AddressFromContext(r.Context())
		cmsPath := address.BasePath
		isCMS := !address.Disabled && (cmsPath == "" || r.URL.Path == cmsPath || strings.HasPrefix(r.URL.Path, cmsPath+"/"))
		if isCMS && !strings.HasPrefix(r.URL.Path, "/api/") && !strings.HasPrefix(r.URL.Path, "/uploads/") && r.URL.Path != "/health" {
			if r.Method != "GET" && r.Method != "HEAD" {
				w.WriteHeader(http.StatusMethodNotAllowed)
				return
			}
			if r.URL.Path == cmsPath {
				http.Redirect(w, r, cmsPath+"/", http.StatusPermanentRedirect)
				return
			}
			admin.ServeHTTP(w, r)
			return
		}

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

	var guarded http.Handler = authService.AddressMiddleware(root)
	if cfg.Demo.Enabled {
		guarded = authService.AddressMiddleware(demoPublicWrites(root))
	}
	return middleware.Chain(
		guarded,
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
