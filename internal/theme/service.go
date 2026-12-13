package theme

import (
	"embed"
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"path"
	"strings"
	"time"

	"dhi/internal/content"
	"dhi/internal/regional"
	"dhi/internal/schema"
)

//go:embed builtin/default/layouts/*.html builtin/default/partials/*.html builtin/default/static/*
var builtinFS embed.FS

type Definition struct {
	Key         string          `json:"key"`
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Settings    []SettingSchema `json:"settings"`
}

type SettingSchema struct {
	Name    string `json:"name"`
	Label   string `json:"label"`
	Type    string `json:"type"`
	Default any    `json:"default"`
}

type Service struct {
	definition Definition
	templates  *template.Template
}

type Pagination struct {
	Page       int
	TotalPages int
	HasPrev    bool
	PrevURL    string
	HasNext    bool
	NextURL    string
}

type EntryCard struct {
	Entry       content.Entry
	URL         string
	Title       string
	Excerpt     string
	PublishedAt *time.Time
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
	Code string
	URL  string
}

func NewService() (*Service, error) {
	definition := DefaultDefinition()
	tmpl, err := template.New("theme").Funcs(template.FuncMap{
		"safe_html":      safeHTML,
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

	return &Service{
		definition: definition,
		templates:  tmpl,
	}, nil
}

func DefaultDefinition() Definition {
	return Definition{
		Key:         "default",
		Name:        "Default",
		Description: "A built-in publishing theme for blogs, pages, and links.",
		Settings: []SettingSchema{
			{Name: "accent_color", Label: "Accent Color", Type: "color", Default: "#0f766e"},
			{Name: "show_sidebar", Label: "Show Sidebar", Type: "boolean", Default: false},
			{Name: "footer_text", Label: "Footer Text", Type: "text", Default: ""},
			{Name: "comments_layout", Label: "Comments Layout", Type: "text", Default: "split"},
			{Name: "comments_show_count", Label: "Show Comment Count", Type: "boolean", Default: true},
			{Name: "comments_eyebrow", Label: "Comments Eyebrow", Type: "text", Default: "Discussion"},
			{Name: "comments_title", Label: "Comments Title", Type: "text", Default: "Comments"},
			{Name: "comments_empty_title", Label: "Comments Empty Title", Type: "text", Default: "No approved comments yet"},
			{Name: "comments_empty_body", Label: "Comments Empty Body", Type: "text", Default: "Be the first reader to join the conversation."},
			{Name: "comments_form_eyebrow", Label: "Comment Form Eyebrow", Type: "text", Default: "Join in"},
			{Name: "comments_form_title", Label: "Comment Form Title", Type: "text", Default: "Leave a comment"},
			{Name: "comments_submit_label", Label: "Comment Submit Label", Type: "text", Default: "Submit comment"},
			{Name: "comments_reply_label", Label: "Comment Reply Label", Type: "text", Default: "Reply"},
			{Name: "comments_cancel_reply_label", Label: "Comment Cancel Reply Label", Type: "text", Default: "Cancel reply"},
			{Name: "comments_closed_title", Label: "Comments Closed Title", Type: "text", Default: "Comments are closed"},
			{Name: "comments_success_pending", Label: "Comment Pending Success Message", Type: "text", Default: "Comment submitted. It will appear once approved."},
			{Name: "comments_success_approved", Label: "Comment Approved Success Message", Type: "text", Default: "Comment posted. Refresh the page if it does not appear immediately."},
		},
	}
}

func (s *Service) Definition(key string) Definition {
	if strings.TrimSpace(strings.ToLower(key)) == "default" {
		return s.definition
	}
	return s.definition
}

func (s *Service) List() []Definition {
	return []Definition{s.definition}
}

func (s *Service) Render(w io.Writer, name string, data ViewData) error {
	data.Theme = s.Definition(data.Site.Theme.Key)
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
	if len(data.Navigation) == 0 {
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
	return s.templates.ExecuteTemplate(w, name, data)
}

func (s *Service) StaticFS(key string) (fs.FS, error) {
	if strings.TrimSpace(strings.ToLower(key)) != "default" {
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
	if text == "" || text == "<nil>" {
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
