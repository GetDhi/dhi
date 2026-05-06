package seed

import (
	"context"
	"crypto/sha1"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"dhi/internal/auth"
	"dhi/internal/document"
	"dhi/internal/extensionspec"
	"dhi/internal/permissions"
	"dhi/internal/schema"
)

type Service struct {
	db             *sql.DB
	assetsLocalDir string
}

var seedEditorialAllowedNodes = []string{
	"heading",
	"paragraph",
	"quote",
	"details",
	"code",
	"blockmath",
	"list",
	"divider",
	"table",
	"grid",
	"image",
	"audio",
	"file",
	"embed",
	"youtube",
	"twitch",
	"mermaid",
	"callout",
	"button",
}

var seedEditorialExtensionBlocks = []extensionspec.BlockType{
	{
		Key:         "callout",
		Name:        "Callout",
		Description: "Highlighted callout block for notes, warnings, and highlights.",
		Style:       "callout",
		Fields: []extensionspec.SettingField{
			{Key: "tone", Label: "Tone", Type: "select", Required: true, Default: "info", Options: []string{"info", "success", "warning", "danger"}},
			{Key: "title", Label: "Title", Type: "text", Default: ""},
			{Key: "body", Label: "Body", Type: "textarea", Required: true, Default: ""},
		},
	},
	{
		Key:         "button",
		Name:        "Button",
		Description: "CTA block for links, signups, and launch actions.",
		Style:       "button",
		Fields: []extensionspec.SettingField{
			{Key: "label", Label: "Label", Type: "text", Required: true, Default: "Learn more"},
			{Key: "url", Label: "URL", Type: "url", Required: true, Default: "/"},
			{Key: "variant", Label: "Variant", Type: "select", Required: true, Default: "primary", Options: []string{"primary", "secondary", "ghost"}},
		},
	},
}

func NewService(db *sql.DB, assetsLocalDir string) *Service {
	if strings.TrimSpace(assetsLocalDir) == "" {
		assetsLocalDir = "data/uploads"
	}
	return &Service{db: db, assetsLocalDir: assetsLocalDir}
}

func (s *Service) SeedDemo(ctx context.Context) error {
	document.RegisterExtensionDefinitions(seedEditorialExtensionBlocks)

	now := time.Now().UTC()
	organizationID, err := s.upsertDemoOrganization(ctx, now)
	if err != nil {
		return err
	}

	userID, err := s.upsertOwnerUser(ctx, organizationID, now)
	if err != nil {
		return err
	}
	if err := s.upsertAuthSettings(ctx, organizationID, now); err != nil {
		return err
	}
	if err := s.upsertOAuthProviders(ctx, organizationID, now); err != nil {
		return err
	}

	spaceID, err := s.upsertJohnsKitchenSpace(ctx, organizationID, userID, now)
	if err != nil {
		return err
	}
	if err := s.upsertCustomRoles(ctx, spaceID, now); err != nil {
		return err
	}
	if err := s.seedCollaborators(ctx, organizationID, spaceID, now); err != nil {
		return err
	}
	if err := s.upsertSpaceExtensions(ctx, spaceID, now); err != nil {
		return err
	}

	authorCollectionID, err := s.upsertCollection(ctx, userID, spaceID, now, "authors", "Authors", schema.CollectionSchema{
		Localized: true,
		Fields: []schema.FieldDefinition{
			{Name: "name", Label: "Name", Type: "text", Required: true, Localized: true},
			{Name: "slug", Label: "Slug", Type: "text"},
			{Name: "role", Label: "Role", Type: "text", Localized: true},
			{Name: "bio", Label: "Bio", Type: "text", Localized: true},
			{Name: "avatar", Label: "Avatar", Type: "asset"},
			{Name: "profile_accent", Label: "Profile Accent", Type: "color_picker"},
		},
	}, schema.DefaultCollectionSettings())
	if err != nil {
		return err
	}

	linkCollectionID, err := s.upsertCollection(ctx, userID, spaceID, now, "links", "Links", schema.CollectionSchema{
		Fields: []schema.FieldDefinition{
			{Name: "title", Label: "Title", Type: "text", Required: true},
			{Name: "slug", Label: "Slug", Type: "text"},
			{Name: "url", Label: "URL", Type: "text", Required: true},
			{Name: "excerpt", Label: "Excerpt", Type: "text"},
			{Name: "curator", Label: "Curator", Type: "relation", Target: "authors"},
		},
	}, schema.DefaultCollectionSettings())
	if err != nil {
		return err
	}

	postSettings := schema.DefaultCollectionSettings()
	postSettings.AdditionalStatuses = []schema.CollectionStatus{}
	postSettings.Editor = schema.CollectionEditorSettings{
		SourceModes:                 []string{"visual", "source"},
		LockingPolicy:               "soft_warning",
		ProposalMode:                "open",
		TranslationCompletionPolicy: "optional",
		NodeWhitelist:               append([]string(nil), seedEditorialAllowedNodes...),
	}
	postSettings.Comments = schema.CollectionCommentSettings{
		Mode: "custom",
		Policy: schema.CommentPolicy{
			Enabled:                  true,
			ModerationMode:           "premoderated",
			RepliesEnabled:           true,
			MaxNestingDepth:          3,
			AnonymousAllowed:         false,
			EmailRequired:            true,
			RateLimit:                "standard",
			MaxLinks:                 2,
			SpamCheckEnabled:         true,
			CloseAfterDays:           45,
			RequireLogin:             false,
			PublishedOnly:            true,
			EmitAutomationEvents:     true,
			NotificationEmailEnabled: true,
		},
	}
	postCollectionID, err := s.upsertCollection(ctx, userID, spaceID, now, "posts", "Posts", schema.CollectionSchema{
		Localized: true,
		Fields: []schema.FieldDefinition{
			{Name: "title", Label: "Title", Type: "text", Required: true, Localized: true},
			{Name: "slug", Label: "Slug", Type: "text"},
			{Name: "excerpt", Label: "Excerpt", Type: "text", Localized: true},
			{Name: "featured", Label: "Featured", Type: "boolean"},
			{Name: "hero_image", Label: "Hero Image", Type: "asset"},
			{Name: "author", Label: "Author", Type: "relation", Target: "authors"},
			{Name: "reference_link", Label: "Reference Link", Type: "relation", Target: "links"},
			{Name: "campaign_accent", Label: "Campaign Accent", Type: "color_picker"},
			{Name: "editor_score", Label: "Editor Score", Type: "rating", Config: map[string]any{"max": 10}},
			{Name: "embed_snippet", Label: "Embed Snippet", Type: "code_snippet", Config: map[string]any{"language_hint": "html"}, ReadRoles: []string{"owner", "admin", "editor"}, WriteRoles: []string{"owner", "admin", "editor"}},
			{Name: "body", Label: "Body", Type: "document", Required: true, Localized: true, AllowedNodes: append([]string(nil), seedEditorialAllowedNodes...)},
			{Name: "internal_notes", Label: "Internal Notes", Type: "text", ReadRoles: []string{"owner", "admin", "editor"}, WriteRoles: []string{"owner", "admin", "editor"}},
		},
	}, postSettings)
	if err != nil {
		return err
	}

	pageSettings := schema.DefaultCollectionSettings()
	pageSettings.Editor = schema.CollectionEditorSettings{
		SourceModes:                 []string{"visual", "source"},
		LockingPolicy:               "soft_warning",
		ProposalMode:                "disabled",
		TranslationCompletionPolicy: "optional",
		NodeWhitelist:               append([]string(nil), seedEditorialAllowedNodes...),
	}
	pageSettings.Comments = schema.CollectionCommentSettings{
		Mode: "custom",
		Policy: schema.CommentPolicy{
			Enabled:                  false,
			ModerationMode:           "premoderated",
			RepliesEnabled:           false,
			MaxNestingDepth:          1,
			AnonymousAllowed:         false,
			EmailRequired:            true,
			RateLimit:                "standard",
			MaxLinks:                 0,
			SpamCheckEnabled:         true,
			CloseAfterDays:           0,
			RequireLogin:             false,
			PublishedOnly:            true,
			EmitAutomationEvents:     false,
			NotificationEmailEnabled: false,
		},
	}
	pageCollectionID, err := s.upsertCollection(ctx, userID, spaceID, now, "pages", "Pages", schema.CollectionSchema{
		Localized: true,
		Fields: []schema.FieldDefinition{
			{Name: "title", Label: "Title", Type: "text", Required: true, Localized: true},
			{Name: "slug", Label: "Slug", Type: "text"},
			{Name: "visible_in_nav", Label: "Visible in Nav", Type: "boolean"},
			{Name: "cover_image", Label: "Cover Image", Type: "asset"},
			{Name: "featured_author", Label: "Featured Author", Type: "relation", Target: "authors"},
			{Name: "body", Label: "Body", Type: "document", Required: true, Localized: true, AllowedNodes: append([]string(nil), seedEditorialAllowedNodes...)},
		},
	}, pageSettings)
	if err != nil {
		return err
	}

	formSettings := schema.DefaultCollectionSettings()
	formSettings.Form.Managed = true
	formSettings.Form.Enabled = true
	formSettings.Form.SuccessMessage = "Thanks. The editorial team will get back to you within two business days."
	formSettings.Form.EmailNotifications = true
	formSettings.Form.NotifyEmails = []string{"editorial@johnskitchen.example", "sponsorships@johnskitchen.example"}
	formSettings.Form.Captcha.Enabled = true
	formSettings.Form.Captcha.Provider = "turnstile"
	formSettings.Form.Captcha.SiteKey = "1x00000000000000000000AA"
	formSettings.Form.Captcha.SecretKey = "seed-turnstile-secret"
	formSettings.Comments = schema.CollectionCommentSettings{
		Mode: "custom",
		Policy: schema.CommentPolicy{
			Enabled:                  false,
			ModerationMode:           "premoderated",
			RepliesEnabled:           false,
			MaxNestingDepth:          1,
			AnonymousAllowed:         false,
			EmailRequired:            true,
			RateLimit:                "standard",
			MaxLinks:                 0,
			SpamCheckEnabled:         true,
			CloseAfterDays:           0,
			RequireLogin:             false,
			PublishedOnly:            true,
			EmitAutomationEvents:     false,
			NotificationEmailEnabled: false,
		},
	}
	contactCollectionID, err := s.upsertCollection(ctx, userID, spaceID, now, "contact_requests", "Contact Requests", schema.CollectionSchema{
		Fields: []schema.FieldDefinition{
			{Name: "name", Label: "Name", Type: "text", Required: true, Placeholder: "Your name"},
			{Name: "email", Label: "Email", Type: "email", Required: true, Placeholder: "you@example.com"},
			{Name: "company", Label: "Company", Type: "text", Placeholder: "Kitchen Studio Co."},
			{Name: "topic", Label: "Topic", Type: "select", Required: true, Options: []string{"Sponsorship", "Recipe licensing", "Consulting", "Press", "General"}},
			{Name: "budget_range", Label: "Budget Range", Type: "select", Options: []string{"Under $2k", "$2k - $5k", "$5k - $15k", "$15k+"}},
			{Name: "message", Label: "Message", Type: "textarea", Required: true, Placeholder: "Tell us about the project or request."},
			{Name: "subscribe_to_newsletter", Label: "Subscribe to newsletter", Type: "boolean"},
		},
	}, formSettings)
	if err != nil {
		return err
	}

	if err := s.upsertSiteSettings(ctx, spaceID, now); err != nil {
		return err
	}
	if err := s.upsertDemoAPIKey(ctx, userID, spaceID, now); err != nil {
		return err
	}

	heroPastaAssetID, err := s.upsertDemoAsset(ctx, userID, spaceID, now, "johns-kitchen", "weeknight-pasta.svg", "image/svg+xml", demoSVG("Weeknight Pasta", "#f59e0b", "#fff7ed"))
	if err != nil {
		return err
	}
	flatbreadAssetID, err := s.upsertDemoAsset(ctx, userID, spaceID, now, "johns-kitchen", "cast-iron-flatbread.svg", "image/svg+xml", demoSVG("Cast-Iron Flatbread", "#a16207", "#fef3c7"))
	if err != nil {
		return err
	}
	johnAvatarAssetID, err := s.upsertDemoAsset(ctx, userID, spaceID, now, "johns-kitchen", "john-cook-avatar.svg", "image/svg+xml", demoAvatarSVG("JC", "#171717", "#fafafa"))
	if err != nil {
		return err
	}
	noraAvatarAssetID, err := s.upsertDemoAsset(ctx, userID, spaceID, now, "johns-kitchen", "nora-chen-avatar.svg", "image/svg+xml", demoAvatarSVG("NC", "#4f46e5", "#eef2ff"))
	if err != nil {
		return err
	}

	weeknightDraftDoc, err := seedDocument(
		seedHeading("A pantry-first dinner", 2),
		seedParagraph("This started as a quick lemon pasta note for weeknights."),
	)
	if err != nil {
		return fmt.Errorf("seed weeknight draft document: %w", err)
	}
	weeknightFinalDoc, err := seedDocument(
		seedHeading("A pantry-first dinner", 2),
		seedCallout("info", "Migrated recipe note", "This article came in from an older platform and kept its evergreen comments open."),
		seedImage(heroPastaAssetID, "Illustrated bowl of lemon pasta", "Seeded SVG asset linked from a document image node."),
		seedParagraph("This pasta comes together with olive oil, garlic, lemon zest, and a little parmesan. It is the kind of dinner you can make half distracted and still feel proud of."),
		seedList("checklist", []string{"Boil pasta until just shy of tender", "Reserve a mug of pasta water", "Finish with lemon zest and parmesan"}, []bool{true, true, false}),
		seedTable(true, [][]string{{"Component", "Amount"}, {"Pasta", "300g"}, {"Garlic cloves", "3"}, {"Parmesan", "1/2 cup"}}),
		seedGrid(
			[]map[string]any{
				seedHeading("Left rail notes", 3),
				seedParagraph("Use this column to test nested layout selection, keyboard movement, and layout rendering."),
			},
			[]map[string]any{
				seedQuote("If the sauce feels too tight, add one more splash of pasta water.", "John's kitchen notebook"),
				seedButton("Browse pantry links", "/links", "secondary"),
			},
		),
		seedDivider(),
		seedCode("zest lemon\nwarm olive oil\nfinish with pasta water", "text"),
	)
	if err != nil {
		return fmt.Errorf("seed weeknight final document: %w", err)
	}
	weeknightFinalDocES, err := seedDocument(
		seedHeading("Una cena con ingredientes de despensa", 2),
		seedCallout("info", "Nota migrada", "Este artículo migró desde una plataforma anterior y conservó su conversación editorial."),
		seedImage(heroPastaAssetID, "Ilustración de un bol de pasta al limón", "Asset SVG de prueba enlazado desde un nodo de imagen del documento."),
		seedParagraph("Esta pasta se arma con aceite de oliva, ajo, ralladura de limón y un poco de parmesano. Es una cena sencilla que aun así se siente especial."),
		seedList("checklist", []string{"Hervir la pasta", "Reservar agua de cocción", "Terminar con ralladura y parmesano"}, []bool{true, true, false}),
		seedGrid(
			[]map[string]any{
				seedParagraph("Este bloque sirve para probar la navegación de layouts localizados."),
			},
			[]map[string]any{
				seedButton("Ver enlaces de despensa", "/links", "secondary"),
			},
		),
	)
	if err != nil {
		return fmt.Errorf("seed weeknight es document: %w", err)
	}
	weeknightFinalDocAR, err := seedDocument(
		seedHeading("عشاء من أساسيات المخزن", 2),
		seedCallout("info", "ملاحظة منقولة", "نُقل هذا المقال من منصة أقدم مع الحفاظ على تدفق التعليقات."),
		seedImage(heroPastaAssetID, "رسم توضيحي لوعاء باستا بالليمون", "ملف SVG تجريبي مرتبط من عقدة صورة في المستند."),
		seedParagraph("تجتمع هذه الباستا بزيت الزيتون والثوم وبرش الليمون وقليل من البارميزان، وتبقى وصفة سهلة ومطمئنة."),
		seedList("checklist", []string{"سلق الباستا", "الاحتفاظ بماء السلق", "إضافة البرش والبارميزان"}, []bool{true, true, false}),
		seedGrid(
			[]map[string]any{
				seedParagraph("هذا التخطيط يختبر العرض من اليمين إلى اليسار في المستندات المحلية."),
			},
			[]map[string]any{
				seedButton("تصفح روابط المخزن", "/links", "secondary"),
			},
		),
	)
	if err != nil {
		return fmt.Errorf("seed weeknight ar document: %w", err)
	}
	flatbreadDraftDoc, err := seedDocument(
		seedParagraph("A bowl, flour, yogurt, and a little baking powder are enough to get dough on the table quickly."),
		seedCode("2 cups flour\n1 cup yogurt\n1 tsp baking powder\n1 tsp salt", "text"),
	)
	if err != nil {
		return fmt.Errorf("seed flatbread draft document: %w", err)
	}
	flatbreadFinalDoc, err := seedDocument(
		seedHeading("Flatbread publishing notes", 2),
		seedParagraph("A bowl, flour, yogurt, and a little baking powder are enough to get dough on the table quickly."),
		seedCode("2 cups flour\n1 cup yogurt\n1 tsp baking powder\n1 tsp salt", "text"),
		seedImage(flatbreadAssetID, "Illustrated stack of flatbread", "Seeded flatbread artwork asset."),
		seedCallout("warning", "Archive note", "This migrated article keeps its public thread visible, but new comments are closed."),
		seedParagraph("Roll each piece thin, cook it in a dry cast-iron skillet, and brush with melted butter while still warm."),
		seedDivider(),
		seedTable(true, [][]string{{"Stage", "Time"}, {"Rest", "20 minutes"}, {"Cook first side", "60 seconds"}, {"Cook second side", "45 seconds"}}),
	)
	if err != nil {
		return fmt.Errorf("seed flatbread final document: %w", err)
	}
	supperClubDoc, err := seedDocument(
		seedHeading("Coming this Friday", 2),
		seedParagraph("This post is intentionally scheduled so the seed space shows Dhi's publishing process in action."),
		seedButton("Join the mailing list", "/contact", "primary"),
	)
	if err != nil {
		return fmt.Errorf("seed supper club document: %w", err)
	}
	aboutDocEN, err := seedDocument(
		seedHeading("Built for editorial testing", 2),
		seedParagraph("John's Kitchen is a production food publication built around practical home meals, pantry experiments, and recipes worth repeating."),
		seedCallout("success", "Migrated to Dhi", "This seeded space is shaped like a publication that moved from an older CMS into Dhi and now uses localization, comments, forms, automation, extensions, and scheduling."),
		seedGrid(
			[]map[string]any{
				seedParagraph("Use this page to verify structured page editing, localized navigation, and read-only rendering."),
			},
			[]map[string]any{
				seedButton("Open contact page", "/contact", "ghost"),
			},
		),
	)
	if err != nil {
		return fmt.Errorf("seed about en document: %w", err)
	}
	aboutDocES, err := seedDocument(
		seedHeading("Hecho para pruebas editoriales", 2),
		seedParagraph("John's Kitchen es una publicación gastronómica en producción centrada en comidas caseras prácticas, experimentos de despensa y recetas que vale la pena repetir."),
		seedCallout("success", "Migrado a Dhi", "Este espacio de seed simula una publicación que migró desde otro CMS y ahora usa localización, comentarios, formularios, automatizaciones, extensiones y programación."),
	)
	if err != nil {
		return fmt.Errorf("seed about es document: %w", err)
	}
	aboutDocAR, err := seedDocument(
		seedHeading("مبني لاختبارات التحرير", 2),
		seedParagraph("John's Kitchen منشور طعام حقيقي يركز على الوجبات المنزلية العملية وتجارب المخزن والوصفات الجديرة بالتكرار."),
		seedCallout("success", "تمت الهجرة إلى Dhi", "تحاكي بيانات seed هذه منشوراً انتقل من CMS أقدم إلى Dhi ويستخدم الآن الترجمة والتعليقات والنماذج والأتمتة والإضافات والجدولة."),
	)
	if err != nil {
		return fmt.Errorf("seed about ar document: %w", err)
	}
	contactDoc, err := seedDocument(
		seedParagraph("Use the contact form to ask about sponsorships, recipe licensing, editorial consulting, or press requests."),
		seedButton("Open the contact form", "/forms/contact_requests", "primary"),
	)
	if err != nil {
		return fmt.Errorf("seed contact document: %w", err)
	}
	editorPlaygroundDoc, err := seedDocument(
		seedHeading("Editor playground", 2),
		seedParagraph("This draft exists specifically for manual editor testing across writing, source mode, version history, and localization surfaces."),
		seedList("unordered", []string{"Edit fields", "Open source mode", "Check version history", "Test localized content"}, nil),
		seedGrid(
			[]map[string]any{
				seedHeading("Left column", 3),
				seedParagraph("Nested content should stay stable through field edits, saves, and version history."),
			},
			[]map[string]any{
				seedTable(true, [][]string{{"Mode", "Use"}, {"Edit", "Primary drafting"}, {"Source", "Structured document inspection"}}),
			},
		),
		seedCallout("warning", "Manual QA target", "Use this entry to edit content, inspect version history, and check source-mode round trips."),
		seedButton("Open contact form", "/contact", "secondary"),
	)
	if err != nil {
		return fmt.Errorf("seed editor playground document: %w", err)
	}
	spanishSourceDoc, err := seedDocument(
		seedHeading("Una receta escrita primero en español", 2),
		seedParagraph("Esta entrada existe para probar que el idioma fuente pertenece al grupo de traducción, no al idioma por defecto del espacio."),
		seedCallout("info", "Fuente en español", "English and Arabic are intentionally missing so the editor can show Español as the source locale."),
		seedList("ordered", []string{"Cocer las patatas lentamente", "Mezclar con huevo batido", "Cuajar la tortilla hasta que quede jugosa"}, nil),
	)
	if err != nil {
		return fmt.Errorf("seed spanish source document: %w", err)
	}

	if err := s.upsertEntry(ctx, userID, spaceID, authorCollectionID, now, "john-cook", map[string]any{
		"name":           "John Cook",
		"slug":           "john-cook",
		"role":           "Founder and recipe editor",
		"bio":            "Writes the weeknight recipes, edits the newsletter, and keeps the pantry cooking archive alive.",
		"avatar":         johnAvatarAssetID,
		"profile_accent": "#8c4b2f",
	}); err != nil {
		return err
	}
	if err := s.upsertLocalizedEntry(ctx, userID, spaceID, authorCollectionID, now, "john-cook", "es", seedEntryID(authorCollectionID, "john-cook"), map[string]any{
		"name":           "John Cook",
		"slug":           "john-cook",
		"role":           "Fundador y editor de recetas",
		"bio":            "Escribe las recetas de entre semana, edita el boletín y mantiene vivo el archivo de cocina de despensa.",
		"avatar":         johnAvatarAssetID,
		"profile_accent": "#8c4b2f",
	}); err != nil {
		return err
	}
	if err := s.upsertLocalizedEntry(ctx, userID, spaceID, authorCollectionID, now, "john-cook", "ar", seedEntryID(authorCollectionID, "john-cook"), map[string]any{
		"name":           "جون كوك",
		"slug":           "john-cook",
		"role":           "المؤسس ومحرر الوصفات",
		"bio":            "يكتب وصفات أيام الأسبوع، ويحرر النشرة البريدية، ويحافظ على أرشيف طبخ المخزن.",
		"avatar":         johnAvatarAssetID,
		"profile_accent": "#8c4b2f",
	}); err != nil {
		return err
	}

	if err := s.upsertVersionedEntry(ctx, userID, spaceID, authorCollectionID, now, "nora-chen", []seedEntryVersion{
		{
			Data: map[string]any{
				"name":           "Nora Chen",
				"slug":           "nora-chen",
				"role":           "Photography collaborator",
				"bio":            "Shoots prep scenes, ingredient closeups, and soft natural-light food stories.",
				"avatar":         noraAvatarAssetID,
				"profile_accent": "#4f46e5",
			},
			CreatedAt: now.Add(-2 * time.Hour),
		},
		{
			Data: map[string]any{
				"name":           "Nora Chen",
				"slug":           "nora-chen",
				"role":           "Food photographer",
				"bio":            "Shoots prep scenes, ingredient closeups, and soft natural-light food stories for John's Kitchen.",
				"avatar":         noraAvatarAssetID,
				"profile_accent": "#4f46e5",
			},
			CreatedAt: now.Add(-20 * time.Minute),
		},
	}); err != nil {
		return err
	}
	if err := s.upsertLocalizedEntry(ctx, userID, spaceID, authorCollectionID, now, "nora-chen", "es", seedEntryID(authorCollectionID, "nora-chen"), map[string]any{
		"name":           "Nora Chen",
		"slug":           "nora-chen",
		"role":           "Fotógrafa gastronómica",
		"bio":            "Fotografía escenas de preparación, detalles de ingredientes y relatos visuales con luz natural suave.",
		"avatar":         noraAvatarAssetID,
		"profile_accent": "#4f46e5",
	}); err != nil {
		return err
	}
	if err := s.upsertLocalizedEntry(ctx, userID, spaceID, authorCollectionID, now, "nora-chen", "ar", seedEntryID(authorCollectionID, "nora-chen"), map[string]any{
		"name":           "نورا تشين",
		"slug":           "nora-chen",
		"role":           "مصورة طعام",
		"bio":            "تلتقط مشاهد التحضير وتفاصيل المكونات وحكايات الطعام بضوء طبيعي ناعم.",
		"avatar":         noraAvatarAssetID,
		"profile_accent": "#4f46e5",
	}); err != nil {
		return err
	}

	johnAuthorEntryID := seedEntryID(authorCollectionID, "john-cook")
	noraAuthorEntryID := seedEntryID(authorCollectionID, "nora-chen")

	links := []map[string]any{
		{"title": "Seasonal pantry list", "slug": "seasonal-pantry-list", "url": "https://example.com/pantry", "excerpt": "Staples John keeps around for quick dinners.", "curator": johnAuthorEntryID},
		{"title": "Knife skills playlist", "slug": "knife-skills-playlist", "url": "https://example.com/knife-skills", "excerpt": "Short videos worth watching before a weekend prep session.", "curator": johnAuthorEntryID},
		{"title": "Favorite olive oil shop", "slug": "favorite-olive-oil-shop", "url": "https://example.com/olive-oil", "excerpt": "A pretend link for seed-data testing.", "curator": noraAuthorEntryID},
	}
	for _, link := range links {
		slug := fmt.Sprint(link["slug"])
		if err := s.upsertEntry(ctx, userID, spaceID, linkCollectionID, now, slug, link); err != nil {
			return err
		}
		if err := s.replaceEntryRelations(ctx, spaceID, linkCollectionID, slug, map[string]string{"curator": fmt.Sprint(link["curator"])}); err != nil {
			return err
		}
	}

	pantryLinkEntryID := seedEntryID(linkCollectionID, "seasonal-pantry-list")
	knifeSkillsLinkEntryID := seedEntryID(linkCollectionID, "knife-skills-playlist")

	if err := s.upsertVersionedEntry(ctx, userID, spaceID, postCollectionID, now, "weeknight-pasta", []seedEntryVersion{
		{
			Data: map[string]any{
				"title":           "Weeknight lemon pasta",
				"slug":            "weeknight-pasta",
				"excerpt":         "A quick lemon pasta dinner.",
				"featured":        true,
				"hero_image":      heroPastaAssetID,
				"author":          johnAuthorEntryID,
				"reference_link":  pantryLinkEntryID,
				"campaign_accent": "#f59e0b",
				"editor_score":    8.1,
				"embed_snippet":   "<aside>Intro callout placeholder</aside>",
				"internal_notes":  "Early draft kept intentionally short so version history has a visible diff.",
				"body":            weeknightDraftDoc,
			},
			CreatedAt: now.Add(-4 * time.Hour),
		},
		{
			Data: map[string]any{
				"title":           "Weeknight lemon pasta",
				"slug":            "weeknight-pasta",
				"excerpt":         "A bright, quick pasta dinner for nights when the kitchen needs to feel easy again.",
				"featured":        true,
				"hero_image":      heroPastaAssetID,
				"author":          johnAuthorEntryID,
				"reference_link":  pantryLinkEntryID,
				"campaign_accent": "#f59e0b",
				"editor_score":    9.2,
				"embed_snippet":   "<section data-campaign=\"spring-weeknights\"></section>",
				"internal_notes":  "Feature this in the homepage hero when we eventually add one.",
				"body":            weeknightFinalDoc,
			},
			CreatedAt: now.Add(-30 * time.Minute),
		},
	}); err != nil {
		return err
	}
	if err := s.replaceEntryRelations(ctx, spaceID, postCollectionID, "weeknight-pasta", map[string]string{"author": johnAuthorEntryID, "reference_link": pantryLinkEntryID}); err != nil {
		return err
	}
	if err := s.upsertLocalizedEntry(ctx, userID, spaceID, postCollectionID, now, "weeknight-pasta", "es", seedEntryID(postCollectionID, "weeknight-pasta"), map[string]any{
		"title":           "Pasta de limón entre semana",
		"slug":            "weeknight-pasta",
		"excerpt":         "Una pasta rápida, luminosa y perfecta para noches en las que cocinar debe sentirse fácil.",
		"featured":        true,
		"hero_image":      heroPastaAssetID,
		"author":          johnAuthorEntryID,
		"reference_link":  pantryLinkEntryID,
		"campaign_accent": "#f59e0b",
		"editor_score":    9.2,
		"embed_snippet":   "<section data-campaign=\"spring-weeknights\"></section>",
		"internal_notes":  "Feature this in the homepage hero when we eventually add one.",
		"body":            weeknightFinalDocES,
	}); err != nil {
		return err
	}
	if err := s.replaceEntryRelationsForLocale(ctx, spaceID, postCollectionID, "weeknight-pasta", "es", map[string]string{"author": johnAuthorEntryID, "reference_link": pantryLinkEntryID}); err != nil {
		return err
	}
	if err := s.upsertLocalizedEntry(ctx, userID, spaceID, postCollectionID, now, "weeknight-pasta", "ar", seedEntryID(postCollectionID, "weeknight-pasta"), map[string]any{
		"title":           "باستا الليمون لأيام الأسبوع",
		"slug":            "weeknight-pasta",
		"excerpt":         "عشاء باستا سريع ومنعش للأيام التي نريد فيها أن يكون الطبخ سهلاً ومريحاً.",
		"featured":        true,
		"hero_image":      heroPastaAssetID,
		"author":          johnAuthorEntryID,
		"reference_link":  pantryLinkEntryID,
		"campaign_accent": "#f59e0b",
		"editor_score":    9.2,
		"embed_snippet":   "<section data-campaign=\"spring-weeknights\"></section>",
		"internal_notes":  "Feature this in the homepage hero when we eventually add one.",
		"body":            weeknightFinalDocAR,
	}); err != nil {
		return err
	}
	if err := s.replaceEntryRelationsForLocale(ctx, spaceID, postCollectionID, "weeknight-pasta", "ar", map[string]string{"author": johnAuthorEntryID, "reference_link": pantryLinkEntryID}); err != nil {
		return err
	}

	if err := s.upsertVersionedEntry(ctx, userID, spaceID, postCollectionID, now, "cast-iron-flatbread", []seedEntryVersion{
		{
			Data: map[string]any{
				"title":           "Cast-iron flatbread on a rainy day",
				"slug":            "cast-iron-flatbread",
				"excerpt":         "Soft flatbread, a hot pan, and a good excuse to stay in.",
				"featured":        false,
				"hero_image":      flatbreadAssetID,
				"author":          noraAuthorEntryID,
				"reference_link":  knifeSkillsLinkEntryID,
				"campaign_accent": "#a16207",
				"editor_score":    8.8,
				"embed_snippet":   "<section data-gallery=\"flatbread-process\"></section>",
				"internal_notes":  "Editor note: pair this post with a butter photography asset later.",
				"body":            flatbreadDraftDoc,
			},
			CommentMode: "open",
			CreatedAt:   now.Add(-96 * time.Hour),
		},
		{
			Data: map[string]any{
				"title":           "Cast-iron flatbread on a rainy day",
				"slug":            "cast-iron-flatbread",
				"excerpt":         "Soft flatbread, a hot pan, and a good excuse to stay in.",
				"featured":        false,
				"hero_image":      flatbreadAssetID,
				"author":          noraAuthorEntryID,
				"reference_link":  knifeSkillsLinkEntryID,
				"campaign_accent": "#a16207",
				"editor_score":    8.8,
				"embed_snippet":   "<section data-gallery=\"flatbread-process\"></section>",
				"internal_notes":  "Comments were closed after the seasonal campaign wrapped.",
				"body":            flatbreadFinalDoc,
			},
			CommentMode: "closed",
			CreatedAt:   now.Add(-48 * time.Hour),
		},
	}); err != nil {
		return err
	}
	if err := s.replaceEntryRelations(ctx, spaceID, postCollectionID, "cast-iron-flatbread", map[string]string{"author": noraAuthorEntryID, "reference_link": knifeSkillsLinkEntryID}); err != nil {
		return err
	}

	scheduledLaunch := now.Add(36 * time.Hour).Truncate(time.Minute)
	if err := s.upsertVersionedEntry(ctx, userID, spaceID, postCollectionID, now, "spring-supper-club", []seedEntryVersion{
		{
			Status:      "scheduled",
			ScheduledAt: &scheduledLaunch,
			CommentMode: "disabled",
			CreatedAt:   now.Add(-15 * time.Minute),
			Data: map[string]any{
				"title":           "Spring supper club tickets open Friday",
				"slug":            "spring-supper-club",
				"excerpt":         "A scheduled launch post for the next in-person dinner event.",
				"featured":        false,
				"hero_image":      heroPastaAssetID,
				"author":          johnAuthorEntryID,
				"reference_link":  pantryLinkEntryID,
				"campaign_accent": "#0f766e",
				"editor_score":    7.5,
				"embed_snippet":   "<section data-launch=\"supper-club\"></section>",
				"internal_notes":  "Leave comments disabled until the ticket launch is public.",
				"body":            supperClubDoc,
			},
		},
	}); err != nil {
		return err
	}
	if err := s.replaceEntryRelations(ctx, spaceID, postCollectionID, "spring-supper-club", map[string]string{"author": johnAuthorEntryID, "reference_link": pantryLinkEntryID}); err != nil {
		return err
	}

	if err := s.upsertVersionedEntry(ctx, userID, spaceID, postCollectionID, now, "editorial-playground", []seedEntryVersion{
		{
			Status:      "draft",
			CommentMode: "inherit",
			CreatedAt:   now.Add(-10 * time.Minute),
			Data: map[string]any{
				"title":           "Editorial playground",
				"slug":            "editorial-playground",
				"excerpt":         "A seeded draft entry that exists specifically for manual testing across editor surfaces.",
				"featured":        false,
				"hero_image":      heroPastaAssetID,
				"author":          johnAuthorEntryID,
				"reference_link":  knifeSkillsLinkEntryID,
				"campaign_accent": "#2563eb",
				"editor_score":    6.7,
				"embed_snippet":   "<section data-manual-test=\"editorial-playground\"></section>",
				"internal_notes":  "Open this entry for source mode, version history, localization, and publishing manual testing.",
				"body":            editorPlaygroundDoc,
			},
		},
	}); err != nil {
		return err
	}
	if err := s.replaceEntryRelations(ctx, spaceID, postCollectionID, "editorial-playground", map[string]string{"author": johnAuthorEntryID, "reference_link": knifeSkillsLinkEntryID}); err != nil {
		return err
	}

	if err := s.upsertLocalizedVersionedEntry(ctx, userID, spaceID, postCollectionID, now, "tortilla-de-patatas", "es", seedEntryID(postCollectionID, "tortilla-de-patatas"), []seedEntryVersion{
		{
			Status:      "draft",
			CommentMode: "inherit",
			CreatedAt:   now.Add(-7 * time.Minute),
			Data: map[string]any{
				"title":           "Tortilla de patatas para probar idioma fuente",
				"slug":            "tortilla-de-patatas",
				"excerpt":         "Una entrada sembrada primero en español para validar grupos de traducción con fuente no inglesa.",
				"featured":        false,
				"hero_image":      heroPastaAssetID,
				"author":          johnAuthorEntryID,
				"reference_link":  pantryLinkEntryID,
				"campaign_accent": "#f97316",
				"editor_score":    7.9,
				"embed_snippet":   "<section data-source-locale=\"es\"></section>",
				"internal_notes":  "Seed QA: this entry should show Español as source and English/Arabic as missing translations.",
				"body":            spanishSourceDoc,
			},
		},
	}); err != nil {
		return err
	}
	if err := s.replaceEntryRelationsForLocale(ctx, spaceID, postCollectionID, "tortilla-de-patatas", "es", map[string]string{"author": johnAuthorEntryID, "reference_link": pantryLinkEntryID}); err != nil {
		return err
	}

	if err := s.upsertEntry(ctx, userID, spaceID, pageCollectionID, now, "about", map[string]any{
		"title":           "About John's Kitchen",
		"slug":            "about",
		"visible_in_nav":  true,
		"cover_image":     heroPastaAssetID,
		"featured_author": johnAuthorEntryID,
		"body":            aboutDocEN,
	}); err != nil {
		return err
	}
	if err := s.replaceEntryRelations(ctx, spaceID, pageCollectionID, "about", map[string]string{"featured_author": johnAuthorEntryID}); err != nil {
		return err
	}
	if err := s.upsertLocalizedEntry(ctx, userID, spaceID, pageCollectionID, now, "about", "es", seedEntryID(pageCollectionID, "about"), map[string]any{
		"title":           "Sobre John's Kitchen",
		"slug":            "about",
		"visible_in_nav":  true,
		"cover_image":     heroPastaAssetID,
		"featured_author": johnAuthorEntryID,
		"body":            aboutDocES,
	}); err != nil {
		return err
	}
	if err := s.replaceEntryRelationsForLocale(ctx, spaceID, pageCollectionID, "about", "es", map[string]string{"featured_author": johnAuthorEntryID}); err != nil {
		return err
	}
	if err := s.upsertLocalizedEntry(ctx, userID, spaceID, pageCollectionID, now, "about", "ar", seedEntryID(pageCollectionID, "about"), map[string]any{
		"title":           "عن John's Kitchen",
		"slug":            "about",
		"visible_in_nav":  true,
		"cover_image":     heroPastaAssetID,
		"featured_author": johnAuthorEntryID,
		"body":            aboutDocAR,
	}); err != nil {
		return err
	}
	if err := s.replaceEntryRelationsForLocale(ctx, spaceID, pageCollectionID, "about", "ar", map[string]string{"featured_author": johnAuthorEntryID}); err != nil {
		return err
	}

	if err := s.upsertEntry(ctx, userID, spaceID, pageCollectionID, now, "contact", map[string]any{
		"title":           "Contact",
		"slug":            "contact",
		"visible_in_nav":  false,
		"cover_image":     flatbreadAssetID,
		"featured_author": noraAuthorEntryID,
		"body":            contactDoc,
	}); err != nil {
		return err
	}
	if err := s.replaceEntryRelations(ctx, spaceID, pageCollectionID, "contact", map[string]string{"featured_author": noraAuthorEntryID}); err != nil {
		return err
	}

	contributorUserID := seedID("usr", organizationID+":riley.contributor@example.com")
	aliceEditorUserID := seedID("usr", organizationID+":alice.editor@example.com")
	if err := s.upsertSeedProposal(ctx, seedProposal{
		ID:           seedID("prp", "johns-kitchen:editorial-playground:riley-not-submitted"),
		SpaceID:      spaceID,
		CollectionID: postCollectionID,
		EntryID:      seedEntryID(postCollectionID, "editorial-playground"),
		Title:        "Tighten the playground intro",
		Note:         "Preparing a cleaner contributor-facing intro before I submit it.",
		Status:       "not_submitted",
		Data: map[string]any{
			"title":           "Editorial playground",
			"slug":            "editorial-playground",
			"excerpt":         "A contributor sandbox entry for testing proposal editing, review handoff, and reviewer merge flow.",
			"featured":        false,
			"hero_image":      heroPastaAssetID,
			"author":          johnAuthorEntryID,
			"reference_link":  knifeSkillsLinkEntryID,
			"campaign_accent": "#2563eb",
			"editor_score":    6.7,
			"embed_snippet":   "<section data-manual-test=\"editorial-playground\"></section>",
			"internal_notes":  "Open this entry for source mode, version history, localization, and publishing manual testing.",
			"body":            editorPlaygroundDoc,
		},
		BaseEntryVersion:   1,
		BaseEntryUpdatedAt: now.Add(-10 * time.Minute),
		CreatedBy:          contributorUserID,
		CreatedAt:          now.Add(-8 * time.Minute),
		UpdatedAt:          now.Add(-6 * time.Minute),
		Events: []seedProposalEvent{
			{ID: seedID("pev", "johns-kitchen:editorial-playground:riley-not-submitted:create"), ActorUserID: contributorUserID, ToStatus: "not_submitted", CreatedAt: now.Add(-8 * time.Minute)},
		},
	}); err != nil {
		return err
	}
	if err := s.upsertSeedProposal(ctx, seedProposal{
		ID:           seedID("prp", "johns-kitchen:weeknight-pasta:riley-submitted"),
		SpaceID:      spaceID,
		CollectionID: postCollectionID,
		EntryID:      seedEntryID(postCollectionID, "weeknight-pasta"),
		Title:        "Add a short storage tip",
		Note:         "Adds one practical note for leftovers without changing the overall recipe structure.",
		Status:       "submitted",
		Data: map[string]any{
			"title":           "Weeknight lemon pasta",
			"slug":            "weeknight-pasta",
			"excerpt":         "A bright, quick pasta dinner with a short leftover tip for the next day.",
			"featured":        true,
			"hero_image":      heroPastaAssetID,
			"author":          johnAuthorEntryID,
			"reference_link":  pantryLinkEntryID,
			"campaign_accent": "#f59e0b",
			"editor_score":    9.2,
			"embed_snippet":   "<section data-campaign=\"spring-weeknights\"></section>",
			"internal_notes":  "Feature this in the homepage hero when we eventually add one.",
			"body":            weeknightFinalDoc,
		},
		BaseEntryVersion:   2,
		BaseEntryUpdatedAt: now.Add(-30 * time.Minute),
		CreatedBy:          contributorUserID,
		SubmittedBy:        contributorUserID,
		SubmittedAt:        timePtr(now.Add(-18 * time.Minute)),
		CreatedAt:          now.Add(-22 * time.Minute),
		UpdatedAt:          now.Add(-18 * time.Minute),
		Events: []seedProposalEvent{
			{ID: seedID("pev", "johns-kitchen:weeknight-pasta:riley-submitted:create"), ActorUserID: contributorUserID, ToStatus: "not_submitted", CreatedAt: now.Add(-22 * time.Minute)},
			{ID: seedID("pev", "johns-kitchen:weeknight-pasta:riley-submitted:submit"), ActorUserID: contributorUserID, FromStatus: "not_submitted", ToStatus: "submitted", CreatedAt: now.Add(-18 * time.Minute)},
		},
	}); err != nil {
		return err
	}
	if err := s.upsertSeedProposal(ctx, seedProposal{
		ID:           seedID("prp", "johns-kitchen:cast-iron-flatbread:riley-rejected"),
		SpaceID:      spaceID,
		CollectionID: postCollectionID,
		EntryID:      seedEntryID(postCollectionID, "cast-iron-flatbread"),
		Title:        "Reframe the rainy-day opening",
		Note:         "I tried a more narrative opening, but it may be too soft for the section tone.",
		Status:       "rejected",
		Data: map[string]any{
			"title":           "Cast-iron flatbread on a rainy day",
			"slug":            "cast-iron-flatbread",
			"excerpt":         "Soft flatbread, a hot pan, and a quieter opening for a rainy afternoon.",
			"featured":        false,
			"hero_image":      flatbreadAssetID,
			"author":          noraAuthorEntryID,
			"reference_link":  knifeSkillsLinkEntryID,
			"campaign_accent": "#a16207",
			"editor_score":    8.8,
			"embed_snippet":   "<section data-gallery=\"flatbread-process\"></section>",
			"internal_notes":  "Comments were closed after the seasonal campaign wrapped.",
			"body":            flatbreadFinalDoc,
		},
		BaseEntryVersion:   2,
		BaseEntryUpdatedAt: now.Add(-48 * time.Hour),
		CreatedBy:          contributorUserID,
		SubmittedBy:        contributorUserID,
		SubmittedAt:        timePtr(now.Add(-28 * time.Hour)),
		DecidedBy:          aliceEditorUserID,
		DecidedAt:          timePtr(now.Add(-26 * time.Hour)),
		RejectionReason:    "Good direction, but keep the opening more practical and less essay-like before resubmitting.",
		CreatedAt:          now.Add(-30 * time.Hour),
		UpdatedAt:          now.Add(-26 * time.Hour),
		Events: []seedProposalEvent{
			{ID: seedID("pev", "johns-kitchen:cast-iron-flatbread:riley-rejected:create"), ActorUserID: contributorUserID, ToStatus: "not_submitted", CreatedAt: now.Add(-30 * time.Hour)},
			{ID: seedID("pev", "johns-kitchen:cast-iron-flatbread:riley-rejected:submit"), ActorUserID: contributorUserID, FromStatus: "not_submitted", ToStatus: "submitted", CreatedAt: now.Add(-28 * time.Hour)},
			{ID: seedID("pev", "johns-kitchen:cast-iron-flatbread:riley-rejected:reject"), ActorUserID: aliceEditorUserID, FromStatus: "submitted", ToStatus: "rejected", Note: "Good direction, but keep the opening more practical and less essay-like before resubmitting.", CreatedAt: now.Add(-26 * time.Hour)},
		},
	}); err != nil {
		return err
	}
	if err := s.upsertSeedProposal(ctx, seedProposal{
		ID:                  seedID("prp", "johns-kitchen:new-entry:spanish-source:riley-submitted"),
		SpaceID:             spaceID,
		CollectionID:        postCollectionID,
		TargetType:          "new_entry",
		Title:               "Proponer entrada fuente en español",
		Note:                "New-entry proposal seeded in Spanish so reviewers can create an entry whose source locale is es.",
		Status:              "submitted",
		ProposedStatus:      "draft",
		ProposedLocale:      "es",
		ProposedCommentMode: "inherit",
		Data: map[string]any{
			"title":           "Garbanzos rápidos con limón",
			"slug":            "garbanzos-rapidos-limon",
			"excerpt":         "Una propuesta escrita primero en español para validar el flujo de creación desde propuestas.",
			"featured":        false,
			"hero_image":      heroPastaAssetID,
			"author":          johnAuthorEntryID,
			"reference_link":  pantryLinkEntryID,
			"campaign_accent": "#16a34a",
			"editor_score":    7.1,
			"embed_snippet":   "<section data-proposal-source=\"es\"></section>",
			"internal_notes":  "Seed QA: merging this proposal should create a main entry with source_locale es.",
			"body":            spanishSourceDoc,
		},
		BaseData:           map[string]any{},
		BaseEntryVersion:   0,
		BaseEntryUpdatedAt: now.Add(-16 * time.Minute),
		CreatedBy:          contributorUserID,
		SubmittedBy:        contributorUserID,
		SubmittedAt:        timePtr(now.Add(-12 * time.Minute)),
		CreatedAt:          now.Add(-16 * time.Minute),
		UpdatedAt:          now.Add(-12 * time.Minute),
		Events: []seedProposalEvent{
			{ID: seedID("pev", "johns-kitchen:new-entry:spanish-source:riley-submitted:create"), ActorUserID: contributorUserID, ToStatus: "not_submitted", CreatedAt: now.Add(-16 * time.Minute)},
			{ID: seedID("pev", "johns-kitchen:new-entry:spanish-source:riley-submitted:submit"), ActorUserID: contributorUserID, FromStatus: "not_submitted", ToStatus: "submitted", CreatedAt: now.Add(-12 * time.Minute)},
		},
	}); err != nil {
		return err
	}

	if err := s.seedCommunications(ctx, userID, spaceID, postCollectionID, contactCollectionID, now); err != nil {
		return err
	}
	if err := s.seedAutomation(ctx, spaceID, now); err != nil {
		return err
	}

	return nil
}

func (s *Service) seedCollaborators(ctx context.Context, organizationID, spaceID string, now time.Time) error {
	type collaborator struct {
		email string
		name  string
		role  string
	}
	collaborators := []collaborator{
		{email: "alice.editor@example.com", name: "Alice Editor", role: permissions.RoleEditor},
		{email: "marco.author@example.com", name: "Marco Author", role: permissions.RoleAuthor},
		{email: "violet.viewer@example.com", name: "Violet Viewer", role: permissions.RoleViewer},
		{email: "piper.photo@example.com", name: "Piper Photo", role: "photographer"},
		{email: "riley.contributor@example.com", name: "Riley Contributor", role: "contributor"},
	}
	for _, collaborator := range collaborators {
		userID, err := s.upsertUser(ctx, organizationID, collaborator.email, collaborator.name, false, now)
		if err != nil {
			return err
		}
		if _, err := s.db.ExecContext(ctx, `
INSERT INTO space_members (user_id, space_id, role, joined_at)
VALUES ($1, $2, $3, $4)
ON CONFLICT (user_id, space_id) DO UPDATE SET role = EXCLUDED.role;
`, userID, spaceID, collaborator.role, now); err != nil {
			return fmt.Errorf("upsert collaborator membership %s: %w", collaborator.email, err)
		}
	}
	return nil
}

func (s *Service) upsertCustomRoles(ctx context.Context, spaceID string, now time.Time) error {
	if err := s.upsertCustomRole(ctx, spaceID, now,
		seedID("rol", "johns-kitchen:photographer"),
		"photographer",
		"Photographer",
		"Can access the admin and manage assets without broader content permissions.",
		permissions.Capabilities{
			ManageAssets: true,
			ReadAdmin:    true,
		},
		nil,
	); err != nil {
		return fmt.Errorf("upsert custom photographer role: %w", err)
	}
	if err := s.upsertCustomRole(ctx, spaceID, now,
		seedID("rol", "johns-kitchen:contributor"),
		"contributor",
		"Contributor",
		"Can open selected collections and submit proposals without directly editing the main entry.",
		permissions.Capabilities{
			CreateProposals: true,
			SubmitProposals: true,
			ReadAdmin:       true,
		},
		[]permissions.CollectionScope{
			{
				Collection: "posts",
				Permissions: permissions.CollectionPermissions{
					Create: false,
					Read:   true,
					Update: false,
					Delete: false,
				},
				FieldAccess: map[string]permissions.FieldAccessLevel{
					"slug":           permissions.FieldAccessRead,
					"featured":       permissions.FieldAccessRead,
					"hero_image":     permissions.FieldAccessRead,
					"author":         permissions.FieldAccessRead,
					"reference_link": permissions.FieldAccessRead,
					"editor_score":   permissions.FieldAccessRead,
					"embed_snippet":  permissions.FieldAccessRead,
					"internal_notes": permissions.FieldAccessRead,
				},
			},
			{
				Collection: "pages",
				Permissions: permissions.CollectionPermissions{
					Create: false,
					Read:   true,
					Update: false,
					Delete: false,
				},
			},
			{
				Collection: "authors",
				Permissions: permissions.CollectionPermissions{
					Create: false,
					Read:   true,
					Update: false,
					Delete: false,
				},
			},
			{
				Collection: "links",
				Permissions: permissions.CollectionPermissions{
					Create: false,
					Read:   true,
					Update: false,
					Delete: false,
				},
			},
		},
	); err != nil {
		return fmt.Errorf("upsert custom contributor role: %w", err)
	}
	return nil
}

func (s *Service) upsertCustomRole(ctx context.Context, spaceID string, now time.Time, roleID, name, label, description string, capabilities permissions.Capabilities, scopes []permissions.CollectionScope) error {
	capabilitiesJSON, err := json.Marshal(capabilities)
	if err != nil {
		return fmt.Errorf("marshal custom role capabilities: %w", err)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin custom role upsert: %w", err)
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `
INSERT INTO roles (id, space_id, name, label, description, capabilities, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $7)
ON CONFLICT (space_id, name) DO UPDATE
SET label = EXCLUDED.label,
    description = EXCLUDED.description,
    capabilities = EXCLUDED.capabilities,
    updated_at = EXCLUDED.updated_at;
`, roleID, spaceID, name, label, description, capabilitiesJSON, now); err != nil {
		return fmt.Errorf("upsert role %s: %w", name, err)
	}
	if _, err := tx.ExecContext(ctx, `
DELETE FROM role_scopes
WHERE space_id = $1 AND role_name = $2;
`, spaceID, name); err != nil {
		return fmt.Errorf("clear role scopes %s: %w", name, err)
	}
	for _, scope := range scopes {
		permissionsJSON, err := json.Marshal(scope.Permissions)
		if err != nil {
			return fmt.Errorf("marshal scope permissions %s.%s: %w", name, scope.Collection, err)
		}
		fieldAccessJSON, err := json.Marshal(scope.FieldAccess)
		if err != nil {
			return fmt.Errorf("marshal scope fields %s.%s: %w", name, scope.Collection, err)
		}
		if _, err := tx.ExecContext(ctx, `
INSERT INTO role_scopes (id, space_id, role_name, collection_name, permissions, field_access, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $7);
`, seedID("rsc", fmt.Sprintf("johns-kitchen:%s:%s", name, scope.Collection)), spaceID, name, scope.Collection, permissionsJSON, fieldAccessJSON, now); err != nil {
			return fmt.Errorf("insert role scope %s.%s: %w", name, scope.Collection, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit custom role %s: %w", name, err)
	}
	return nil
}

type seedProposal struct {
	ID                  string
	SpaceID             string
	CollectionID        string
	EntryID             string
	TargetType          string
	Title               string
	Note                string
	Status              string
	ProposedStatus      string
	ProposedLocale      string
	ProposedCommentMode string
	ProposedScheduledAt *time.Time
	Data                map[string]any
	BaseData            map[string]any
	BaseEntryVersion    int
	BaseEntryUpdatedAt  time.Time
	CreatedBy           string
	SubmittedBy         string
	SubmittedAt         *time.Time
	DecidedBy           string
	DecidedAt           *time.Time
	RejectionReason     string
	MergedEntryVersion  *int
	CreatedAt           time.Time
	UpdatedAt           time.Time
	Events              []seedProposalEvent
}

type seedProposalEvent struct {
	ID          string
	ActorUserID string
	FromStatus  string
	ToStatus    string
	Note        string
	CreatedAt   time.Time
}

func (s *Service) upsertSeedProposal(ctx context.Context, proposal seedProposal) error {
	targetType := strings.TrimSpace(proposal.TargetType)
	if targetType == "" {
		targetType = "existing_entry"
	}
	proposedStatus := strings.TrimSpace(proposal.ProposedStatus)
	if proposedStatus == "" {
		proposedStatus = "draft"
	}
	proposedLocale := strings.TrimSpace(strings.ToLower(proposal.ProposedLocale))
	if proposedLocale == "" {
		proposedLocale = "en"
	}
	proposedCommentMode := strings.TrimSpace(proposal.ProposedCommentMode)
	if proposedCommentMode == "" {
		proposedCommentMode = "inherit"
	}
	dataJSON, err := json.Marshal(proposal.Data)
	if err != nil {
		return fmt.Errorf("marshal proposal %s: %w", proposal.ID, err)
	}
	baseData := proposal.BaseData
	if baseData == nil {
		baseData = proposal.Data
	}
	baseDataJSON, err := json.Marshal(baseData)
	if err != nil {
		return fmt.Errorf("marshal proposal base %s: %w", proposal.ID, err)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin seed proposal %s: %w", proposal.ID, err)
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `
INSERT INTO entry_proposals (
  id, space_id, collection_id, entry_id, target_type, title, note, status, proposed_status, proposed_locale, proposed_scheduled_at, proposed_comment_mode, data, base_data, base_entry_version, base_entry_updated_at,
  created_by, submitted_by, submitted_at, decided_by, decided_at, rejection_reason, merged_entry_version, created_at, updated_at
)
VALUES ($1, $2, $3, NULLIF($4, ''), $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, NULLIF($17, ''), NULLIF($18, ''), $19, NULLIF($20, ''), $21, $22, $23, $24, $25)
ON CONFLICT (id) DO UPDATE SET
  entry_id = EXCLUDED.entry_id,
  target_type = EXCLUDED.target_type,
  title = EXCLUDED.title,
  note = EXCLUDED.note,
  status = EXCLUDED.status,
  proposed_status = EXCLUDED.proposed_status,
  proposed_locale = EXCLUDED.proposed_locale,
  proposed_scheduled_at = EXCLUDED.proposed_scheduled_at,
  proposed_comment_mode = EXCLUDED.proposed_comment_mode,
  data = EXCLUDED.data,
  base_data = EXCLUDED.base_data,
  base_entry_version = EXCLUDED.base_entry_version,
  base_entry_updated_at = EXCLUDED.base_entry_updated_at,
  created_by = EXCLUDED.created_by,
  submitted_by = EXCLUDED.submitted_by,
  submitted_at = EXCLUDED.submitted_at,
  decided_by = EXCLUDED.decided_by,
  decided_at = EXCLUDED.decided_at,
  rejection_reason = EXCLUDED.rejection_reason,
  merged_entry_version = EXCLUDED.merged_entry_version,
  created_at = EXCLUDED.created_at,
  updated_at = EXCLUDED.updated_at;
`, proposal.ID, proposal.SpaceID, proposal.CollectionID, proposal.EntryID, targetType, proposal.Title, proposal.Note, proposal.Status, proposedStatus, proposedLocale, proposal.ProposedScheduledAt, proposedCommentMode, dataJSON, baseDataJSON, proposal.BaseEntryVersion, proposal.BaseEntryUpdatedAt, proposal.CreatedBy, proposal.SubmittedBy, proposal.SubmittedAt, proposal.DecidedBy, proposal.DecidedAt, proposal.RejectionReason, proposal.MergedEntryVersion, proposal.CreatedAt, proposal.UpdatedAt); err != nil {
		return fmt.Errorf("upsert seed proposal %s: %w", proposal.ID, err)
	}
	if _, err := tx.ExecContext(ctx, `
DELETE FROM entry_proposal_events
WHERE proposal_id = $1;
`, proposal.ID); err != nil {
		return fmt.Errorf("clear proposal events %s: %w", proposal.ID, err)
	}
	for _, event := range proposal.Events {
		if _, err := tx.ExecContext(ctx, `
INSERT INTO entry_proposal_events (id, proposal_id, entry_id, space_id, collection_id, actor_user_id, from_status, to_status, note, created_at)
VALUES ($1, $2, NULLIF($3, ''), $4, $5, NULLIF($6, ''), NULLIF($7, ''), $8, $9, $10);
`, event.ID, proposal.ID, proposal.EntryID, proposal.SpaceID, proposal.CollectionID, event.ActorUserID, event.FromStatus, event.ToStatus, event.Note, event.CreatedAt); err != nil {
			return fmt.Errorf("insert proposal event %s: %w", event.ID, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit seed proposal %s: %w", proposal.ID, err)
	}
	return nil
}

func timePtr(value time.Time) *time.Time {
	return &value
}

func (s *Service) upsertDemoOrganization(ctx context.Context, now time.Time) (string, error) {
	const (
		organizationID   = "org_johns_kitchen_media"
		organizationSlug = "johns-kitchen-media"
	)
	_, err := s.db.ExecContext(ctx, `
INSERT INTO organizations (id, slug, name, description, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $5)
ON CONFLICT (slug) DO UPDATE
SET name = EXCLUDED.name,
    description = EXCLUDED.description,
    updated_at = EXCLUDED.updated_at;
`, organizationID, organizationSlug, "John's Kitchen Media", "Production editorial organization for the migrated John's Kitchen publication.", now)
	if err != nil {
		return "", fmt.Errorf("upsert seed organization: %w", err)
	}
	return organizationID, nil
}

func (s *Service) upsertOwnerUser(ctx context.Context, organizationID string, now time.Time) (string, error) {
	return s.upsertUser(ctx, organizationID, "john@example.com", "John Cook", true, now)
}

func (s *Service) upsertUser(ctx context.Context, organizationID, email, name string, isOwner bool, now time.Time) (string, error) {
	passwordHash, passwordAlgo, err := auth.NewPasswordHasher().Hash("devpassword123")
	if err != nil {
		return "", fmt.Errorf("hash seed password: %w", err)
	}

	var userID string
	err = s.db.QueryRowContext(ctx, `
INSERT INTO users (id, organization_id, email, password_hash, password_algo, name, is_owner, email_verified, mfa_enabled, created_at, updated_at, last_login_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, TRUE, FALSE, $8, $8, $8)
ON CONFLICT (organization_id, email) DO UPDATE
SET password_hash = EXCLUDED.password_hash,
    password_algo = EXCLUDED.password_algo,
    name = EXCLUDED.name,
    is_owner = EXCLUDED.is_owner,
    email_verified = TRUE,
    updated_at = EXCLUDED.updated_at
RETURNING id;
`, seedID("usr", organizationID+":"+email), organizationID, email, passwordHash, passwordAlgo, name, isOwner, now).Scan(&userID)
	if err != nil {
		return "", fmt.Errorf("upsert seed user %s: %w", email, err)
	}
	return userID, nil
}

func (s *Service) upsertAuthSettings(ctx context.Context, organizationID string, now time.Time) error {
	_, err := s.db.ExecContext(ctx, `
INSERT INTO auth_settings (id, organization_id, session_ttl_hours, password_min_length, require_uppercase, require_numbers, require_special, updated_at)
VALUES ($1, $2, 336, 12, TRUE, TRUE, TRUE, $3)
ON CONFLICT (organization_id) DO UPDATE
SET session_ttl_hours = EXCLUDED.session_ttl_hours,
    password_min_length = EXCLUDED.password_min_length,
    require_uppercase = EXCLUDED.require_uppercase,
    require_numbers = EXCLUDED.require_numbers,
    require_special = EXCLUDED.require_special,
    updated_at = EXCLUDED.updated_at;
`, seedID("ast", organizationID+":auth-settings"), organizationID, now)
	if err != nil {
		return fmt.Errorf("upsert seed auth settings: %w", err)
	}
	return nil
}

func (s *Service) upsertOAuthProviders(ctx context.Context, organizationID string, now time.Time) error {
	providers := []struct {
		provider     string
		enabled      bool
		clientID     string
		issuerURL    string
		discoveryURL string
	}{
		{provider: "google", enabled: false, clientID: "seed-google-client-id.apps.googleusercontent.com"},
		{provider: "github", enabled: false, clientID: "Iv1.seedGithubClient"},
		{provider: "oidc", enabled: false, clientID: "johns-kitchen-editorial", issuerURL: "https://accounts.example.com", discoveryURL: "https://accounts.example.com/.well-known/openid-configuration"},
	}
	for _, provider := range providers {
		_, err := s.db.ExecContext(ctx, `
INSERT INTO oauth_providers (organization_id, provider, enabled, client_id, client_secret_ciphertext, issuer_url, discovery_url, updated_at)
VALUES ($1, $2, $3, $4, '', $5, $6, $7)
ON CONFLICT (organization_id, provider) DO UPDATE
SET enabled = EXCLUDED.enabled,
    client_id = EXCLUDED.client_id,
    issuer_url = EXCLUDED.issuer_url,
    discovery_url = EXCLUDED.discovery_url,
    updated_at = EXCLUDED.updated_at;
`, organizationID, provider.provider, provider.enabled, provider.clientID, provider.issuerURL, provider.discoveryURL, now)
		if err != nil {
			return fmt.Errorf("upsert seed oauth provider %s: %w", provider.provider, err)
		}
	}
	return nil
}

func (s *Service) upsertJohnsKitchenSpace(ctx context.Context, organizationID, userID string, now time.Time) (string, error) {
	siteJSON, err := json.Marshal(schema.DefaultSiteSettings("John's Kitchen"))
	if err != nil {
		return "", fmt.Errorf("marshal default site settings: %w", err)
	}

	var spaceID string
	err = s.db.QueryRowContext(ctx, `
INSERT INTO spaces (id, organization_id, name, slug, description, created_by, created_at, updated_at, site_settings)
VALUES ($1, $2, $3, $4, $5, $6, $7, $7, $8)
ON CONFLICT (slug) DO UPDATE
SET name = EXCLUDED.name,
    description = EXCLUDED.description,
    organization_id = EXCLUDED.organization_id,
    updated_at = EXCLUDED.updated_at
RETURNING id;
`, seedID("spc", "johns-kitchen"), organizationID, "John's Kitchen", "johns-kitchen", "A migrated production-style food publication seeded to exercise Dhi's platform features.", userID, now, siteJSON).Scan(&spaceID)
	if err != nil {
		return "", fmt.Errorf("upsert seed space: %w", err)
	}

	if _, err := s.db.ExecContext(ctx, `
INSERT INTO space_members (user_id, space_id, role, joined_at)
VALUES ($1, $2, 'owner', $3)
ON CONFLICT (user_id, space_id) DO UPDATE SET role = EXCLUDED.role;
`, userID, spaceID, now); err != nil {
		return "", fmt.Errorf("upsert seed space membership: %w", err)
	}

	return spaceID, nil
}

func (s *Service) upsertSpaceExtensions(ctx context.Context, spaceID string, now time.Time) error {
	extensions := []struct {
		key      string
		version  string
		settings map[string]any
	}{
		{key: "studio-field-kit", version: "1.0.0", settings: map[string]any{"preset": "editorial"}},
		{key: "editor-blocks-pack", version: "1.0.0", settings: map[string]any{"preset": "magazine"}},
		{key: "notification-integrations", version: "1.0.0", settings: map[string]any{"channel": "editorial-alerts"}},
	}
	for _, extension := range extensions {
		settingsJSON, err := json.Marshal(extension.settings)
		if err != nil {
			return fmt.Errorf("marshal seed extension settings %s: %w", extension.key, err)
		}
		if _, err := s.db.ExecContext(ctx, `
INSERT INTO space_extensions (space_id, extension_key, enabled, installed_version, settings, installed_at, updated_at)
VALUES ($1, $2, TRUE, $3, $4, $5, $5)
ON CONFLICT (space_id, extension_key) DO UPDATE
SET enabled = EXCLUDED.enabled,
    installed_version = EXCLUDED.installed_version,
    settings = EXCLUDED.settings,
    updated_at = EXCLUDED.updated_at;
`, spaceID, extension.key, extension.version, settingsJSON, now); err != nil {
			return fmt.Errorf("upsert seed extension %s: %w", extension.key, err)
		}
	}
	return nil
}

func (s *Service) upsertCollection(ctx context.Context, userID, spaceID string, now time.Time, name, label string, schemaDef schema.CollectionSchema, settings schema.CollectionSettings) (string, error) {
	schemaJSON, err := json.Marshal(schemaDef)
	if err != nil {
		return "", fmt.Errorf("marshal seed collection schema %s: %w", name, err)
	}
	settingsJSON, err := json.Marshal(settings)
	if err != nil {
		return "", fmt.Errorf("marshal seed collection settings %s: %w", name, err)
	}

	var collectionID string
	err = s.db.QueryRowContext(ctx, `
INSERT INTO collections (id, space_id, name, label, schema, settings, created_by, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $8)
ON CONFLICT (space_id, name) DO UPDATE
SET label = EXCLUDED.label,
    schema = EXCLUDED.schema,
    settings = EXCLUDED.settings,
    updated_at = EXCLUDED.updated_at
RETURNING id;
`, seedID("col", "johns-kitchen:"+name), spaceID, name, label, schemaJSON, settingsJSON, userID, now).Scan(&collectionID)
	if err != nil {
		return "", fmt.Errorf("upsert seed collection %s: %w", name, err)
	}
	return collectionID, nil
}

func (s *Service) upsertSiteSettings(ctx context.Context, spaceID string, now time.Time) error {
	settings, err := schema.ValidateSiteSettings(schema.SiteSettings{
		SiteName:     "John's Kitchen",
		Tagline:      "A migrated food publication for weeknight dinners, pantry essays, and seasonal notes.",
		PostsPerPage: 6,
		Collections: schema.SiteCollections{
			Posts: "posts",
			Pages: "pages",
			Links: "links",
		},
		Navigation: []schema.NavigationItem{
			{Label: "Home", URL: "/"},
			{Label: "Blog", URL: "/blog"},
			{Label: "About", URL: "/about"},
			{Label: "Contact", URL: "/contact"},
			{Label: "Links", URL: "/links"},
		},
		SEO: schema.SiteSEO{
			TitleSuffix: "John's Kitchen",
			Description: "John's Kitchen runs on Dhi with localized recipes, comments, forms, automation, and editorial collaboration.",
		},
		Theme: schema.SiteTheme{
			Key: "default",
			Settings: map[string]any{
				"accent_color":                "#8c4b2f",
				"show_sidebar":                true,
				"footer_text":                 "Migrated to Dhi. Seeded for local development.",
				"comments_layout":             "split",
				"comments_show_count":         true,
				"comments_eyebrow":            "Community notes",
				"comments_title":              "Reader comments",
				"comments_empty_title":        "No approved comments yet",
				"comments_empty_body":         "This migrated article is ready for the first thoughtful reply.",
				"comments_form_eyebrow":       "Join the conversation",
				"comments_form_title":         "Leave a comment",
				"comments_submit_label":       "Post comment",
				"comments_reply_label":        "Reply",
				"comments_cancel_reply_label": "Cancel reply",
				"comments_closed_title":       "Comments are closed",
				"comments_success_pending":    "Comment submitted. It will appear once approved by the editorial team.",
				"comments_success_approved":   "Comment posted successfully.",
			},
		},
		Email: schema.SiteEmail{
			FromName:     "John's Kitchen",
			FromEmail:    "hello@johnskitchen.example",
			ReplyToEmail: "editorial@johnskitchen.example",
			FooterText:   "John's Kitchen on Dhi",
			FooterHTML:   "<p>John's Kitchen on Dhi</p>",
		},
		Localization: schema.LocalizationConfig{
			Enabled:       true,
			DefaultLocale: "en",
			Locales: []schema.LocaleInfo{
				{Code: "en", Label: "English", Direction: "ltr"},
				{Code: "es", Label: "Español", Direction: "ltr"},
				{Code: "ar", Label: "العربية", Direction: "rtl"},
			},
		},
		Collaboration: schema.CollaborationConfig{
			RealtimeEnabled:  true,
			PresenceEnabled:  true,
			ActivityEnabled:  true,
			EntryLockingMode: "soft_warning",
			LeaseTimeoutSecs: 300,
			IdleTimeoutSecs:  60,
		},
		Comments: schema.CommentPolicy{
			Enabled:                  true,
			ModerationMode:           "premoderated",
			RepliesEnabled:           true,
			MaxNestingDepth:          3,
			AnonymousAllowed:         false,
			EmailRequired:            true,
			RateLimit:                "standard",
			MaxLinks:                 2,
			SpamCheckEnabled:         true,
			CloseAfterDays:           0,
			RequireLogin:             false,
			PublishedOnly:            true,
			EmitAutomationEvents:     true,
			NotificationEmailEnabled: true,
		},
	}, schema.DefaultSiteSettings("John's Kitchen"))
	if err != nil {
		return fmt.Errorf("validate seed site settings: %w", err)
	}

	siteJSON, err := json.Marshal(settings)
	if err != nil {
		return fmt.Errorf("marshal seed site settings: %w", err)
	}

	if _, err := s.db.ExecContext(ctx, `
UPDATE spaces
SET site_settings = $2, updated_at = $3
WHERE id = $1;
`, spaceID, siteJSON, now); err != nil {
		return fmt.Errorf("update seed site settings: %w", err)
	}
	return nil
}

func (s *Service) upsertDemoAPIKey(ctx context.Context, userID, spaceID string, now time.Time) error {
	collectionsJSON, err := json.Marshal([]string{"authors", "posts", "pages", "links", "contact_requests"})
	if err != nil {
		return fmt.Errorf("marshal seed api key collections: %w", err)
	}
	_, err = s.db.ExecContext(ctx, `
INSERT INTO api_keys (id, space_id, name, token_hash, role, read_only, allowed_collections, created_by, last_used_at, expires_at, revoked_at, created_at)
VALUES ($1, $2, $3, $4, $5, TRUE, $6, $7, NULL, NULL, NULL, $8)
ON CONFLICT (token_hash) DO UPDATE
SET name = EXCLUDED.name,
    role = EXCLUDED.role,
    read_only = EXCLUDED.read_only,
    allowed_collections = EXCLUDED.allowed_collections,
    created_by = EXCLUDED.created_by,
    revoked_at = NULL;
`, seedID("key", "johns-kitchen:demo-api-key"), spaceID, "Seed read-only key", hashSeedToken("sk_dhi_johns_kitchen_demo_readonly"), permissions.RoleViewer, collectionsJSON, userID, now)
	if err != nil {
		return fmt.Errorf("upsert seed api key: %w", err)
	}
	return nil
}

func (s *Service) upsertEntry(ctx context.Context, userID, spaceID, collectionID string, now time.Time, slug string, data map[string]any) error {
	return s.upsertLocalizedEntry(ctx, userID, spaceID, collectionID, now, slug, "en", seedEntryID(collectionID, slug), data)
}

func (s *Service) upsertLocalizedEntry(ctx context.Context, userID, spaceID, collectionID string, now time.Time, slug, locale, translationKey string, data map[string]any) error {
	return s.upsertLocalizedVersionedEntry(ctx, userID, spaceID, collectionID, now, slug, locale, translationKey, []seedEntryVersion{{Data: data, CreatedAt: now}})
}

type seedEntryVersion struct {
	Data        map[string]any
	Status      string
	CommentMode string
	ScheduledAt *time.Time
	PublishedAt *time.Time
	CreatedAt   time.Time
}

func (s *Service) upsertVersionedEntry(ctx context.Context, userID, spaceID, collectionID string, now time.Time, slug string, versions []seedEntryVersion) error {
	return s.upsertLocalizedVersionedEntry(ctx, userID, spaceID, collectionID, now, slug, "en", seedEntryID(collectionID, slug), versions)
}

func (s *Service) upsertLocalizedVersionedEntry(ctx context.Context, userID, spaceID, collectionID string, now time.Time, slug, locale, translationKey string, versions []seedEntryVersion) error {
	if len(versions) == 0 {
		return fmt.Errorf("seed entry %s requires at least one version", slug)
	}
	locale = strings.TrimSpace(strings.ToLower(locale))
	if locale == "" {
		locale = "en"
	}
	if strings.TrimSpace(translationKey) == "" {
		translationKey = seedEntryID(collectionID, slug)
	}

	latest := versions[len(versions)-1]
	if latest.CreatedAt.IsZero() {
		latest.CreatedAt = now
	}
	status := strings.TrimSpace(latest.Status)
	if status == "" {
		status = "published"
	}
	commentMode := strings.TrimSpace(latest.CommentMode)
	if commentMode == "" {
		commentMode = "inherit"
	}

	dataJSON, err := json.Marshal(latest.Data)
	if err != nil {
		return fmt.Errorf("marshal seed entry %s: %w", slug, err)
	}

	var publishedAt *time.Time
	if latest.PublishedAt != nil {
		publishedAt = latest.PublishedAt
	} else if status == "published" {
		when := latest.CreatedAt
		if when.IsZero() {
			when = now
		}
		publishedAt = &when
	}
	entryID := seedEntryIDForLocale(collectionID, slug, locale)
	_, err = s.db.ExecContext(ctx, `
INSERT INTO entries (id, space_id, collection_id, translation_key, data, status, locale, slug, created_by, updated_by, scheduled_at, published_at, current_version, comment_mode, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $9, $10, $11, $12, $13, $14, $15)
ON CONFLICT (space_id, collection_id, slug, locale) DO UPDATE
SET data = EXCLUDED.data,
    translation_key = EXCLUDED.translation_key,
    status = EXCLUDED.status,
    updated_by = EXCLUDED.updated_by,
    scheduled_at = EXCLUDED.scheduled_at,
    published_at = EXCLUDED.published_at,
    current_version = EXCLUDED.current_version,
    comment_mode = EXCLUDED.comment_mode,
    updated_at = EXCLUDED.updated_at;
`, entryID, spaceID, collectionID, translationKey, dataJSON, status, locale, slug, userID, latest.ScheduledAt, publishedAt, len(versions), commentMode, versions[0].CreatedAt, latest.CreatedAt)
	if err != nil {
		return fmt.Errorf("upsert seed entry %s: %w", slug, err)
	}
	if err := s.upsertSeedTranslationGroup(ctx, spaceID, collectionID, translationKey, locale, entryID, versions[0].CreatedAt); err != nil {
		return err
	}

	if _, err := s.db.ExecContext(ctx, `DELETE FROM entry_versions WHERE entry_id = $1 AND version > $2;`, entryID, len(versions)); err != nil {
		return fmt.Errorf("prune seed entry versions %s: %w", slug, err)
	}

	for i, version := range versions {
		versionNumber := i + 1
		createdAt := version.CreatedAt
		if createdAt.IsZero() {
			createdAt = now.Add(-time.Duration(len(versions)-versionNumber) * time.Hour)
		}
		versionStatus := strings.TrimSpace(version.Status)
		if versionStatus == "" {
			versionStatus = "published"
		}
		versionCommentMode := strings.TrimSpace(version.CommentMode)
		if versionCommentMode == "" {
			versionCommentMode = "inherit"
		}
		versionPublishedAt := version.PublishedAt
		if versionPublishedAt == nil && versionStatus == "published" {
			value := createdAt
			versionPublishedAt = &value
		}

		versionDataJSON, err := json.Marshal(version.Data)
		if err != nil {
			return fmt.Errorf("marshal seed entry version %s v%d: %w", slug, versionNumber, err)
		}

		_, err = s.db.ExecContext(ctx, `
INSERT INTO entry_versions (id, entry_id, space_id, collection_id, version, translation_key, data, status, locale, slug, comment_mode, scheduled_at, published_at, created_by, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
ON CONFLICT (entry_id, version) DO UPDATE
SET data = EXCLUDED.data,
    translation_key = EXCLUDED.translation_key,
    status = EXCLUDED.status,
    slug = EXCLUDED.slug,
    comment_mode = EXCLUDED.comment_mode,
    scheduled_at = EXCLUDED.scheduled_at,
    published_at = EXCLUDED.published_at,
    created_by = EXCLUDED.created_by,
    created_at = EXCLUDED.created_at;
`, seedID("ver", fmt.Sprintf("%s:%d", entryID, versionNumber)), entryID, spaceID, collectionID, versionNumber, translationKey, versionDataJSON, versionStatus, locale, slug, versionCommentMode, version.ScheduledAt, versionPublishedAt, userID, createdAt)
		if err != nil {
			return fmt.Errorf("upsert seed entry version %s v%d: %w", slug, versionNumber, err)
		}
	}
	return nil
}

func (s *Service) upsertSeedTranslationGroup(ctx context.Context, spaceID, collectionID, translationKey, sourceLocale, entryID string, now time.Time) error {
	translationKey = strings.TrimSpace(translationKey)
	if translationKey == "" {
		return nil
	}
	sourceLocale = strings.TrimSpace(strings.ToLower(sourceLocale))
	if sourceLocale == "" {
		sourceLocale = "en"
	}
	if now.IsZero() {
		now = time.Now().UTC()
	}
	if _, err := s.db.ExecContext(ctx, `
INSERT INTO entry_translation_groups (space_id, collection_id, translation_key, source_locale, created_entry_id, created_at, updated_at)
VALUES ($1, $2, $3, $4, NULLIF($5, ''), $6, $6)
ON CONFLICT (space_id, collection_id, translation_key) DO UPDATE
SET created_entry_id = COALESCE(entry_translation_groups.created_entry_id, EXCLUDED.created_entry_id),
    updated_at = CASE WHEN entry_translation_groups.created_entry_id IS NULL THEN EXCLUDED.updated_at ELSE entry_translation_groups.updated_at END;
`, spaceID, collectionID, translationKey, sourceLocale, strings.TrimSpace(entryID), now); err != nil {
		return fmt.Errorf("upsert seed translation group %s: %w", translationKey, err)
	}
	return nil
}

func (s *Service) seedCommunications(ctx context.Context, userID, spaceID, postCollectionID, contactCollectionID string, now time.Time) error {
	postEntryID := seedEntryID(postCollectionID, "weeknight-pasta")

	subscribers := []struct {
		email string
		name  string
	}{
		{email: "mina.reader@example.com", name: "Mina Reader"},
		{email: "sam.weeknight@example.com", name: "Sam Weeknight"},
	}
	for _, subscriber := range subscribers {
		_, err := s.db.ExecContext(ctx, `
INSERT INTO subscribers (id, space_id, email, name, status, unsubscribe_token, metadata, subscribed_at, unsubscribed_at, created_at, updated_at)
VALUES ($1, $2, $3, $4, 'active', $5, '{}'::jsonb, $6, NULL, $6, $6)
ON CONFLICT (space_id, email) DO UPDATE
SET name = EXCLUDED.name,
    status = 'active',
    unsubscribe_token = EXCLUDED.unsubscribe_token,
    unsubscribed_at = NULL,
    updated_at = EXCLUDED.updated_at;
`, seedID("sub", "johns-kitchen:"+subscriber.email), spaceID, subscriber.email, subscriber.name, seedID("unt", subscriber.email), now)
		if err != nil {
			return fmt.Errorf("upsert seed subscriber %s: %w", subscriber.email, err)
		}
	}

	comments := []struct {
		key      string
		parentID string
		name     string
		email    string
		body     string
		status   string
	}{
		{key: "comment-1", name: "Rhea", email: "rhea@example.com", body: "Made this tonight and the lemon really carried it. Feels like exactly the kind of migrated evergreen post I expect to keep bookmarked.", status: "approved"},
		{key: "comment-1-reply", parentID: seedID("cmt", "johns-kitchen:comment-1"), name: "John Cook", email: "john@example.com", body: "Glad it landed well. A gluten-free pantry variation is on the list for next month.", status: "approved"},
		{key: "comment-2", name: "Omar", email: "omar@example.com", body: "Could you share a gluten-free version later?", status: "pending"},
	}
	for _, comment := range comments {
		approvedAt := any(nil)
		if comment.status == "approved" {
			approvedAt = now
		}
		_, err := s.db.ExecContext(ctx, `
INSERT INTO comments (id, space_id, entry_id, parent_id, author_name, author_email, body, status, approved_at, created_at, updated_at)
VALUES ($1, $2, $3, NULLIF($4, ''), $5, $6, $7, $8, $9, $10, $10)
ON CONFLICT (id) DO UPDATE
SET body = EXCLUDED.body,
    parent_id = EXCLUDED.parent_id,
    status = EXCLUDED.status,
    approved_at = EXCLUDED.approved_at,
    updated_at = EXCLUDED.updated_at;
`, seedID("cmt", "johns-kitchen:"+comment.key), spaceID, postEntryID, comment.parentID, comment.name, comment.email, comment.body, comment.status, approvedAt, now)
		if err != nil {
			return fmt.Errorf("upsert seed comment %s: %w", comment.key, err)
		}
	}

	submissionEntries := []struct {
		slug      string
		status    string
		submitted time.Time
		data      map[string]any
	}{
		{
			slug:      "studio-partnership-inquiry",
			status:    "new",
			submitted: now.Add(-18 * time.Hour),
			data: map[string]any{
				"name":                    "Mina Alvarez",
				"email":                   "mina@studioalvarez.example",
				"company":                 "Studio Alvarez",
				"topic":                   "Sponsorship",
				"budget_range":            "$5k - $15k",
				"message":                 "We'd love to sponsor the summer pantry series and pair it with short-form video edits.",
				"subscribe_to_newsletter": true,
			},
		},
		{
			slug:      "press-request-weeknight-pasta",
			status:    "reviewed",
			submitted: now.Add(-6 * time.Hour),
			data: map[string]any{
				"name":                    "Samir Patel",
				"email":                   "samir@weekdaytable.example",
				"company":                 "Weekday Table",
				"topic":                   "Press",
				"budget_range":            "Under $2k",
				"message":                 "Requesting a short interview about migrating evergreen blog content into Dhi.",
				"subscribe_to_newsletter": false,
			},
		},
	}
	for _, submission := range submissionEntries {
		if err := s.upsertVersionedEntry(ctx, userID, spaceID, contactCollectionID, now, submission.slug, []seedEntryVersion{{
			Data:        submission.data,
			Status:      submission.status,
			CommentMode: "disabled",
			CreatedAt:   submission.submitted,
		}}); err != nil {
			return err
		}
		entryID := seedEntryID(contactCollectionID, submission.slug)
		if _, err := s.db.ExecContext(ctx, `
INSERT INTO form_submissions (entry_id, space_id, collection_id, submitted_ip, submitted_user_agent, submitted_at)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (entry_id) DO UPDATE
SET submitted_ip = EXCLUDED.submitted_ip,
    submitted_user_agent = EXCLUDED.submitted_user_agent,
    submitted_at = EXCLUDED.submitted_at;
`, entryID, spaceID, contactCollectionID, "203.0.113.14", "Mozilla/5.0 Seeded Contact Submission", submission.submitted); err != nil {
			return fmt.Errorf("upsert seed form submission %s: %w", submission.slug, err)
		}
	}
	return nil
}

func (s *Service) seedAutomation(ctx context.Context, spaceID string, now time.Time) error {
	webhookEventsJSON, _ := json.Marshal([]string{"entry.published", "comment.created", "form.submission.created"})
	webhookHeadersJSON, _ := json.Marshal(map[string]any{"X-Dhi-Demo": "true"})
	_, err := s.db.ExecContext(ctx, `
INSERT INTO webhooks (id, space_id, name, url, events, secret, headers, enabled, retry_count, last_triggered, last_status, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, TRUE, 3, NULL, '', $8, $8)
ON CONFLICT (id) DO UPDATE
SET name = EXCLUDED.name,
    url = EXCLUDED.url,
    events = EXCLUDED.events,
    secret = EXCLUDED.secret,
    headers = EXCLUDED.headers,
    enabled = EXCLUDED.enabled,
    retry_count = EXCLUDED.retry_count,
    updated_at = EXCLUDED.updated_at;
`, seedID("whk", "johns-kitchen:demo-webhook"), spaceID, "Demo webhook", "https://example.com/dhi-webhook", webhookEventsJSON, "demo-secret", webhookHeadersJSON, now)
	if err != nil {
		return fmt.Errorf("upsert seed webhook: %w", err)
	}

	eventTriggerJSON, _ := json.Marshal(map[string]any{"event": "entry.published"})
	eventStepsJSON, _ := json.Marshal([]map[string]any{
		{"type": "log", "label": "Log publish event", "config": map[string]any{"message": "Published {{entry.slug}}"}},
		{"type": "slack_webhook", "label": "Editorial Slack ping", "config": map[string]any{"url": "https://hooks.slack.com/services/T000/B000/seed-demo", "body": "{\"text\":\"Published {{entry.slug}} on John's Kitchen\"}"}},
	})
	_, err = s.db.ExecContext(ctx, `
INSERT INTO flows (id, space_id, name, trigger_type, trigger_config, steps, enabled, last_run, run_count, next_run_at, created_at, updated_at)
VALUES ($1, $2, $3, 'event', $4, $5, TRUE, NULL, 0, NULL, $6, $6)
ON CONFLICT (id) DO UPDATE
SET name = EXCLUDED.name,
    trigger_config = EXCLUDED.trigger_config,
    steps = EXCLUDED.steps,
    enabled = EXCLUDED.enabled,
    updated_at = EXCLUDED.updated_at;
`, seedID("flw", "johns-kitchen:publish-flow"), spaceID, "On publish log", eventTriggerJSON, eventStepsJSON, now)
	if err != nil {
		return fmt.Errorf("upsert seed event flow: %w", err)
	}

	commentTriggerJSON, _ := json.Marshal(map[string]any{"event": "comment.created"})
	commentStepsJSON, _ := json.Marshal([]map[string]any{
		{"type": "log", "label": "Log comment event", "config": map[string]any{"message": "New comment on {{entry}}"}},
		{"type": "discord_webhook", "label": "Community queue alert", "config": map[string]any{"url": "https://discord.com/api/webhooks/seed/demo", "body": "{\"content\":\"New public comment submitted for moderation.\"}"}},
	})
	_, err = s.db.ExecContext(ctx, `
INSERT INTO flows (id, space_id, name, trigger_type, trigger_config, steps, enabled, last_run, run_count, next_run_at, created_at, updated_at)
VALUES ($1, $2, $3, 'event', $4, $5, TRUE, NULL, 0, NULL, $6, $6)
ON CONFLICT (id) DO UPDATE
SET name = EXCLUDED.name,
    trigger_config = EXCLUDED.trigger_config,
    steps = EXCLUDED.steps,
    enabled = EXCLUDED.enabled,
    updated_at = EXCLUDED.updated_at;
`, seedID("flw", "johns-kitchen:comment-flow"), spaceID, "On comment submission", commentTriggerJSON, commentStepsJSON, now)
	if err != nil {
		return fmt.Errorf("upsert seed comment flow: %w", err)
	}

	scheduleTriggerJSON, _ := json.Marshal(map[string]any{"cron": "*/30 * * * *"})
	scheduleStepsJSON, _ := json.Marshal([]map[string]any{
		{"type": "log", "label": "Scheduled heartbeat", "config": map[string]any{"message": "Editorial heartbeat"}},
	})
	nextRun := now.Add(30 * time.Minute).Truncate(time.Minute)
	_, err = s.db.ExecContext(ctx, `
INSERT INTO flows (id, space_id, name, trigger_type, trigger_config, steps, enabled, last_run, run_count, next_run_at, created_at, updated_at)
VALUES ($1, $2, $3, 'schedule', $4, $5, TRUE, NULL, 0, $6, $7, $7)
ON CONFLICT (id) DO UPDATE
SET name = EXCLUDED.name,
    trigger_config = EXCLUDED.trigger_config,
    steps = EXCLUDED.steps,
    enabled = EXCLUDED.enabled,
    next_run_at = EXCLUDED.next_run_at,
    updated_at = EXCLUDED.updated_at;
`, seedID("flw", "johns-kitchen:schedule-flow"), spaceID, "Half-hour heartbeat", scheduleTriggerJSON, scheduleStepsJSON, nextRun, now)
	if err != nil {
		return fmt.Errorf("upsert seed schedule flow: %w", err)
	}
	return nil
}

func seedID(prefix, key string) string {
	sum := sha1.Sum([]byte(key))
	return prefix + "_" + hex.EncodeToString(sum[:12])
}

func hashSeedToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func seedDocument(nodes ...map[string]any) (map[string]any, error) {
	children := make([]any, 0, len(nodes))
	for _, node := range nodes {
		children = append(children, node)
	}
	normalized, _, err := document.NormalizeValue(map[string]any{
		"type":     "doc",
		"version":  document.CurrentVersion,
		"children": children,
	}, seedEditorialAllowedNodes)
	if err != nil {
		return nil, err
	}
	return normalized, nil
}

func seedHeading(text string, level int) map[string]any {
	return map[string]any{
		"type": "heading",
		"attrs": map[string]any{
			"level": level,
		},
		"children": []any{seedTextNode(text)},
	}
}

func seedParagraph(text string) map[string]any {
	return map[string]any{
		"type":     "paragraph",
		"children": []any{seedTextNode(text)},
	}
}

func seedQuote(text, citation string) map[string]any {
	return map[string]any{
		"type": "quote",
		"attrs": map[string]any{
			"citation": citation,
		},
		"children": []any{seedTextNode(text)},
	}
}

func seedCode(code, language string) map[string]any {
	return map[string]any{
		"type": "code",
		"attrs": map[string]any{
			"language": language,
		},
		"children": []any{seedTextNode(code)},
	}
}

func seedDivider() map[string]any {
	return map[string]any{
		"type": "divider",
	}
}

func seedImage(assetID, alt, caption string) map[string]any {
	return map[string]any{
		"type": "image",
		"attrs": map[string]any{
			"asset_id": assetID,
			"alt":      alt,
			"caption":  caption,
		},
	}
}

func seedCallout(tone, title, body string) map[string]any {
	return map[string]any{
		"type": "callout",
		"attrs": map[string]any{
			"tone":  tone,
			"title": title,
			"body":  body,
		},
	}
}

func seedButton(label, url, variant string) map[string]any {
	return map[string]any{
		"type": "button",
		"attrs": map[string]any{
			"label":   label,
			"url":     url,
			"variant": variant,
		},
	}
}

func seedList(style string, items []string, checked []bool) map[string]any {
	children := make([]any, 0, len(items))
	for index, item := range items {
		attrs := map[string]any{}
		if style == "checklist" {
			attrs["checked"] = index < len(checked) && checked[index]
		}
		children = append(children, map[string]any{
			"type":     "listItem",
			"attrs":    attrs,
			"children": []any{seedParagraph(item)},
		})
	}
	return map[string]any{
		"type": "list",
		"attrs": map[string]any{
			"style": style,
		},
		"children": children,
	}
}

func seedTable(hasHeader bool, rows [][]string) map[string]any {
	tableRows := make([]any, 0, len(rows))
	for rowIndex, row := range rows {
		cells := make([]any, 0, len(row))
		for cellIndex, cell := range row {
			cells = append(cells, map[string]any{
				"id":       fmt.Sprintf("seed-cell-%d-%d", rowIndex+1, cellIndex+1),
				"type":     "tableCell",
				"children": []any{seedParagraph(cell)},
			})
		}
		tableRows = append(tableRows, map[string]any{
			"id":       fmt.Sprintf("seed-row-%d", rowIndex+1),
			"type":     "tableRow",
			"children": cells,
		})
	}
	return map[string]any{
		"type": "table",
		"attrs": map[string]any{
			"has_header": hasHeader,
		},
		"children": tableRows,
	}
}

func seedGrid(columns ...[]map[string]any) map[string]any {
	gridColumns := make([]any, 0, len(columns))
	for index, column := range columns {
		children := make([]any, 0, len(column))
		for _, child := range column {
			children = append(children, child)
		}
		gridColumns = append(gridColumns, map[string]any{
			"id":       fmt.Sprintf("seed-grid-column-%d", index+1),
			"type":     "gridColumn",
			"children": children,
		})
	}
	return map[string]any{
		"type":     "grid",
		"children": gridColumns,
	}
}

func seedTextNode(text string) map[string]any {
	return map[string]any{
		"type": "text",
		"text": text,
	}
}

func (s *Service) replaceEntryRelations(ctx context.Context, spaceID, collectionID, slug string, relations map[string]string) error {
	return s.replaceEntryRelationsForLocale(ctx, spaceID, collectionID, slug, "en", relations)
}

func (s *Service) replaceEntryRelationsForLocale(ctx context.Context, spaceID, collectionID, slug, locale string, relations map[string]string) error {
	entryID := seedEntryIDForLocale(collectionID, slug, locale)
	if _, err := s.db.ExecContext(ctx, `DELETE FROM relations WHERE source_entry_id = $1;`, entryID); err != nil {
		return fmt.Errorf("clear seed relations for %s: %w", slug, err)
	}

	order := 0
	for fieldName, targetEntryID := range relations {
		if strings.TrimSpace(targetEntryID) == "" {
			continue
		}
		_, err := s.db.ExecContext(ctx, `
INSERT INTO relations (id, space_id, source_entry_id, target_entry_id, field_name, sort_order)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (id) DO UPDATE
SET target_entry_id = EXCLUDED.target_entry_id,
    field_name = EXCLUDED.field_name,
    sort_order = EXCLUDED.sort_order;
`, seedID("rel", fmt.Sprintf("%s:%s:%s", entryID, fieldName, targetEntryID)), spaceID, entryID, targetEntryID, fieldName, order)
		if err != nil {
			return fmt.Errorf("upsert seed relation %s.%s: %w", slug, fieldName, err)
		}
		order++
	}
	return nil
}

func (s *Service) upsertDemoAsset(ctx context.Context, userID, spaceID string, now time.Time, spaceSlug, originalName, contentType, content string) (string, error) {
	assetID := seedID("ast", "johns-kitchen:"+originalName)
	filename := fmt.Sprintf("%s-%s", assetID, originalName)
	storagePath := filepath.Join(spaceSlug, assetID, filename)
	absolutePath := filepath.Join(s.assetsLocalDir, storagePath)

	if err := os.MkdirAll(filepath.Dir(absolutePath), 0o755); err != nil {
		return "", fmt.Errorf("create seed asset dir %s: %w", originalName, err)
	}
	if err := os.WriteFile(absolutePath, []byte(content), 0o644); err != nil {
		return "", fmt.Errorf("write seed asset %s: %w", originalName, err)
	}

	_, err := s.db.ExecContext(ctx, `
INSERT INTO assets (id, space_id, filename, original_name, storage_path, content_type, size_bytes, width, height, created_by, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, NULL, NULL, $8, $9)
ON CONFLICT (id) DO UPDATE
SET filename = EXCLUDED.filename,
    original_name = EXCLUDED.original_name,
    storage_path = EXCLUDED.storage_path,
    content_type = EXCLUDED.content_type,
    size_bytes = EXCLUDED.size_bytes,
    created_by = EXCLUDED.created_by,
    created_at = EXCLUDED.created_at;
`, assetID, spaceID, filename, originalName, storagePath, contentType, len(content), userID, now)
	if err != nil {
		return "", fmt.Errorf("upsert seed asset %s: %w", originalName, err)
	}
	return assetID, nil
}

func seedEntryID(collectionID, slug string) string {
	return seedEntryIDForLocale(collectionID, slug, "en")
}

func seedEntryIDForLocale(collectionID, slug, locale string) string {
	locale = strings.TrimSpace(strings.ToLower(locale))
	if locale == "" || locale == "en" {
		return seedID("ent", fmt.Sprintf("%s:%s", collectionID, slug))
	}
	return seedID("ent", fmt.Sprintf("%s:%s:%s", collectionID, slug, locale))
}

func demoSVG(title, accent, background string) string {
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="1200" height="800" viewBox="0 0 1200 800" role="img" aria-label="%s">
  <rect width="1200" height="800" rx="48" fill="%s"/>
  <circle cx="910" cy="180" r="120" fill="%s" opacity="0.18"/>
  <circle cx="260" cy="620" r="180" fill="%s" opacity="0.14"/>
  <rect x="120" y="160" width="960" height="480" rx="40" fill="#ffffff" opacity="0.82"/>
  <text x="180" y="390" fill="#171717" font-family="Inter, Arial, sans-serif" font-size="64" font-weight="700">%s</text>
  <text x="180" y="470" fill="#525252" font-family="Inter, Arial, sans-serif" font-size="28">Seeded demo media asset</text>
</svg>`, title, background, accent, accent, title)
}

func demoAvatarSVG(initials, background, foreground string) string {
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="512" height="512" viewBox="0 0 512 512" role="img" aria-label="%s avatar">
  <rect width="512" height="512" rx="160" fill="%s"/>
  <text x="50%%" y="54%%" text-anchor="middle" dominant-baseline="middle" fill="%s" font-family="Inter, Arial, sans-serif" font-size="180" font-weight="700">%s</text>
</svg>`, initials, background, foreground, initials)
}
