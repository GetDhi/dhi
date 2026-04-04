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
	"dhi/internal/permissions"
	"dhi/internal/schema"
)

type Service struct {
	db             *sql.DB
	assetsLocalDir string
}

func NewService(db *sql.DB, assetsLocalDir string) *Service {
	if strings.TrimSpace(assetsLocalDir) == "" {
		assetsLocalDir = "data/uploads"
	}
	return &Service{db: db, assetsLocalDir: assetsLocalDir}
}

func (s *Service) SeedDemo(ctx context.Context) error {
	now := time.Now().UTC()
	userID, err := s.upsertOwnerUser(ctx, now)
	if err != nil {
		return err
	}

	spaceID, err := s.upsertJohnsKitchenSpace(ctx, userID, now)
	if err != nil {
		return err
	}
	if err := s.seedCollaborators(ctx, spaceID, now); err != nil {
		return err
	}
	if err := s.upsertCustomRoles(ctx, spaceID, now); err != nil {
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
		},
	})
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
	})
	if err != nil {
		return err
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
			{Name: "body", Label: "Body", Type: "blocks", Required: true, Localized: true, AllowedBlocks: []string{"heading", "paragraph", "quote", "code", "image"}},
			{Name: "internal_notes", Label: "Internal Notes", Type: "text", ReadRoles: []string{"owner", "admin", "editor"}, WriteRoles: []string{"owner", "admin", "editor"}},
		},
	})
	if err != nil {
		return err
	}

	pageCollectionID, err := s.upsertCollection(ctx, userID, spaceID, now, "pages", "Pages", schema.CollectionSchema{
		Localized: true,
		Fields: []schema.FieldDefinition{
			{Name: "title", Label: "Title", Type: "text", Required: true, Localized: true},
			{Name: "slug", Label: "Slug", Type: "text"},
			{Name: "visible_in_nav", Label: "Visible in Nav", Type: "boolean"},
			{Name: "cover_image", Label: "Cover Image", Type: "asset"},
			{Name: "featured_author", Label: "Featured Author", Type: "relation", Target: "authors"},
			{Name: "body", Label: "Body", Type: "blocks", Required: true, Localized: true, AllowedBlocks: []string{"heading", "paragraph", "quote", "code"}},
		},
	})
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

	if err := s.upsertEntry(ctx, userID, spaceID, authorCollectionID, now, "john-cook", map[string]any{
		"name":   "John Cook",
		"slug":   "john-cook",
		"role":   "Recipe writer",
		"bio":    "Testing notes, practical dinners, and pantry cooking ideas.",
		"avatar": johnAvatarAssetID,
	}); err != nil {
		return err
	}
	if err := s.upsertLocalizedEntry(ctx, userID, spaceID, authorCollectionID, now, "john-cook", "es", seedEntryID(authorCollectionID, "john-cook"), map[string]any{
		"name":   "John Cook",
		"slug":   "john-cook",
		"role":   "Escritor de recetas",
		"bio":    "Notas de prueba, cenas prácticas e ideas de cocina de despensa.",
		"avatar": johnAvatarAssetID,
	}); err != nil {
		return err
	}
	if err := s.upsertLocalizedEntry(ctx, userID, spaceID, authorCollectionID, now, "john-cook", "ar", seedEntryID(authorCollectionID, "john-cook"), map[string]any{
		"name":   "جون كوك",
		"slug":   "john-cook",
		"role":   "كاتب وصفات",
		"bio":    "ملاحظات تجريبية، عشاءات عملية، وأفكار طبخ من مكونات المخزن.",
		"avatar": johnAvatarAssetID,
	}); err != nil {
		return err
	}

	if err := s.upsertVersionedEntry(ctx, userID, spaceID, authorCollectionID, now, "nora-chen", []seedEntryVersion{
		{
			Data: map[string]any{
				"name":   "Nora Chen",
				"slug":   "nora-chen",
				"role":   "Photography collaborator",
				"bio":    "Shoots prep scenes, ingredient closeups, and soft natural-light food stories.",
				"avatar": noraAvatarAssetID,
			},
			CreatedAt: now.Add(-2 * time.Hour),
		},
		{
			Data: map[string]any{
				"name":   "Nora Chen",
				"slug":   "nora-chen",
				"role":   "Food photographer",
				"bio":    "Shoots prep scenes, ingredient closeups, and soft natural-light food stories for John's Kitchen.",
				"avatar": noraAvatarAssetID,
			},
			CreatedAt: now.Add(-20 * time.Minute),
		},
	}); err != nil {
		return err
	}
	if err := s.upsertLocalizedEntry(ctx, userID, spaceID, authorCollectionID, now, "nora-chen", "es", seedEntryID(authorCollectionID, "nora-chen"), map[string]any{
		"name":   "Nora Chen",
		"slug":   "nora-chen",
		"role":   "Fotógrafa gastronómica",
		"bio":    "Fotografía escenas de preparación, detalles de ingredientes y relatos visuales con luz natural suave.",
		"avatar": noraAvatarAssetID,
	}); err != nil {
		return err
	}
	if err := s.upsertLocalizedEntry(ctx, userID, spaceID, authorCollectionID, now, "nora-chen", "ar", seedEntryID(authorCollectionID, "nora-chen"), map[string]any{
		"name":   "نورا تشين",
		"slug":   "nora-chen",
		"role":   "مصورة طعام",
		"bio":    "تلتقط مشاهد التحضير وتفاصيل المكونات وحكايات الطعام بضوء طبيعي ناعم.",
		"avatar": noraAvatarAssetID,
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
				"title":          "Weeknight lemon pasta",
				"slug":           "weeknight-pasta",
				"excerpt":        "A quick lemon pasta dinner.",
				"featured":       true,
				"hero_image":     heroPastaAssetID,
				"author":         johnAuthorEntryID,
				"reference_link": pantryLinkEntryID,
				"internal_notes": "Early draft kept intentionally short so version history has a visible diff.",
				"body": []any{
					map[string]any{"type": "heading", "data": map[string]any{"text": "A pantry-first dinner", "level": 2}},
					map[string]any{"type": "paragraph", "data": map[string]any{"text": "This started as a quick lemon pasta note for weeknights."}},
				},
			},
			CreatedAt: now.Add(-4 * time.Hour),
		},
		{
			Data: map[string]any{
				"title":          "Weeknight lemon pasta",
				"slug":           "weeknight-pasta",
				"excerpt":        "A bright, quick pasta dinner for nights when the kitchen needs to feel easy again.",
				"featured":       true,
				"hero_image":     heroPastaAssetID,
				"author":         johnAuthorEntryID,
				"reference_link": pantryLinkEntryID,
				"internal_notes": "Feature this in the homepage hero when we eventually add one.",
				"body": []any{
					map[string]any{"type": "heading", "data": map[string]any{"text": "A pantry-first dinner", "level": 2}},
					map[string]any{"type": "image", "data": map[string]any{"asset_id": heroPastaAssetID, "alt": "Illustrated bowl of lemon pasta", "caption": "Seeded SVG asset linked from a blocks image node."}},
					map[string]any{"type": "paragraph", "data": map[string]any{"text": "This pasta comes together with olive oil, garlic, lemon zest, and a little parmesan. It is the kind of dinner you can make half distracted and still feel proud of."}},
					map[string]any{"type": "quote", "data": map[string]any{"text": "If the sauce feels too tight, add one more splash of pasta water.", "citation": "John's kitchen notebook"}},
				},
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
		"title":          "Pasta de limón entre semana",
		"slug":           "weeknight-pasta",
		"excerpt":        "Una pasta rápida, luminosa y perfecta para noches en las que cocinar debe sentirse fácil.",
		"featured":       true,
		"hero_image":     heroPastaAssetID,
		"author":         johnAuthorEntryID,
		"reference_link": pantryLinkEntryID,
		"internal_notes": "Feature this in the homepage hero when we eventually add one.",
		"body": []any{
			map[string]any{"type": "heading", "data": map[string]any{"text": "Una cena con ingredientes de despensa", "level": 2}},
			map[string]any{"type": "image", "data": map[string]any{"asset_id": heroPastaAssetID, "alt": "Ilustración de un bol de pasta al limón", "caption": "Asset SVG de prueba enlazado desde un bloque de imagen."}},
			map[string]any{"type": "paragraph", "data": map[string]any{"text": "Esta pasta se arma con aceite de oliva, ajo, ralladura de limón y un poco de parmesano. Es una cena sencilla que aun así se siente especial."}},
			map[string]any{"type": "quote", "data": map[string]any{"text": "Si la salsa queda muy espesa, agrega un poco más de agua de cocción.", "citation": "Cuaderno de cocina de John"}},
		},
	}); err != nil {
		return err
	}
	if err := s.replaceEntryRelationsForLocale(ctx, spaceID, postCollectionID, "weeknight-pasta", "es", map[string]string{"author": johnAuthorEntryID, "reference_link": pantryLinkEntryID}); err != nil {
		return err
	}
	if err := s.upsertLocalizedEntry(ctx, userID, spaceID, postCollectionID, now, "weeknight-pasta", "ar", seedEntryID(postCollectionID, "weeknight-pasta"), map[string]any{
		"title":          "باستا الليمون لأيام الأسبوع",
		"slug":           "weeknight-pasta",
		"excerpt":        "عشاء باستا سريع ومنعش للأيام التي نريد فيها أن يكون الطبخ سهلاً ومريحاً.",
		"featured":       true,
		"hero_image":     heroPastaAssetID,
		"author":         johnAuthorEntryID,
		"reference_link": pantryLinkEntryID,
		"internal_notes": "Feature this in the homepage hero when we eventually add one.",
		"body": []any{
			map[string]any{"type": "heading", "data": map[string]any{"text": "عشاء من أساسيات المخزن", "level": 2}},
			map[string]any{"type": "image", "data": map[string]any{"asset_id": heroPastaAssetID, "alt": "رسم توضيحي لوعاء باستا بالليمون", "caption": "ملف SVG تجريبي مرتبط من كتلة صورة."}},
			map[string]any{"type": "paragraph", "data": map[string]any{"text": "تجتمع هذه الباستا بزيت الزيتون والثوم وبرش الليمون وقليل من البارميزان، وتبقى وصفة سهلة ومطمئنة."}},
			map[string]any{"type": "quote", "data": map[string]any{"text": "إذا أصبحت الصلصة كثيفة، أضف القليل من ماء سلق الباستا.", "citation": "دفتر مطبخ جون"}},
		},
	}); err != nil {
		return err
	}
	if err := s.replaceEntryRelationsForLocale(ctx, spaceID, postCollectionID, "weeknight-pasta", "ar", map[string]string{"author": johnAuthorEntryID, "reference_link": pantryLinkEntryID}); err != nil {
		return err
	}

	if err := s.upsertEntry(ctx, userID, spaceID, postCollectionID, now, "cast-iron-flatbread", map[string]any{
		"title":          "Cast-iron flatbread on a rainy day",
		"slug":           "cast-iron-flatbread",
		"excerpt":        "Soft flatbread, a hot pan, and a good excuse to stay in.",
		"featured":       false,
		"hero_image":     flatbreadAssetID,
		"author":         noraAuthorEntryID,
		"reference_link": knifeSkillsLinkEntryID,
		"internal_notes": "Editor note: pair this post with a butter photography asset later.",
		"body": []any{
			map[string]any{"type": "paragraph", "data": map[string]any{"text": "A bowl, flour, yogurt, and a little baking powder are enough to get dough on the table quickly."}},
			map[string]any{"type": "code", "data": map[string]any{"language": "text", "code": "2 cups flour\n1 cup yogurt\n1 tsp baking powder\n1 tsp salt"}},
			map[string]any{"type": "image", "data": map[string]any{"asset_id": flatbreadAssetID, "alt": "Illustrated stack of flatbread", "caption": "Seeded flatbread artwork asset."}},
			map[string]any{"type": "paragraph", "data": map[string]any{"text": "Roll each piece thin, cook it in a dry cast-iron skillet, and brush with melted butter while still warm."}},
		},
	}); err != nil {
		return err
	}
	if err := s.replaceEntryRelations(ctx, spaceID, postCollectionID, "cast-iron-flatbread", map[string]string{"author": noraAuthorEntryID, "reference_link": knifeSkillsLinkEntryID}); err != nil {
		return err
	}

	if err := s.upsertEntry(ctx, userID, spaceID, pageCollectionID, now, "about", map[string]any{
		"title":           "About John's Kitchen",
		"slug":            "about",
		"visible_in_nav":  true,
		"cover_image":     heroPastaAssetID,
		"featured_author": johnAuthorEntryID,
		"body": []any{
			map[string]any{"type": "paragraph", "data": map[string]any{"text": "John's Kitchen is a small cooking journal for practical home meals, pantry experiments, and recipes worth repeating."}},
			map[string]any{"type": "paragraph", "data": map[string]any{"text": "This seed space exists so Dhi always has something public to render after a fresh database reset."}},
		},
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
		"body": []any{
			map[string]any{"type": "paragraph", "data": map[string]any{"text": "John's Kitchen es un pequeño diario de cocina para comidas caseras prácticas, experimentos de despensa y recetas que vale la pena repetir."}},
			map[string]any{"type": "paragraph", "data": map[string]any{"text": "Este espacio de seed existe para que Dhi siempre tenga contenido traducido listo tras reiniciar la base de datos."}},
		},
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
		"body": []any{
			map[string]any{"type": "paragraph", "data": map[string]any{"text": "John's Kitchen هو دفتر طبخ صغير لوجبات منزلية عملية وتجارب من مكونات المخزن ووصفات تستحق التكرار."}},
			map[string]any{"type": "paragraph", "data": map[string]any{"text": "توجد بيانات seed هذه كي يملك Dhi دائماً محتوى مترجماً جاهزاً بعد إعادة ضبط قاعدة البيانات."}},
		},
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
		"body": []any{
			map[string]any{"type": "paragraph", "data": map[string]any{"text": "For now this is placeholder contact copy. Later phases can turn this into a real form-backed page."}},
		},
	}); err != nil {
		return err
	}
	if err := s.replaceEntryRelations(ctx, spaceID, pageCollectionID, "contact", map[string]string{"featured_author": noraAuthorEntryID}); err != nil {
		return err
	}

	if err := s.seedCommunications(ctx, spaceID, postCollectionID, now); err != nil {
		return err
	}
	if err := s.seedAutomation(ctx, spaceID, now); err != nil {
		return err
	}

	return nil
}

func (s *Service) seedCollaborators(ctx context.Context, spaceID string, now time.Time) error {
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
	}
	for _, collaborator := range collaborators {
		userID, err := s.upsertUser(ctx, collaborator.email, collaborator.name, false, now)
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
	capabilitiesJSON, err := json.Marshal(permissions.Capabilities{
		ManageAssets: true,
		ReadAdmin:    true,
	})
	if err != nil {
		return fmt.Errorf("marshal custom role capabilities: %w", err)
	}
	_, err = s.db.ExecContext(ctx, `
INSERT INTO roles (id, space_id, name, label, description, capabilities, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $7)
ON CONFLICT (space_id, name) DO UPDATE
SET label = EXCLUDED.label,
    description = EXCLUDED.description,
    capabilities = EXCLUDED.capabilities,
    updated_at = EXCLUDED.updated_at;
`, seedID("rol", "johns-kitchen:photographer"), spaceID, "photographer", "Photographer", "Can access the admin and manage assets without broader content permissions.", capabilitiesJSON, now)
	if err != nil {
		return fmt.Errorf("upsert custom photographer role: %w", err)
	}
	return nil
}

func (s *Service) upsertOwnerUser(ctx context.Context, now time.Time) (string, error) {
	return s.upsertUser(ctx, "john@example.com", "John Cook", true, now)
}

func (s *Service) upsertUser(ctx context.Context, email, name string, isOwner bool, now time.Time) (string, error) {
	passwordHash, passwordAlgo, err := auth.NewPasswordHasher().Hash("devpassword123")
	if err != nil {
		return "", fmt.Errorf("hash seed password: %w", err)
	}

	var userID string
	err = s.db.QueryRowContext(ctx, `
INSERT INTO users (id, email, password_hash, password_algo, name, is_owner, email_verified, created_at, updated_at, last_login_at)
VALUES ($1, $2, $3, $4, $5, $6, TRUE, $7, $7, $7)
ON CONFLICT (email) DO UPDATE
SET password_hash = EXCLUDED.password_hash,
    password_algo = EXCLUDED.password_algo,
    name = EXCLUDED.name,
    is_owner = EXCLUDED.is_owner,
    email_verified = TRUE,
    updated_at = EXCLUDED.updated_at
RETURNING id;
`, seedID("usr", email), email, passwordHash, passwordAlgo, name, isOwner, now).Scan(&userID)
	if err != nil {
		return "", fmt.Errorf("upsert seed user %s: %w", email, err)
	}
	return userID, nil
}

func (s *Service) upsertJohnsKitchenSpace(ctx context.Context, userID string, now time.Time) (string, error) {
	siteJSON, err := json.Marshal(schema.DefaultSiteSettings("John's Kitchen"))
	if err != nil {
		return "", fmt.Errorf("marshal default site settings: %w", err)
	}

	var spaceID string
	err = s.db.QueryRowContext(ctx, `
INSERT INTO spaces (id, name, slug, description, created_by, created_at, updated_at, site_settings)
VALUES ($1, $2, $3, $4, $5, $6, $6, $7)
ON CONFLICT (slug) DO UPDATE
SET name = EXCLUDED.name,
    description = EXCLUDED.description,
    updated_at = EXCLUDED.updated_at
RETURNING id;
`, seedID("spc", "johns-kitchen"), "John's Kitchen", "johns-kitchen", "A seeded demo space for Phase 6 public-site testing.", userID, now, siteJSON).Scan(&spaceID)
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

func (s *Service) upsertCollection(ctx context.Context, userID, spaceID string, now time.Time, name, label string, schemaDef schema.CollectionSchema) (string, error) {
	schemaJSON, err := json.Marshal(schemaDef)
	if err != nil {
		return "", fmt.Errorf("marshal seed collection schema %s: %w", name, err)
	}

	var collectionID string
	err = s.db.QueryRowContext(ctx, `
INSERT INTO collections (id, space_id, name, label, schema, created_by, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $7)
ON CONFLICT (space_id, name) DO UPDATE
SET label = EXCLUDED.label,
    schema = EXCLUDED.schema,
    updated_at = EXCLUDED.updated_at
RETURNING id;
`, seedID("col", "johns-kitchen:"+name), spaceID, name, label, schemaJSON, userID, now).Scan(&collectionID)
	if err != nil {
		return "", fmt.Errorf("upsert seed collection %s: %w", name, err)
	}
	return collectionID, nil
}

func (s *Service) upsertSiteSettings(ctx context.Context, spaceID string, now time.Time) error {
	settings, err := schema.ValidateSiteSettings(schema.SiteSettings{
		SiteName:     "John's Kitchen",
		Tagline:      "Small recipes, warm pans, and weeknight cooking notes.",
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
			{Label: "Links", URL: "/links"},
		},
		SEO: schema.SiteSEO{
			TitleSuffix: "John's Kitchen",
			Description: "A seeded Dhi demo site for recipes, notes, and useful links.",
		},
		Theme: schema.SiteTheme{
			Key: "default",
			Settings: map[string]any{
				"accent_color": "#8c4b2f",
				"show_sidebar": true,
				"footer_text":  "Seeded by Dhi for local development.",
			},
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
	collectionsJSON, err := json.Marshal([]string{"authors", "posts", "pages", "links"})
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
	Data      map[string]any
	Status    string
	CreatedAt time.Time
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

	dataJSON, err := json.Marshal(latest.Data)
	if err != nil {
		return fmt.Errorf("marshal seed entry %s: %w", slug, err)
	}

	publishedAt := now
	entryID := seedEntryIDForLocale(collectionID, slug, locale)
	_, err = s.db.ExecContext(ctx, `
INSERT INTO entries (id, space_id, collection_id, translation_key, data, status, locale, slug, created_by, updated_by, scheduled_at, published_at, current_version, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $9, NULL, $10, $11, $12, $13)
ON CONFLICT (space_id, collection_id, slug, locale) DO UPDATE
SET data = EXCLUDED.data,
    translation_key = EXCLUDED.translation_key,
    status = EXCLUDED.status,
    updated_by = EXCLUDED.updated_by,
    published_at = EXCLUDED.published_at,
    current_version = EXCLUDED.current_version,
    scheduled_at = NULL,
    updated_at = EXCLUDED.updated_at;
`, entryID, spaceID, collectionID, translationKey, dataJSON, status, locale, slug, userID, publishedAt, len(versions), versions[0].CreatedAt, latest.CreatedAt)
	if err != nil {
		return fmt.Errorf("upsert seed entry %s: %w", slug, err)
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

		versionDataJSON, err := json.Marshal(version.Data)
		if err != nil {
			return fmt.Errorf("marshal seed entry version %s v%d: %w", slug, versionNumber, err)
		}

		_, err = s.db.ExecContext(ctx, `
INSERT INTO entry_versions (id, entry_id, space_id, collection_id, version, translation_key, data, status, locale, slug, scheduled_at, published_at, created_by, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, NULL, $11, $12, $13)
ON CONFLICT (entry_id, version) DO UPDATE
SET data = EXCLUDED.data,
    translation_key = EXCLUDED.translation_key,
    status = EXCLUDED.status,
    slug = EXCLUDED.slug,
    published_at = EXCLUDED.published_at,
    created_by = EXCLUDED.created_by,
    created_at = EXCLUDED.created_at;
`, seedID("ver", fmt.Sprintf("%s:%d", entryID, versionNumber)), entryID, spaceID, collectionID, versionNumber, translationKey, versionDataJSON, versionStatus, locale, slug, publishedAt, userID, createdAt)
		if err != nil {
			return fmt.Errorf("upsert seed entry version %s v%d: %w", slug, versionNumber, err)
		}
	}
	return nil
}

func (s *Service) seedCommunications(ctx context.Context, spaceID, postCollectionID string, now time.Time) error {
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
		key    string
		name   string
		email  string
		body   string
		status string
	}{
		{key: "comment-1", name: "Rhea", email: "rhea@example.com", body: "Made this tonight and the lemon really carried it.", status: "approved"},
		{key: "comment-2", name: "Omar", email: "omar@example.com", body: "Could you share a gluten-free version later?", status: "pending"},
	}
	for _, comment := range comments {
		approvedAt := any(nil)
		if comment.status == "approved" {
			approvedAt = now
		}
		_, err := s.db.ExecContext(ctx, `
INSERT INTO comments (id, space_id, entry_id, parent_id, author_name, author_email, body, status, approved_at, created_at, updated_at)
VALUES ($1, $2, $3, NULL, $4, $5, $6, $7, $8, $9, $9)
ON CONFLICT (id) DO UPDATE
SET body = EXCLUDED.body,
    status = EXCLUDED.status,
    approved_at = EXCLUDED.approved_at,
    updated_at = EXCLUDED.updated_at;
`, seedID("cmt", "johns-kitchen:"+comment.key), spaceID, postEntryID, comment.name, comment.email, comment.body, comment.status, approvedAt, now)
		if err != nil {
			return fmt.Errorf("upsert seed comment %s: %w", comment.key, err)
		}
	}
	return nil
}

func (s *Service) seedAutomation(ctx context.Context, spaceID string, now time.Time) error {
	webhookEventsJSON, _ := json.Marshal([]string{"entry.published", "comment.approved"})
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

	scheduleTriggerJSON, _ := json.Marshal(map[string]any{"cron": "*/30 * * * *"})
	scheduleStepsJSON, _ := json.Marshal([]map[string]any{
		{"type": "log", "label": "Scheduled heartbeat", "config": map[string]any{"message": "Heartbeat"}},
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
