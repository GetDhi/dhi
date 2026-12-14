package theme

import (
	"embed"
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"dhi/internal/content"
	"dhi/internal/regional"
	"dhi/internal/schema"
	"dhi/internal/themedef"
)

//go:embed builtin/default/layouts/*.html builtin/default/partials/*.html builtin/default/static/*
var builtinFS embed.FS

type Definition = themedef.Definition
type SettingSchema = themedef.Setting

type Service struct {
	definition     Definition
	templates      *template.Template
	templatesByKey map[string]*template.Template
}

type Pagination struct {
	Page       int
	TotalPages int
	HasPrev    bool
	PrevURL    string
	HasNext    bool
	NextURL    string
}

type PersonLink struct {
	Name string
	URL  string
}
type EntryCard struct {
	DateLabel      string
	Image          string
	ImageAlt       string
	Caption        string
	Authors        []PersonLink
	Topics         []PersonLink
	ReadingMinutes int
	Featured       bool
	Entry          content.Entry
	URL            string
	Title          string
	Excerpt        string
	PublishedAt    *time.Time
}

type CommentView struct {
	Regional regional.Settings

	ID         string
	AuthorName string
	Body       string
	CreatedAt  time.Time
	Depth      int
	CanReply   bool
	ReplyLabel string
	Replies    []CommentView
}

type CommentPresentation struct {
	Enabled            bool
	CommentsOpen       bool
	FormEnabled        bool
	ClosedReason       string
	RequireLogin       bool
	EmailRequired      bool
	AnonymousAllowed   bool
	RequiresModeration bool
	RepliesEnabled     bool
	MaxNestingDepth    int
}

type NewsletterSignup struct {
	ActionURL   string
	Enabled     bool
	Headline    string
	Description string
	SuccessHint string
}

type PublicFormField struct {
	Name        string
	Label       string
	Type        string
	Required    bool
	Placeholder string
	Options     []string
}

type PublicFormView struct {
	CollectionName  string
	CollectionLabel string
	ActionURL       string
	SuccessMessage  string
	RedirectURL     string
	CaptchaProvider string
	CaptchaSiteKey  string
	Fields          []PublicFormField
}

type SearchResult struct {
	Kind    string
	Title   string
	Excerpt string
	URL     string
}

type ViewData struct {
	PreviewAnchor       string
	IsHome              bool
	ProfileImage        string
	ProfileWebsite      string
	Options             map[string]any
	Article             EntryCard
	ArchiveTitle        string
	ArchiveDescription  string
	Preview             bool
	StaticExport        bool
	Theme               Definition
	Space               schema.Space
	Site                schema.SiteSettings
	BasePath            string
	LocaleBasePath      string
	SiteURL             string
	CurrentPath         string
	CurrentLocale       schema.LocaleInfo
	AlternateLocales    []AlternateLocale
	Direction           string
	PageTitle           string
	MetaDescription     string
	CanonicalURL        string
	FeedURL             string
	HomeURL             string
	BlogURL             string
	LinksURL            string
	SearchURL           string
	Navigation          []schema.NavigationItem
	Posts               []EntryCard
	Links               []EntryCard
	Entry               content.Entry
	EntryURL            string
	Comments            []CommentView
	CommentsActionURL   string
	CommentPresentation CommentPresentation
	Newsletter          NewsletterSignup
	Form                *PublicFormView
	Pagination          Pagination
	SearchQuery         string
	SearchResults       []SearchResult
	Year                int
}

type AlternateLocale struct {
	Code      string
	URL       string
	Label     string
	Direction string
}

func NewService() (*Service, error) {
	definition := DefaultDefinition()
	definitions, err := themedef.Definitions()
	if err != nil {
		return nil, err
	}
	tmpl, err := template.New("theme").Funcs(template.FuncMap{
		"safe_html":      safeHTML,
		"font_stack":     fontStack,
		"string_field":   stringField,
		"rendered_field": renderedField,
		"date":           formatDate,
		"regional_date": func(value any, settings regional.Settings) string {
			switch t := value.(type) {
			case time.Time:
				return settings.Date(t)
			case *time.Time:
				if t != nil {
					return settings.Date(*t)
				}
			}
			return ""
		},
		"theme_string":       themeString,
		"theme_bool":         themeBool,
		"theme_bool_default": themeBoolWithDefault,
		"has_value":          hasValue,
		"comment_count":      commentCount,
	}).ParseFS(builtinFS, "builtin/default/layouts/*.html", "builtin/default/partials/*.html")
	if err != nil {
		return nil, fmt.Errorf("parse default theme templates: %w", err)
	}

	byKey := map[string]*template.Template{"default": tmpl}
	for _, def := range definitions {
		if def.Key == "default" {
			continue
		}
		root := themedef.Directory(def.Key)
		files, _ := filepath.Glob(filepath.Join(root, "layouts", "*.html"))
		partials, _ := filepath.Glob(filepath.Join(root, "partials", "*.html"))
		files = append(files, partials...)
		if len(files) == 0 {
			return nil, fmt.Errorf("theme %s has no templates", def.Key)
		}
		custom, err := tmpl.Clone()
		if err != nil {
			return nil, err
		}
		custom, err = custom.ParseFiles(files...)
		if err != nil {
			return nil, fmt.Errorf("parse theme %s: %w", def.Key, err)
		}
		byKey[def.Key] = custom
	}
	return &Service{
		definition:     definition,
		templates:      tmpl,
		templatesByKey: byKey,
	}, nil
}

func DefaultDefinition() Definition { return themedef.Default() }

func (s *Service) Definition(key string) Definition {
	if d, ok := themedef.Lookup(key); ok {
		return d
	}
	return s.definition
}
func (s *Service) List() []Definition { return themedef.List() }

func (s *Service) Render(w io.Writer, name string, data ViewData) error {
	data.IsHome = name == "home.html"
	data.Theme = s.Definition(data.Site.Theme.Key)
	data.Options = EffectiveOptions(data.Site)
	supported := map[string]bool{}
	for _, capability := range data.Theme.Capabilities {
		supported[capability] = true
	}
	data.Newsletter.Enabled = data.Newsletter.Enabled && supported["newsletter"]
	data.CommentPresentation.Enabled = data.CommentPresentation.Enabled && supported["comments"]
	if _, ok := data.Site.Publication["intro_title"]; !ok {
		data.Options["intro_title"] = data.Site.SiteName
	}
	if _, ok := data.Site.Publication["intro_text"]; !ok {
		data.Options["intro_text"] = data.Site.Tagline
	}
	if data.Site.Theme.Key == "" {
		data.Site.Theme.Key = "default"
	}
	// Older partials read this map; supply the same resolved values everywhere.
	data.Site.Theme.Settings = data.Options
	data.Newsletter.Enabled = data.Newsletter.Enabled && themeBoolWithDefault(data.Options, "newsletter_enabled", true) && themeBoolWithDefault(data.Options, "show_newsletter", true)
	data.Newsletter.Headline = themeString(data.Options, "newsletter_title", "Stay in the loop")
	data.Newsletter.Description = themeString(data.Options, "newsletter_text", "New writing, delivered to your inbox.")
	data.Newsletter.SuccessHint = themeString(data.Options, "newsletter_success", "You’re subscribed. You can unsubscribe from any email.")
	data.Year = time.Now().In(data.Site.Regional.Location()).Year()
	if data.HomeURL == "" {
		data.HomeURL = data.BasePath + "/"
	}
	if data.BlogURL == "" {
		data.BlogURL = data.BasePath + "/blog"
	}
	if data.LinksURL == "" {
		data.LinksURL = data.BasePath + "/links"
	}
	if data.SearchURL == "" {
		data.SearchURL = data.BasePath + "/search"
	}
	if data.Navigation == nil {
		data.Navigation = defaultNavigation(data)
	}
	if data.StaticExport {
		data.Newsletter.Enabled = false
		filtered := data.Navigation[:0]
		for _, item := range data.Navigation {
			if item.URL != data.SearchURL {
				filtered = append(filtered, item)
			}
		}
		data.Navigation = filtered
	}
	tmpl := s.templatesByKey[data.Site.Theme.Key]
	if tmpl == nil {
		tmpl = s.templates
	}
	return tmpl.ExecuteTemplate(w, name, data)
}

func (s *Service) StaticFS(key string) (fs.FS, error) {
	if strings.TrimSpace(strings.ToLower(key)) != "default" {
		if root := themedef.Directory(key); root != "" {
			return os.DirFS(filepath.Join(root, "static")), nil
		}
		return nil, fs.ErrNotExist
	}
	return fs.Sub(builtinFS, "builtin/default/static")
}

func defaultNavigation(data ViewData) []schema.NavigationItem {
	return []schema.NavigationItem{
		{Label: "Home", URL: data.HomeURL},
		{Label: "Blog", URL: data.BlogURL},
		{Label: "Links", URL: data.LinksURL},
		{Label: "Search", URL: data.SearchURL},
	}
}

func safeHTML(value string) template.HTML {
	return template.HTML(value)
}

func stringField(data map[string]any, key string) string {
	if data == nil {
		return ""
	}
	if text, ok := data[key].(string); ok {
		return text
	}
	return ""
}

func renderedField(rendered map[string]string, key string) template.HTML {
	if rendered == nil {
		return ""
	}
	return template.HTML(rendered[key])
}

func formatDate(value any, layout string) string {
	switch typed := value.(type) {
	case time.Time:
		if typed.IsZero() {
			return ""
		}
		return typed.Format(layout)
	case *time.Time:
		if typed == nil || typed.IsZero() {
			return ""
		}
		return typed.Format(layout)
	default:
		return ""
	}
}

func themeString(settings map[string]any, key, fallback string) string {
	value, ok := settings[key]
	if !ok {
		return fallback
	}
	text := strings.TrimSpace(fmt.Sprint(value))
	if text == "<nil>" {
		return fallback
	}
	return text
}

func themeBool(settings map[string]any, key string) bool {
	value, ok := settings[key]
	if !ok {
		return false
	}
	switch typed := value.(type) {
	case bool:
		return typed
	case string:
		return strings.EqualFold(strings.TrimSpace(typed), "true")
	default:
		return false
	}
}

func themeBoolWithDefault(settings map[string]any, key string, fallback bool) bool {
	value, ok := settings[key]
	if !ok {
		return fallback
	}
	switch typed := value.(type) {
	case bool:
		return typed
	case string:
		trimmed := strings.TrimSpace(strings.ToLower(typed))
		if trimmed == "" {
			return fallback
		}
		return trimmed == "true"
	default:
		return fallback
	}
}

func hasValue(value string) bool {
	return strings.TrimSpace(value) != ""
}

func commentCount(comments []CommentView) int {
	total := 0
	for _, comment := range comments {
		total++
		total += commentCount(comment.Replies)
	}
	return total
}

func ThemeAssetPath(basePath, themeKey, assetName string) string {
	return path.Clean(basePath + "/_themes/" + strings.TrimSpace(themeKey) + "/" + strings.TrimPrefix(assetName, "/"))
}

// EffectiveOptions never mutates persisted maps. Shared values take precedence
// over legacy copies while explicit theme brand overrides remain local.
func EffectiveOptions(site schema.SiteSettings) map[string]any {
	out := map[string]any{}
	def, ok := themedef.Lookup(site.Theme.Key)
	if !ok {
		def = themedef.Default()
	}
	for _, field := range themedef.Default().Settings {
		out[field.Name] = field.Default
	}
	for _, field := range def.Settings {
		out[field.Name] = field.Default
	}
	for k, v := range site.Theme.Settings {
		out[k] = v
	}
	for k, v := range site.Publication {
		out[k] = v
	}
	for k, v := range site.Brand {
		out[k] = v
	}
	for k, v := range site.Theme.Settings {
		if themeBool(site.Theme.Settings, "use_brand_overrides") && strings.HasPrefix(k, "override_") {
			out[strings.TrimPrefix(k, "override_")] = v
		}
	}
	return out
}
func fontStack(name string) template.CSS {
	switch name {
	case "serif":
		return `Georgia, "Times New Roman", serif`
	case "humanist":
		return `"Trebuchet MS", Verdana, sans-serif`
	case "mono":
		return `ui-monospace, "SFMono-Regular", Consolas, monospace`
	default:
		return `Inter, -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif`
	}
}
