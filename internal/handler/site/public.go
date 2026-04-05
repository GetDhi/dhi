package site

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"math"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"dhi/internal/communications"
	"dhi/internal/content"
	"dhi/internal/schema"
	"dhi/internal/theme"
)

type PublicHandler struct {
	schema         *schema.Service
	content        *content.Service
	communications *communications.Service
	theme          *theme.Service
}

type contextKey string

const domainModeKey contextKey = "domain_mode"

func NewPublicHandler(schemaService *schema.Service, contentService *content.Service, communicationsService *communications.Service, themeService *theme.Service) *PublicHandler {
	return &PublicHandler{
		schema:         schemaService,
		content:        contentService,
		communications: communicationsService,
		theme:          themeService,
	}
}

func (h *PublicHandler) TryServe(w http.ResponseWriter, r *http.Request) bool {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		return false
	}

	segments := pathSegments(r.URL.Path)

	if space, err := h.schema.GetPublicSpaceByDomain(r.Context(), requestHost(r)); err == nil {
		r.SetPathValue("space", space.Slug)
		r = r.WithContext(context.WithValue(r.Context(), domainModeKey, true))
		return h.routeSegments(w, r, segments)
	}
	if len(segments) == 0 {
		return false
	}

	r.SetPathValue("space", segments[0])
	return h.routeSegments(w, r, segments[1:])
}

func (h *PublicHandler) routeSegments(w http.ResponseWriter, r *http.Request, segments []string) bool {
	space, err := h.schema.GetPublicSpace(r.Context(), r.PathValue("space"))
	if err != nil {
		return false
	}
	config := localizationConfig(space)
	localizationActive := config.Enabled && len(config.Locales) > 1

	if !localizationActive {
		if len(segments) > 0 && localeExists(config, normalizeLocale(segments[0])) {
			target := "/" + strings.TrimSpace(r.PathValue("space"))
			if domainMode, _ := r.Context().Value(domainModeKey).(bool); domainMode {
				target = ""
			}
			if rest := strings.Join(segments[1:], "/"); rest != "" {
				target = strings.TrimRight(target, "/") + "/" + rest
			} else {
				target = strings.TrimRight(target, "/") + "/"
			}
			http.Redirect(w, r, target, http.StatusTemporaryRedirect)
			return true
		}
		r.SetPathValue("locale", config.DefaultLocale)
		switch {
		case len(segments) >= 2 && segments[0] == "_themes":
			r.SetPathValue("theme", segments[1])
			r.SetPathValue("path", strings.Join(segments[2:], "/"))
			h.ThemeAsset(w, r)
			return true
		case len(segments) == 1 && segments[0] == "robots.txt":
			h.Robots(w, r)
			return true
		case len(segments) == 0:
			h.SpaceHome(w, r)
			return true
		case len(segments) == 1 && segments[0] == "blog":
			h.BlogList(w, r)
			return true
		case len(segments) == 2 && segments[0] == "blog":
			r.SetPathValue("entry", segments[1])
			h.BlogPost(w, r)
			return true
		case len(segments) == 1 && segments[0] == "links":
			h.Links(w, r)
			return true
		case len(segments) == 1 && segments[0] == "rss.xml":
			h.RSS(w, r)
			return true
		case len(segments) == 1 && segments[0] == "sitemap.xml":
			h.Sitemap(w, r)
			return true
		case len(segments) == 1:
			r.SetPathValue("page", segments[0])
			h.Page(w, r)
			return true
		default:
			return false
		}
	}

	switch {
	case len(segments) >= 2 && segments[0] == "_themes":
		r.SetPathValue("theme", segments[1])
		r.SetPathValue("path", strings.Join(segments[2:], "/"))
		h.ThemeAsset(w, r)
		return true
	case len(segments) == 1 && segments[0] == "robots.txt":
		r.SetPathValue("locale", config.DefaultLocale)
		h.Robots(w, r)
		return true
	case len(segments) == 0:
		http.Redirect(w, r, h.localizedPath(r, config.DefaultLocale, ""), http.StatusTemporaryRedirect)
		return true
	case !localeExists(config, normalizeLocale(segments[0])):
		http.Redirect(w, r, h.localizedPath(r, config.DefaultLocale, strings.Join(segments, "/")), http.StatusTemporaryRedirect)
		return true
	}

	locale := normalizeLocale(segments[0])
	r.SetPathValue("locale", locale)
	segments = segments[1:]

	switch {
	case len(segments) == 0:
		h.SpaceHome(w, r)
		return true
	case len(segments) == 1 && segments[0] == "blog":
		h.BlogList(w, r)
		return true
	case len(segments) == 2 && segments[0] == "blog":
		r.SetPathValue("entry", segments[1])
		h.BlogPost(w, r)
		return true
	case len(segments) == 1 && segments[0] == "links":
		h.Links(w, r)
		return true
	case len(segments) == 1 && segments[0] == "rss.xml":
		h.RSS(w, r)
		return true
	case len(segments) == 1 && segments[0] == "sitemap.xml":
		h.Sitemap(w, r)
		return true
	case len(segments) == 1 && segments[0] == "robots.txt":
		h.Robots(w, r)
		return true
	case len(segments) == 1:
		r.SetPathValue("page", segments[0])
		h.Page(w, r)
		return true
	default:
		return false
	}
}

func (h *PublicHandler) ThemeAsset(w http.ResponseWriter, r *http.Request) {
	space, err := h.schema.GetPublicSpace(r.Context(), r.PathValue("space"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if strings.TrimSpace(strings.ToLower(r.PathValue("theme"))) != strings.TrimSpace(strings.ToLower(space.Site.Theme.Key)) {
		http.NotFound(w, r)
		return
	}

	root, err := h.theme.StaticFS(space.Site.Theme.Key)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	file := strings.TrimPrefix(r.PathValue("path"), "/")
	if file == "" {
		http.NotFound(w, r)
		return
	}
	http.ServeFileFS(w, r, root, file)
}

func (h *PublicHandler) SpaceHome(w http.ResponseWriter, r *http.Request) {
	space, posts, _, ok := h.loadPosts(w, r, 1)
	if !ok {
		return
	}

	view := h.baseView(r, space)
	view.PageTitle = space.Site.SiteName
	view.MetaDescription = firstNonEmpty(space.Site.SEO.Description, space.Site.Tagline, space.Description)
	view.CanonicalURL = absoluteURL(r, view.HomeURL)
	view.Posts = posts
	view.AlternateLocales = alternateLocaleLinks(view, content.Entry{}, "")

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.theme.Render(w, "home.html", view); err != nil {
		http.Error(w, "failed to render site", http.StatusInternalServerError)
	}
}

func (h *PublicHandler) BlogList(w http.ResponseWriter, r *http.Request) {
	space, posts, pagination, ok := h.loadPosts(w, r, parsePage(r.URL.Query().Get("page")))
	if !ok {
		return
	}

	view := h.baseView(r, space)
	view.PageTitle = siteTitle("Blog", space.Site.SEO.TitleSuffix)
	view.MetaDescription = firstNonEmpty(space.Site.SEO.Description, space.Site.Tagline, space.Description)
	view.CanonicalURL = absoluteURL(r, view.BlogURL)
	view.Posts = posts
	view.Pagination = pagination
	view.AlternateLocales = alternateLocaleLinks(view, content.Entry{}, "blog")

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.theme.Render(w, "blog.html", view); err != nil {
		http.Error(w, "failed to render blog", http.StatusInternalServerError)
	}
}

func (h *PublicHandler) BlogPost(w http.ResponseWriter, r *http.Request) {
	space, entry, ok := h.loadEntry(w, r, collectionPosts)
	if !ok {
		return
	}

	view := h.baseView(r, space)
	view.Entry = entry
	view.EntryURL = view.LocaleBasePath + "/blog/" + entry.Slug
	view.PageTitle = siteTitle(entryTitle(entry), space.Site.SEO.TitleSuffix)
	view.MetaDescription = entryExcerpt(entry)
	if view.MetaDescription == "" {
		view.MetaDescription = firstNonEmpty(space.Site.SEO.Description, space.Site.Tagline, space.Description)
	}
	view.CanonicalURL = absoluteURL(r, view.EntryURL)
	view.AlternateLocales = alternateLocaleLinks(view, entry, "blog")
	if h.communications != nil {
		comments, err := h.communications.ListComments(r.Context(), space.Slug, space.Site.Collections.Posts, entry.Slug, false)
		if err == nil {
			view.Comments = mapCommentViews(comments)
		}
		view.CommentsActionURL = fmt.Sprintf("/api/v1/public/spaces/%s/comments/%s/%s", space.Slug, space.Site.Collections.Posts, entry.Slug)
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.theme.Render(w, "post.html", view); err != nil {
		http.Error(w, "failed to render post", http.StatusInternalServerError)
	}
}

func (h *PublicHandler) Links(w http.ResponseWriter, r *http.Request) {
	space, err := h.schema.GetPublicSpace(r.Context(), r.PathValue("space"))
	if err != nil {
		http.NotFound(w, r)
		return
	}

	links, listErr := h.content.ListPublishedEntries(r.Context(), space.Slug, space.Site.Collections.Links, r.PathValue("locale"), 1, 100)
	if listErr != nil && !errors.Is(listErr, content.ErrNotFound) {
		http.Error(w, "failed to load links", http.StatusInternalServerError)
		return
	}

	view := h.baseView(r, space)
	view.PageTitle = siteTitle("Links", space.Site.SEO.TitleSuffix)
	view.MetaDescription = firstNonEmpty(space.Site.SEO.Description, space.Site.Tagline, space.Description)
	view.CanonicalURL = absoluteURL(r, view.LinksURL)
	view.AlternateLocales = alternateLocaleLinks(view, content.Entry{}, "links")
	view.Links = buildCards(view.BasePath, "links", links.Entries)

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.theme.Render(w, "links.html", view); err != nil {
		http.Error(w, "failed to render links", http.StatusInternalServerError)
	}
}

func (h *PublicHandler) Page(w http.ResponseWriter, r *http.Request) {
	space, entry, ok := h.loadEntry(w, r, collectionPages)
	if !ok {
		return
	}

	view := h.baseView(r, space)
	view.Entry = entry
	view.EntryURL = view.LocaleBasePath + "/" + entry.Slug
	view.PageTitle = siteTitle(entryTitle(entry), space.Site.SEO.TitleSuffix)
	view.MetaDescription = entryExcerpt(entry)
	if view.MetaDescription == "" {
		view.MetaDescription = firstNonEmpty(space.Site.SEO.Description, space.Site.Tagline, space.Description)
	}
	view.CanonicalURL = absoluteURL(r, view.EntryURL)
	view.AlternateLocales = alternateLocaleLinks(view, entry, "page")

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.theme.Render(w, "page.html", view); err != nil {
		http.Error(w, "failed to render page", http.StatusInternalServerError)
	}
}

func (h *PublicHandler) RSS(w http.ResponseWriter, r *http.Request) {
	space, posts, _, ok := h.loadPosts(w, r, 1)
	if !ok {
		return
	}

	type item struct {
		Title       string `xml:"title"`
		Link        string `xml:"link"`
		Description string `xml:"description,omitempty"`
		GUID        string `xml:"guid"`
		PubDate     string `xml:"pubDate,omitempty"`
	}
	type channel struct {
		Title       string `xml:"title"`
		Link        string `xml:"link"`
		Description string `xml:"description,omitempty"`
		Items       []item `xml:"item"`
	}
	type rss struct {
		XMLName xml.Name `xml:"rss"`
		Version string   `xml:"version,attr"`
		Channel channel  `xml:"channel"`
	}

	items := make([]item, 0, len(posts))
	for _, post := range posts {
		pubDate := ""
		if post.PublishedAt != nil {
			pubDate = post.PublishedAt.Format(time.RFC1123Z)
		}
		items = append(items, item{
			Title:       post.Title,
			Link:        absoluteURL(r, post.URL),
			Description: post.Excerpt,
			GUID:        absoluteURL(r, post.URL),
			PubDate:     pubDate,
		})
	}

	feed := rss{
		Version: "2.0",
		Channel: channel{
			Title:       space.Site.SiteName,
			Link:        absoluteURL(r, h.localizedPathForSpace(r, space, r.PathValue("locale"), "")),
			Description: firstNonEmpty(space.Site.SEO.Description, space.Site.Tagline, space.Description),
			Items:       items,
		},
	}

	w.Header().Set("Content-Type", "application/rss+xml; charset=utf-8")
	_, _ = w.Write([]byte(xml.Header))
	encoder := xml.NewEncoder(w)
	encoder.Indent("", "  ")
	if err := encoder.Encode(feed); err != nil {
		http.Error(w, "failed to render rss", http.StatusInternalServerError)
	}
}

func (h *PublicHandler) Sitemap(w http.ResponseWriter, r *http.Request) {
	space, err := h.schema.GetPublicSpace(r.Context(), r.PathValue("space"))
	if err != nil {
		http.NotFound(w, r)
		return
	}

	posts, _ := h.content.ListPublishedEntries(r.Context(), space.Slug, space.Site.Collections.Posts, r.PathValue("locale"), 1, 100)
	pages, _ := h.content.ListPublishedEntries(r.Context(), space.Slug, space.Site.Collections.Pages, r.PathValue("locale"), 1, 100)

	type urlEntry struct {
		Loc     string `xml:"loc"`
		LastMod string `xml:"lastmod,omitempty"`
	}
	type urlSet struct {
		XMLName xml.Name   `xml:"urlset"`
		Xmlns   string     `xml:"xmlns,attr"`
		URLs    []urlEntry `xml:"url"`
	}

	urls := []urlEntry{
		{Loc: absoluteURL(r, h.localizedPathForSpace(r, space, r.PathValue("locale"), ""))},
		{Loc: absoluteURL(r, h.localizedPathForSpace(r, space, r.PathValue("locale"), "blog"))},
		{Loc: absoluteURL(r, h.localizedPathForSpace(r, space, r.PathValue("locale"), "links"))},
	}
	for _, entry := range posts.Entries {
		urls = append(urls, urlEntry{
			Loc:     absoluteURL(r, h.localizedPathForSpace(r, space, r.PathValue("locale"), "blog/"+entry.Slug)),
			LastMod: entryUpdated(entry).Format(time.RFC3339),
		})
	}
	for _, entry := range pages.Entries {
		urls = append(urls, urlEntry{
			Loc:     absoluteURL(r, h.localizedPathForSpace(r, space, r.PathValue("locale"), entry.Slug)),
			LastMod: entryUpdated(entry).Format(time.RFC3339),
		})
	}

	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	_, _ = w.Write([]byte(xml.Header))
	encoder := xml.NewEncoder(w)
	encoder.Indent("", "  ")
	if err := encoder.Encode(urlSet{Xmlns: "http://www.sitemaps.org/schemas/sitemap/0.9", URLs: urls}); err != nil {
		http.Error(w, "failed to render sitemap", http.StatusInternalServerError)
	}
}

func (h *PublicHandler) Robots(w http.ResponseWriter, r *http.Request) {
	space, err := h.schema.GetPublicSpace(r.Context(), r.PathValue("space"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = fmt.Fprintf(w, "User-agent: *\nAllow: /\nSitemap: %s\n", absoluteURL(r, h.localizedPathForSpace(r, space, r.PathValue("locale"), "sitemap.xml")))
}

func (h *PublicHandler) loadPosts(w http.ResponseWriter, r *http.Request, page int) (schema.Space, []theme.EntryCard, theme.Pagination, bool) {
	space, err := h.schema.GetPublicSpace(r.Context(), r.PathValue("space"))
	if err != nil {
		http.NotFound(w, r)
		return schema.Space{}, nil, theme.Pagination{}, false
	}

	result, err := h.content.ListPublishedEntries(r.Context(), space.Slug, space.Site.Collections.Posts, r.PathValue("locale"), page, space.Site.PostsPerPage)
	if err != nil && !errors.Is(err, content.ErrNotFound) {
		http.Error(w, "failed to load posts", http.StatusInternalServerError)
		return schema.Space{}, nil, theme.Pagination{}, false
	}
	if errors.Is(err, content.ErrNotFound) {
		result = content.ListResult{
			Page:  page,
			Limit: space.Site.PostsPerPage,
		}
	}

	basePath := localizedBasePathForSpace(r, space, r.PathValue("locale"))
	return space, buildCards(basePath, "posts", result.Entries), buildPagination(strings.TrimRight(basePath, "/")+"/blog", result.Page, result.Limit, result.Total), true
}

func (h *PublicHandler) loadEntry(w http.ResponseWriter, r *http.Request, kind entryCollectionKind) (schema.Space, content.Entry, bool) {
	space, err := h.schema.GetPublicSpace(r.Context(), r.PathValue("space"))
	if err != nil {
		http.NotFound(w, r)
		return schema.Space{}, content.Entry{}, false
	}

	collection := space.Site.Collections.Pages
	slug := r.PathValue("page")
	if kind == collectionPosts {
		collection = space.Site.Collections.Posts
		slug = r.PathValue("entry")
	}

	entry, err := h.content.GetPublishedEntryBySlug(r.Context(), space.Slug, collection, slug, r.PathValue("locale"))
	if err != nil {
		if errors.Is(err, content.ErrNotFound) {
			h.notFound(w, r, space)
			return schema.Space{}, content.Entry{}, false
		}
		http.Error(w, "failed to load entry", http.StatusInternalServerError)
		return schema.Space{}, content.Entry{}, false
	}

	return space, entry, true
}

func (h *PublicHandler) notFound(w http.ResponseWriter, r *http.Request, space schema.Space) {
	w.WriteHeader(http.StatusNotFound)
	view := h.baseView(r, space)
	view.PageTitle = siteTitle("Not Found", space.Site.SEO.TitleSuffix)
	view.MetaDescription = "Requested page not found."
	view.CanonicalURL = absoluteURL(r, view.CurrentPath)
	view.AlternateLocales = alternateLocaleLinks(view, content.Entry{}, "")
	if err := h.theme.Render(w, "404.html", view); err != nil {
		http.Error(w, "page not found", http.StatusNotFound)
	}
}

func (h *PublicHandler) baseView(r *http.Request, space schema.Space) theme.ViewData {
	basePath := "/" + space.Slug
	if domainMode, _ := r.Context().Value(domainModeKey).(bool); domainMode {
		basePath = ""
	}
	locale := normalizeLocale(r.PathValue("locale"))
	config := localizationConfig(space)
	currentLocale := schema.LocaleInfo{Code: locale, Label: strings.ToUpper(locale), Direction: "ltr"}
	for _, item := range config.Locales {
		if item.Code == locale {
			currentLocale = item
			break
		}
	}
	localeBasePath := localizedBasePathForSpace(r, space, locale)
	currentPath := r.URL.Path
	return theme.ViewData{
		Space:          space,
		Site:           space.Site,
		BasePath:       basePath,
		LocaleBasePath: localeBasePath,
		SiteURL:        absoluteURL(r, localeBasePath+"/"),
		CurrentPath:    currentPath,
		CurrentLocale:  currentLocale,
		Direction:      currentLocale.Direction,
		FeedURL:        absoluteURL(r, localeBasePath+"/rss.xml"),
		HomeURL:        localeBasePath + "/",
		BlogURL:        localeBasePath + "/blog",
		LinksURL:       localeBasePath + "/links",
		Navigation:     navigationForSpace(space, localeBasePath),
		Newsletter: theme.NewsletterSignup{
			ActionURL:   fmt.Sprintf("/api/v1/public/spaces/%s/newsletter/subscribe", space.Slug),
			Enabled:     true,
			Headline:    "Subscribe to updates",
			Description: "Get new posts and newsletters in your inbox.",
			SuccessHint: "Check your inbox for future issues. You can unsubscribe from any email.",
		},
	}
}

func mapCommentViews(comments []communications.Comment) []theme.CommentView {
	views := make([]theme.CommentView, 0, len(comments))
	for _, comment := range comments {
		views = append(views, theme.CommentView{
			ID:         comment.ID,
			AuthorName: comment.AuthorName,
			Body:       comment.Body,
			CreatedAt:  comment.CreatedAt,
			Replies:    mapCommentViews(comment.Replies),
		})
	}
	return views
}

func requestHost(r *http.Request) string {
	host := r.Host
	if parsed, _, err := net.SplitHostPort(host); err == nil {
		host = parsed
	}
	return strings.ToLower(strings.TrimSpace(host))
}

func localizedBasePath(r *http.Request, spaceSlug, locale string) string {
	basePath := "/" + spaceSlug
	if domainMode, _ := r.Context().Value(domainModeKey).(bool); domainMode {
		basePath = ""
	}
	if locale == "" {
		return strings.TrimRight(basePath, "/")
	}
	return strings.TrimRight(basePath, "/") + "/" + normalizeLocale(locale)
}

func (h *PublicHandler) localizedPath(r *http.Request, locale, suffix string) string {
	base := localizedBasePath(r, r.PathValue("space"), locale)
	suffix = strings.TrimPrefix(strings.TrimSpace(suffix), "/")
	if suffix == "" {
		return base + "/"
	}
	return base + "/" + suffix
}

func localizedBasePathForSpace(r *http.Request, space schema.Space, locale string) string {
	config := localizationConfig(space)
	if !config.Enabled || len(config.Locales) <= 1 {
		return localizedBasePath(r, space.Slug, "")
	}
	return localizedBasePath(r, space.Slug, locale)
}

func (h *PublicHandler) localizedPathForSpace(r *http.Request, space schema.Space, locale, suffix string) string {
	base := localizedBasePathForSpace(r, space, locale)
	suffix = strings.TrimPrefix(strings.TrimSpace(suffix), "/")
	if suffix == "" {
		if base == "" {
			return "/"
		}
		return strings.TrimRight(base, "/") + "/"
	}
	if base == "" {
		return "/" + suffix
	}
	return strings.TrimRight(base, "/") + "/" + suffix
}

func navigationForSpace(space schema.Space, basePath string) []schema.NavigationItem {
	if len(space.Site.Navigation) == 0 {
		return []schema.NavigationItem{
			{Label: "Home", URL: basePath + "/"},
			{Label: "Blog", URL: basePath + "/blog"},
			{Label: "Links", URL: basePath + "/links"},
		}
	}

	items := make([]schema.NavigationItem, 0, len(space.Site.Navigation))
	for _, item := range space.Site.Navigation {
		next := item
		if strings.HasPrefix(next.URL, "/") && !strings.HasPrefix(next.URL, basePath+"/") && next.URL != basePath {
			next.URL = basePath + next.URL
		}
		items = append(items, next)
	}
	return items
}

func alternateLocaleLinks(view theme.ViewData, entry content.Entry, kind string) []theme.AlternateLocale {
	if !view.Site.Localization.Enabled || len(view.Site.Localization.Locales) <= 1 {
		return nil
	}
	links := make([]theme.AlternateLocale, 0, len(view.Site.Localization.Locales))
	for _, locale := range view.Site.Localization.Locales {
		url := view.BasePath + "/" + locale.Code + "/"
		if view.BasePath == "" {
			url = "/" + locale.Code + "/"
		}
		switch kind {
		case "blog":
			url = strings.TrimRight(url, "/") + "/blog"
		case "links":
			url = strings.TrimRight(url, "/") + "/links"
		case "page":
			url = strings.TrimRight(url, "/")
		}
		if entry.ID != "" {
			for _, translation := range entry.Translations {
				if translation.Locale != locale.Code {
					continue
				}
				switch kind {
				case "blog":
					url = strings.TrimRight(url, "/") + "/blog/" + translation.Slug
				case "page":
					url = strings.TrimRight(url, "/") + "/" + translation.Slug
				}
				break
			}
		}
		links = append(links, theme.AlternateLocale{Code: locale.Code, URL: url})
	}
	return links
}

func localizationConfig(space schema.Space) schema.LocalizationConfig {
	config := space.Site.Localization
	if len(config.Locales) == 0 {
		config = schema.LocalizationConfig{
			Enabled:       false,
			DefaultLocale: "en",
			Locales: []schema.LocaleInfo{
				{Code: "en", Label: "English", Direction: "ltr"},
			},
		}
	}
	if strings.TrimSpace(config.DefaultLocale) == "" {
		config.DefaultLocale = config.Locales[0].Code
	}
	if !config.Enabled {
		defaultLocale := normalizeLocale(config.DefaultLocale)
		current := schema.LocaleInfo{Code: defaultLocale, Label: strings.ToUpper(defaultLocale), Direction: "ltr"}
		for _, locale := range config.Locales {
			if locale.Code == defaultLocale {
				current = locale
				break
			}
		}
		config.Locales = []schema.LocaleInfo{current}
	}
	return config
}

func localeExists(config schema.LocalizationConfig, locale string) bool {
	for _, item := range config.Locales {
		if item.Code == locale {
			return true
		}
	}
	return false
}

func normalizeLocale(value string) string {
	value = strings.TrimSpace(strings.ToLower(value))
	value = strings.ReplaceAll(value, "_", "-")
	return value
}

func buildCards(basePath, collection string, entries []content.Entry) []theme.EntryCard {
	cards := make([]theme.EntryCard, 0, len(entries))
	for _, entry := range entries {
		url := basePath + "/" + entry.Slug
		if collection == "posts" {
			url = basePath + "/blog/" + entry.Slug
		}
		if collection == "links" {
			url = stringValue(entry.Data["url"])
		}
		cards = append(cards, theme.EntryCard{
			Entry:       entry,
			URL:         url,
			Title:       entryTitle(entry),
			Excerpt:     entryExcerpt(entry),
			PublishedAt: entry.PublishedAt,
		})
	}
	return cards
}

func buildPagination(baseURL string, page, limit, total int) theme.Pagination {
	if limit <= 0 {
		limit = 10
	}
	totalPages := int(math.Ceil(float64(total) / float64(limit)))
	if totalPages < 1 {
		totalPages = 1
	}
	pagination := theme.Pagination{
		Page:       page,
		TotalPages: totalPages,
	}
	if page > 1 {
		pagination.HasPrev = true
		pagination.PrevURL = pageURL(baseURL, page-1)
	}
	if page < totalPages {
		pagination.HasNext = true
		pagination.NextURL = pageURL(baseURL, page+1)
	}
	return pagination
}

func pageURL(baseURL string, page int) string {
	if page <= 1 {
		return baseURL
	}
	return baseURL + "?page=" + strconv.Itoa(page)
}

func parsePage(raw string) int {
	value, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || value < 1 {
		return 1
	}
	return value
}

func absoluteURL(r *http.Request, relativePath string) string {
	scheme := r.Header.Get("X-Forwarded-Proto")
	if scheme == "" {
		scheme = "http"
		if r.TLS != nil {
			scheme = "https"
		}
	}
	host := r.Host
	if host == "" {
		host = "localhost"
	}
	base := url.URL{
		Scheme: scheme,
		Host:   host,
		Path:   relativePath,
	}
	return base.String()
}

func siteTitle(title, suffix string) string {
	title = strings.TrimSpace(title)
	suffix = strings.TrimSpace(suffix)
	switch {
	case title == "":
		return suffix
	case suffix == "":
		return title
	case title == suffix:
		return title
	default:
		return title + " | " + suffix
	}
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func entryTitle(entry content.Entry) string {
	return firstNonEmpty(stringValue(entry.Data["title"]), entry.Slug, entry.ID)
}

func entryExcerpt(entry content.Entry) string {
	if value := strings.TrimSpace(stringValue(entry.Data["excerpt"])); value != "" {
		return value
	}
	for _, text := range entry.PlainText {
		if value := strings.TrimSpace(text); value != "" {
			return truncate(value, 180)
		}
	}
	return ""
}

func truncate(value string, limit int) string {
	if len(value) <= limit {
		return value
	}
	return strings.TrimSpace(value[:limit]) + "..."
}

func stringValue(value any) string {
	if text, ok := value.(string); ok {
		return text
	}
	return ""
}

func entryUpdated(entry content.Entry) time.Time {
	if entry.PublishedAt != nil {
		return *entry.PublishedAt
	}
	return entry.UpdatedAt
}

type entryCollectionKind string

const (
	collectionPosts entryCollectionKind = "posts"
	collectionPages entryCollectionKind = "pages"
)

func pathSegments(path string) []string {
	path = strings.TrimSpace(path)
	if path == "" || path == "/" {
		return nil
	}
	return strings.Split(strings.Trim(path, "/"), "/")
}
