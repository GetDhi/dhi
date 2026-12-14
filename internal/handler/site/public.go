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

	"dhi/internal/analytics"
	"dhi/internal/blogsamples"
	"dhi/internal/communications"
	"dhi/internal/content"
	"dhi/internal/forms"
	"dhi/internal/regional"
	"dhi/internal/schema"
	"dhi/internal/theme"
	"dhi/internal/themedef"
)

type PublicHandler struct {
	schema         *schema.Service
	content        *content.Service
	communications *communications.Service
	forms          *forms.Service
	theme          *theme.Service
	analytics      *analytics.Service
}

type contextKey string

const domainModeKey contextKey = "domain_mode"
const pageTrackInfoKey contextKey = "page_track_info"
const visitorIDKey contextKey = "visitor_id"

type pageTrackInfo struct {
	spaceID string
	entryID string
	path    string
}

type trackingResponseWriter struct {
	http.ResponseWriter
	status int
}

func (w *trackingResponseWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

func (w *trackingResponseWriter) Write(data []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	return w.ResponseWriter.Write(data)
}

func NewPublicHandler(schemaService *schema.Service, contentService *content.Service, communicationsService *communications.Service, formsService *forms.Service, themeService *theme.Service, analyticsService *analytics.Service) *PublicHandler {
	return &PublicHandler{
		schema:         schemaService,
		content:        contentService,
		communications: communicationsService,
		forms:          formsService,
		theme:          themeService,
		analytics:      analyticsService,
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
	tracker := &pageTrackInfo{
		spaceID: space.ID,
		path:    r.URL.Path,
	}
	r = r.WithContext(context.WithValue(r.Context(), pageTrackInfoKey, tracker))
	tw := &trackingResponseWriter{ResponseWriter: w, status: http.StatusOK}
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
			http.Redirect(tw, r, target, http.StatusTemporaryRedirect)
			return true
		}
		r.SetPathValue("locale", config.DefaultLocale)
		switch {
		case len(segments) >= 2 && segments[0] == "_themes":
			r.SetPathValue("theme", segments[1])
			r.SetPathValue("path", strings.Join(segments[2:], "/"))
			h.ThemeAsset(tw, r)
			return true
		case len(segments) == 1 && segments[0] == "robots.txt":
			h.Robots(tw, r)
			return true
		case len(segments) == 0:
			r = h.prepareTrackedPage(tw, r)
			h.SpaceHome(tw, r)
			h.trackServedPage(tw, r)
			return true
		case len(segments) == 1 && segments[0] == "blog":
			r = h.prepareTrackedPage(tw, r)
			h.BlogList(tw, r)
			h.trackServedPage(tw, r)
			return true
		case len(segments) == 2 && (segments[0] == "authors" || segments[0] == "topics"):
			r.SetPathValue("profile_kind", segments[0])
			r.SetPathValue("profile_slug", segments[1])
			h.ProfileArchive(tw, r)
			return true
		case len(segments) == 2 && segments[0] == "blog":
			r.SetPathValue("entry", segments[1])
			r = h.prepareTrackedPage(tw, r)
			h.BlogPost(tw, r)
			h.trackServedPage(tw, r)
			return true
		case len(segments) == 1 && segments[0] == "links":
			r = h.prepareTrackedPage(tw, r)
			h.Links(tw, r)
			h.trackServedPage(tw, r)
			return true
		case len(segments) == 1 && segments[0] == "search":
			r = h.prepareTrackedPage(tw, r)
			h.Search(tw, r)
			h.trackServedPage(tw, r)
			return true
		case len(segments) == 2 && segments[0] == "forms":
			r.SetPathValue("collection", segments[1])
			r = h.prepareTrackedPage(tw, r)
			h.FormPage(tw, r)
			h.trackServedPage(tw, r)
			return true
		case len(segments) == 1 && segments[0] == "rss.xml":
			h.RSS(tw, r)
			return true
		case len(segments) == 1 && segments[0] == "sitemap.xml":
			h.Sitemap(tw, r)
			return true
		case len(segments) == 1:
			r.SetPathValue("page", segments[0])
			r = h.prepareTrackedPage(tw, r)
			h.Page(tw, r)
			h.trackServedPage(tw, r)
			return true
		default:
			return false
		}
	}

	switch {
	case len(segments) >= 2 && segments[0] == "_themes":
		r.SetPathValue("theme", segments[1])
		r.SetPathValue("path", strings.Join(segments[2:], "/"))
		h.ThemeAsset(tw, r)
		return true
	case len(segments) == 1 && segments[0] == "robots.txt":
		r.SetPathValue("locale", config.DefaultLocale)
		h.Robots(tw, r)
		return true
	case len(segments) == 0:
		http.Redirect(tw, r, h.localizedPath(r, config.DefaultLocale, ""), http.StatusTemporaryRedirect)
		return true
	case !localeExists(config, normalizeLocale(segments[0])):
		http.Redirect(tw, r, h.localizedPath(r, config.DefaultLocale, strings.Join(segments, "/")), http.StatusTemporaryRedirect)
		return true
	}

	locale := normalizeLocale(segments[0])
	r.SetPathValue("locale", locale)
	segments = segments[1:]

	switch {
	case len(segments) == 0:
		r = h.prepareTrackedPage(tw, r)
		h.SpaceHome(tw, r)
		h.trackServedPage(tw, r)
		return true
	case len(segments) == 1 && segments[0] == "blog":
		r = h.prepareTrackedPage(tw, r)
		h.BlogList(tw, r)
		h.trackServedPage(tw, r)
		return true
	case len(segments) == 2 && (segments[0] == "authors" || segments[0] == "topics"):
		r.SetPathValue("profile_kind", segments[0])
		r.SetPathValue("profile_slug", segments[1])
		h.ProfileArchive(tw, r)
		return true
	case len(segments) == 2 && segments[0] == "blog":
		r.SetPathValue("entry", segments[1])
		r = h.prepareTrackedPage(tw, r)
		h.BlogPost(tw, r)
		h.trackServedPage(tw, r)
		return true
	case len(segments) == 1 && segments[0] == "links":
		r = h.prepareTrackedPage(tw, r)
		h.Links(tw, r)
		h.trackServedPage(tw, r)
		return true
	case len(segments) == 1 && segments[0] == "search":
		r = h.prepareTrackedPage(tw, r)
		h.Search(tw, r)
		h.trackServedPage(tw, r)
		return true
	case len(segments) == 2 && segments[0] == "forms":
		r.SetPathValue("collection", segments[1])
		r = h.prepareTrackedPage(tw, r)
		h.FormPage(tw, r)
		h.trackServedPage(tw, r)
		return true
	case len(segments) == 1 && segments[0] == "rss.xml":
		h.RSS(tw, r)
		return true
	case len(segments) == 1 && segments[0] == "sitemap.xml":
		h.Sitemap(tw, r)
		return true
	case len(segments) == 1 && segments[0] == "robots.txt":
		h.Robots(tw, r)
		return true
	case len(segments) == 1:
		r.SetPathValue("page", segments[0])
		r = h.prepareTrackedPage(tw, r)
		h.Page(tw, r)
		h.trackServedPage(tw, r)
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
	_ = space
	key := strings.TrimSpace(strings.ToLower(r.PathValue("theme")))
	if _, ok := themedef.Lookup(key); !ok {
		http.NotFound(w, r)
		return
	}
	root, err := h.theme.StaticFS(key)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	file := strings.TrimPrefix(r.PathValue("path"), "/")
	if file == "" {
		http.NotFound(w, r)
		return
	}
	if svg, ok := blogsamples.Image(file); ok && key == "default" {
		w.Header().Set("Content-Type", "image/svg+xml")
		w.Header().Set("Cache-Control", "public,max-age=3600")
		_, _ = w.Write([]byte(svg))
		return
	}

	http.ServeFileFS(w, r, root, file)
}

func (h *PublicHandler) SpaceHome(w http.ResponseWriter, r *http.Request) {
	space, posts, pagination, ok := h.loadPosts(w, r, parsePage(r.URL.Query().Get("page")))
	if !ok {
		return
	}

	view := h.baseView(r, space)
	view.PageTitle = space.Site.SiteName
	view.MetaDescription = firstNonEmpty(space.Site.SEO.Description, space.Site.Tagline, space.Description)
	view.CanonicalURL = absoluteURL(r, pageURL(view.HomeURL, pagination.Page))
	view.Pagination = pagination
	if view.Pagination.HasPrev {
		view.Pagination.PrevURL = pageURL(view.HomeURL, pagination.Page-1)
	}
	if view.Pagination.HasNext {
		view.Pagination.NextURL = pageURL(view.HomeURL, pagination.Page+1)
	}
	view.Posts = h.enrichCards(r, space, posts)
	view.AlternateLocales = alternateLocaleLinks(view, content.Entry{}, "")

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.theme.Render(w, "home.html", view); err != nil {
		http.Error(w, "failed to render site", http.StatusInternalServerError)
		return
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
	view.CanonicalURL = absoluteURL(r, pageURL(view.BlogURL, pagination.Page))
	view.Posts = h.enrichCards(r, space, posts)
	view.Pagination = pagination
	view.AlternateLocales = alternateLocaleLinks(view, content.Entry{}, "blog")

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.theme.Render(w, "blog.html", view); err != nil {
		http.Error(w, "failed to render blog", http.StatusInternalServerError)
		return
	}
}

func (h *PublicHandler) BlogPost(w http.ResponseWriter, r *http.Request) {
	space, entry, ok := h.loadEntry(w, r, collectionPosts)
	if !ok {
		return
	}

	view := h.baseView(r, space)
	view.Entry = entry
	cards := h.enrichCards(r, space, buildCards(view.LocaleBasePath, "posts", []content.Entry{entry}))
	if len(cards) > 0 {
		view.Article = cards[0]
	}
	view.EntryURL = view.LocaleBasePath + "/blog/" + entry.Slug
	view.PageTitle = siteTitle(firstNonEmpty(stringValue(entry.Data["seo_title"]), entryTitle(entry)), space.Site.SEO.TitleSuffix)
	view.MetaDescription = firstNonEmpty(stringValue(entry.Data["seo_description"]), entryExcerpt(entry))
	if view.MetaDescription == "" {
		view.MetaDescription = firstNonEmpty(space.Site.SEO.Description, space.Site.Tagline, space.Description)
	}
	view.CanonicalURL = absoluteURL(r, view.EntryURL)
	view.AlternateLocales = alternateLocaleLinks(view, entry, "blog")
	h.setTrackedEntry(r, entry.ID, view.EntryURL)
	h.attachPublicComments(r, &view, space, space.Site.Collections.Posts, entry)

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.theme.Render(w, "post.html", view); err != nil {
		http.Error(w, "failed to render post", http.StatusInternalServerError)
		return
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
		h.publicError(w, r, space, "We couldn’t load the links. Please try again.")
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
		return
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
	view.PageTitle = siteTitle(firstNonEmpty(stringValue(entry.Data["seo_title"]), entryTitle(entry)), space.Site.SEO.TitleSuffix)
	view.MetaDescription = firstNonEmpty(stringValue(entry.Data["seo_description"]), entryExcerpt(entry))
	if view.MetaDescription == "" {
		view.MetaDescription = firstNonEmpty(space.Site.SEO.Description, space.Site.Tagline, space.Description)
	}
	view.CanonicalURL = absoluteURL(r, view.EntryURL)
	view.AlternateLocales = alternateLocaleLinks(view, entry, "page")
	h.setTrackedEntry(r, entry.ID, view.EntryURL)
	h.attachPublicComments(r, &view, space, space.Site.Collections.Pages, entry)

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.theme.Render(w, "page.html", view); err != nil {
		http.Error(w, "failed to render page", http.StatusInternalServerError)
		return
	}
}

func (h *PublicHandler) attachPublicComments(r *http.Request, view *theme.ViewData, space schema.Space, collectionName string, entry content.Entry) {
	if h.communications == nil || view == nil {
		return
	}
	comments, presentation, err := h.communications.PublicListComments(r.Context(), space.Slug, collectionName, entry.Slug)
	if err != nil {
		return
	}
	replyLabel := firstNonEmpty(
		stringValue(theme.EffectiveOptions(space.Site)["comments_reply_label"]),
		"Reply",
	)
	view.Comments = mapCommentViews(comments, 0, presentation, replyLabel, space.Site.Regional)
	view.CommentPresentation = theme.CommentPresentation{
		Enabled:            presentation.Policy.Enabled,
		CommentsOpen:       presentation.CommentsOpen,
		FormEnabled:        presentation.FormEnabled,
		ClosedReason:       presentation.ClosedReason,
		RequireLogin:       presentation.RequireLogin,
		EmailRequired:      presentation.EmailRequired,
		AnonymousAllowed:   presentation.AnonymousAllowed,
		RequiresModeration: presentation.RequiresModeration,
		RepliesEnabled:     presentation.Policy.RepliesEnabled,
		MaxNestingDepth:    presentation.Policy.MaxNestingDepth,
	}
	view.CommentsActionURL = fmt.Sprintf("/api/v1/public/spaces/%s/comments/%s/%s", space.Slug, collectionName, entry.Slug)
	if view.StaticExport {
		var disableReplies func([]theme.CommentView)
		disableReplies = func(items []theme.CommentView) {
			for i := range items {
				items[i].CanReply = false
				disableReplies(items[i].Replies)
			}
		}
		disableReplies(view.Comments)
	}
}

func (h *PublicHandler) Search(w http.ResponseWriter, r *http.Request) {
	space, err := h.schema.GetPublicSpace(r.Context(), r.PathValue("space"))
	if err != nil {
		http.NotFound(w, r)
		return
	}

	view := h.baseView(r, space)
	view.SearchQuery = strings.TrimSpace(r.URL.Query().Get("q"))
	view.PageTitle = siteTitle("Search", space.Site.SEO.TitleSuffix)
	view.MetaDescription = firstNonEmpty(space.Site.SEO.Description, space.Site.Tagline, space.Description)
	view.CanonicalURL = absoluteURL(r, view.SearchURL)
	view.AlternateLocales = alternateLocaleLinks(view, content.Entry{}, "search")
	if view.SearchQuery != "" {
		results, err := h.content.SearchPublishedEntries(r.Context(), space.Slug, r.PathValue("locale"), view.SearchQuery, 12)
		if err != nil {
			http.Error(w, "failed to search content", http.StatusInternalServerError)
			return
		}
		view.SearchResults = make([]theme.SearchResult, 0, len(results))
		for _, result := range results {
			view.SearchResults = append(view.SearchResults, theme.SearchResult{
				Kind:    result.Kind,
				Title:   result.Title,
				Excerpt: result.Excerpt,
				URL:     strings.TrimRight(view.LocaleBasePath, "/") + result.URL,
			})
		}
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.theme.Render(w, "search.html", view); err != nil {
		http.Error(w, "failed to render search", http.StatusInternalServerError)
		return
	}
}

func (h *PublicHandler) FormPage(w http.ResponseWriter, r *http.Request) {
	space, err := h.schema.GetPublicSpace(r.Context(), r.PathValue("space"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if h.forms == nil {
		http.NotFound(w, r)
		return
	}

	formDef, err := h.forms.PublicForm(r.Context(), space.Slug, r.PathValue("collection"), requestBase(r))
	if err != nil {
		if errors.Is(err, forms.ErrNotFound) || errors.Is(err, forms.ErrForbidden) {
			h.notFound(w, r, space)
			return
		}
		http.Error(w, "failed to load form", http.StatusInternalServerError)
		return
	}

	view := h.baseView(r, space)
	view.PageTitle = siteTitle(formDef.CollectionLabel, space.Site.SEO.TitleSuffix)
	view.MetaDescription = firstNonEmpty(space.Site.SEO.Description, space.Site.Tagline, space.Description)
	view.CanonicalURL = absoluteURL(r, h.localizedPathForSpace(r, space, r.PathValue("locale"), "forms/"+formDef.CollectionName))
	view.AlternateLocales = alternateLocaleLinks(view, content.Entry{}, "forms/"+formDef.CollectionName)
	view.Form = &theme.PublicFormView{
		CollectionName:  formDef.CollectionName,
		CollectionLabel: formDef.CollectionLabel,
		ActionURL:       formDef.ActionURL,
		SuccessMessage:  formDef.SuccessMessage,
		RedirectURL:     formDef.RedirectURL,
		CaptchaProvider: formDef.CaptchaProvider,
		CaptchaSiteKey:  formDef.CaptchaSiteKey,
		Fields:          make([]theme.PublicFormField, 0, len(formDef.Fields)),
	}
	for _, field := range formDef.Fields {
		view.Form.Fields = append(view.Form.Fields, theme.PublicFormField{
			Name:        field.Name,
			Label:       field.Label,
			Type:        field.Type,
			Required:    field.Required,
			Placeholder: field.Placeholder,
			Options:     field.Options,
		})
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.theme.Render(w, "form.html", view); err != nil {
		http.Error(w, "failed to render form", http.StatusInternalServerError)
		return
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

	for _, kind := range []string{"authors", "topics"} {
		profiles, err := h.content.ListPublishedEntries(r.Context(), space.Slug, kind, r.PathValue("locale"), 1, 100)
		if err != nil {
			continue
		}
		for _, entry := range profiles.Entries {
			urls = append(urls, urlEntry{Loc: absoluteURL(r, h.localizedPathForSpace(r, space, r.PathValue("locale"), kind+"/"+entry.Slug)), LastMod: entryUpdated(entry).Format(time.RFC3339)})
		}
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

	result, err := h.content.ListPublishedEntriesFiltered(r.Context(), space.Slug, space.Site.Collections.Posts, r.PathValue("locale"), page, space.Site.PostsPerPage, "", "", strings.TrimRight(r.URL.Path, "/") == strings.TrimRight(localizedBasePathForSpace(r, space, r.PathValue("locale")), "/"))
	if err != nil && !errors.Is(err, content.ErrNotFound) {
		h.publicError(w, r, space, "We couldn’t load the posts. Please try again.")
		return schema.Space{}, nil, theme.Pagination{}, false
	}
	if errors.Is(err, content.ErrNotFound) {
		result = content.ListResult{
			Page:  page,
			Limit: space.Site.PostsPerPage,
		}
	}

	limit := result.Limit
	if limit < 1 {
		limit = 10
	}
	if page > 1 && page > (result.Total+limit-1)/limit {
		h.notFound(w, r, space)
		return schema.Space{}, nil, theme.Pagination{}, false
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
		h.publicError(w, r, space, "We couldn’t load this page. Please try again.")
		return schema.Space{}, content.Entry{}, false
	}

	return space, entry, true
}

func (h *PublicHandler) notFound(w http.ResponseWriter, r *http.Request, space schema.Space) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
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
	currentLocale.Label = firstNonEmpty(currentLocale.Label, strings.ToUpper(locale))
	localeBasePath := localizedBasePathForSpace(r, space, locale)
	currentPath := r.URL.Path
	footer := space
	footer.Site.Navigation = space.Site.FooterNavigation
	if len(space.Site.FooterNavigation) > 0 {
		space.Site.FooterNavigation = navigationForSpace(footer, localeBasePath)
	}
	social := space
	social.Site.Navigation = space.Site.SocialLinks
	if len(space.Site.SocialLinks) > 0 {
		space.Site.SocialLinks = navigationForSpace(social, localeBasePath)
	}
	space.Site.Theme.Settings = theme.EffectiveOptions(space.Site)
	return theme.ViewData{
		StaticExport:     r.Context().Value(staticExportKey) == true,
		Space:            space,
		Site:             space.Site,
		BasePath:         basePath,
		LocaleBasePath:   localeBasePath,
		SiteURL:          absoluteURL(r, localeBasePath+"/"),
		CurrentPath:      currentPath,
		CurrentLocale:    currentLocale,
		AlternateLocales: alternateLocaleLinks(theme.ViewData{Site: space.Site, BasePath: basePath}, content.Entry{}, ""),
		Direction:        currentLocale.Direction,
		FeedURL:          absoluteURL(r, localeBasePath+"/rss.xml"),
		HomeURL:          localeBasePath + "/",
		BlogURL:          localeBasePath + "/blog",
		LinksURL:         localeBasePath + "/links",
		SearchURL:        localeBasePath + "/search",
		Navigation:       navigationForSpace(space, localeBasePath),
		Newsletter: theme.NewsletterSignup{
			ActionURL:   fmt.Sprintf("/api/v1/public/spaces/%s/newsletter/subscribe", space.Slug),
			Enabled:     space.Site.Publication["newsletter_enabled"] != false,
			Headline:    "Subscribe to updates",
			Description: "Get new posts and newsletters in your inbox.",
			SuccessHint: "Check your inbox for future issues. You can unsubscribe from any email.",
		},
	}
}

func mapCommentViews(comments []communications.Comment, depth int, presentation communications.PublicCommentPresentation, replyLabel string, regions ...regional.Settings) []theme.CommentView {
	region := regional.Default()
	if len(regions) > 0 {
		region = regions[0]
	}
	views := make([]theme.CommentView, 0, len(comments))
	for _, comment := range comments {
		canReply := presentation.FormEnabled &&
			presentation.Policy.RepliesEnabled &&
			depth+1 < presentation.Policy.MaxNestingDepth
		views = append(views, theme.CommentView{
			Regional:   region,
			ID:         comment.ID,
			AuthorName: comment.AuthorName,
			Body:       comment.Body,
			CreatedAt:  comment.CreatedAt,
			Depth:      depth,
			CanReply:   canReply,
			ReplyLabel: replyLabel,
			Replies:    mapCommentViews(comment.Replies, depth+1, presentation, replyLabel, region),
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

func requestBase(r *http.Request) string {
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	if forwarded := strings.TrimSpace(r.Header.Get("X-Forwarded-Proto")); forwarded != "" {
		scheme = forwarded
	}
	host := strings.TrimSpace(r.Host)
	if host == "" {
		return ""
	}
	return scheme + "://" + host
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
	if space.Site.Navigation == nil {
		return []schema.NavigationItem{
			{Label: "Home", URL: basePath + "/"},
			{Label: "Blog", URL: basePath + "/blog"},
			{Label: "Links", URL: basePath + "/links"},
			{Label: "Search", URL: basePath + "/search"},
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
		case "search":
			url = strings.TrimRight(url, "/") + "/search"
		case "page":
			url = strings.TrimRight(url, "/")
		default:
			if strings.HasPrefix(kind, "forms/") {
				url = strings.TrimRight(url, "/") + "/" + kind
			}
		}
		if entry.ID != "" {
			// A missing or unpublished translation leads to that locale's home.
			url = view.BasePath + "/" + locale.Code + "/"
			for _, translation := range entry.Translations {
				if translation.Locale != locale.Code || translation.Status != "published" {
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
		if entry.ID != "" && locale.Code == entry.Locale {
			if kind == "blog" {
				url = view.BasePath + "/" + locale.Code + "/blog/" + entry.Slug
			} else if kind == "page" {
				url = view.BasePath + "/" + locale.Code + "/" + entry.Slug
			}
		}
		links = append(links, theme.AlternateLocale{Code: locale.Code, URL: url, Label: firstNonEmpty(locale.Label, strings.ToUpper(locale.Code)), Direction: firstNonEmpty(locale.Direction, "ltr")})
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

func (h *PublicHandler) trackServedPage(w http.ResponseWriter, r *http.Request) {
	if h.analytics == nil || r.Method != http.MethodGet {
		return
	}
	tracker, _ := r.Context().Value(pageTrackInfoKey).(*pageTrackInfo)
	if tracker == nil || strings.TrimSpace(tracker.spaceID) == "" {
		return
	}
	if tw, ok := w.(*trackingResponseWriter); ok {
		contentType := strings.ToLower(strings.TrimSpace(tw.Header().Get("Content-Type")))
		if tw.status < 200 || tw.status >= 300 || !strings.HasPrefix(contentType, "text/html") {
			return
		}
	}
	visitorID, _ := r.Context().Value(visitorIDKey).(string)
	if strings.TrimSpace(visitorID) == "" {
		visitorID = readVisitorID(r)
	}
	if strings.TrimSpace(visitorID) == "" {
		return
	}
	_ = h.analytics.TrackPageView(r.Context(), analytics.TrackPageViewInput{
		SpaceID:   tracker.spaceID,
		EntryID:   tracker.entryID,
		Path:      firstNonEmptyPath(tracker.path, r.URL.Path),
		Locale:    r.PathValue("locale"),
		Host:      requestHost(r),
		Referrer:  r.Referer(),
		UserAgent: r.UserAgent(),
		VisitorID: visitorID,
		ViewedAt:  time.Now().UTC(),
	})
}

func (h *PublicHandler) prepareTrackedPage(w http.ResponseWriter, r *http.Request) *http.Request {
	if h.analytics == nil || r.Method != http.MethodGet {
		return r
	}
	visitorID := readVisitorID(r)
	if strings.TrimSpace(visitorID) == "" {
		var err error
		visitorID, err = analytics.GenerateVisitorID()
		if err != nil {
			return r
		}
		http.SetCookie(w, &http.Cookie{
			Name:     "dhi_vid",
			Value:    visitorID,
			Path:     "/",
			HttpOnly: true,
			SameSite: http.SameSiteLaxMode,
			MaxAge:   60 * 60 * 24 * 365,
			Secure:   r.TLS != nil,
		})
	}
	return r.WithContext(context.WithValue(r.Context(), visitorIDKey, visitorID))
}

func (h *PublicHandler) setTrackedEntry(r *http.Request, entryID, path string) {
	tracker, _ := r.Context().Value(pageTrackInfoKey).(*pageTrackInfo)
	if tracker == nil {
		return
	}
	tracker.entryID = strings.TrimSpace(entryID)
	if strings.TrimSpace(path) != "" {
		tracker.path = path
	}
}

func readVisitorID(r *http.Request) string {
	cookie, err := r.Cookie("dhi_vid")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(cookie.Value)
}

func firstNonEmptyPath(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return "/"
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
			Entry:          entry,
			URL:            url,
			Title:          entryTitle(entry),
			Excerpt:        entryExcerpt(entry),
			PublishedAt:    entry.PublishedAt,
			Image:          firstNonEmpty(entry.PlainText["featured_image_url"], entry.PlainText["hero_image_url"], entry.PlainText["cover_image_url"]),
			ImageAlt:       firstNonEmpty(stringValue(entry.Data["image_alt"]), entry.PlainText["featured_image_alt"], entry.PlainText["hero_image_alt"], entry.PlainText["cover_image_alt"]),
			Caption:        stringValue(entry.Data["image_caption"]),
			Featured:       entry.Data["featured"] == true,
			ReadingMinutes: readingMinutes(entry),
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
	chars := []rune(value)
	if limit < 0 {
		limit = 0
	}
	if len(chars) <= limit {
		return value
	}
	return strings.TrimSpace(string(chars[:limit])) + "..."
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

func readingMinutes(entry content.Entry) int {
	n := (len(strings.Fields(entry.PlainText["body"])) + 224) / 225
	if n < 1 {
		n = 1
	}
	return n
}
func relationIDs(value any) []string {
	out := []string{}
	switch v := value.(type) {
	case string:
		if v != "" {
			out = append(out, v)
		}
	case []string:
		out = v
	case []any:
		for _, id := range v {
			if text, ok := id.(string); ok {
				out = append(out, text)
			}
		}
	}
	return out
}
func (h *PublicHandler) enrichCards(r *http.Request, space schema.Space, cards []theme.EntryCard) []theme.EntryCard {
	for i := range cards {
		if cards[i].PublishedAt != nil {
			cards[i].DateLabel = space.Site.Regional.Date(*cards[i].PublishedAt)
		}
	}
	for i := range cards {
		if cards[i].PublishedAt != nil {
			cards[i].DateLabel = space.Site.Regional.Date(*cards[i].PublishedAt)
		}
	}
	for _, kind := range []string{"authors", "topics"} {
		ids := []string{}
		seen := map[string]bool{}
		for _, card := range cards {
			for _, id := range cardRelationIDs(card.Entry, kind) {
				if !seen[id] {
					ids = append(ids, id)
					seen[id] = true
				}
			}
		}
		profiles, err := h.content.PublishedProfiles(r.Context(), space.Slug, kind, r.PathValue("locale"), ids)
		if err != nil {
			continue
		}
		for i := range cards {
			for _, id := range cardRelationIDs(cards[i].Entry, kind) {
				if profile, ok := profiles[id]; ok {
					link := theme.PersonLink{Name: firstNonEmpty(stringValue(profile.Data["name"]), entryTitle(profile)), URL: localizedBasePathForSpace(r, space, r.PathValue("locale")) + "/" + kind + "/" + profile.Slug}
					if kind == "authors" {
						cards[i].Authors = append(cards[i].Authors, link)
					} else {
						cards[i].Topics = append(cards[i].Topics, link)
					}
				}
			}
		}
	}
	return cards
}
func (h *PublicHandler) ProfileArchive(w http.ResponseWriter, r *http.Request) {
	space, err := h.schema.GetPublicSpace(r.Context(), r.PathValue("space"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	kind := r.PathValue("profile_kind")
	profile, err := h.content.GetPublishedEntryBySlug(r.Context(), space.Slug, kind, r.PathValue("profile_slug"), r.PathValue("locale"))
	if err != nil {
		if errors.Is(err, content.ErrNotFound) {
			h.notFound(w, r, space)
		} else {
			http.Error(w, "Unable to load this archive. Please try again.", 500)
		}
		return
	}
	result, err := h.content.ListPublishedEntriesFiltered(r.Context(), space.Slug, space.Site.Collections.Posts, r.PathValue("locale"), parsePage(r.URL.Query().Get("page")), space.Site.PostsPerPage, kind, profile.ID, false)
	if err != nil && !errors.Is(err, content.ErrNotFound) {
		http.Error(w, "Unable to load posts. Please try again.", 500)
		return
	}
	limit := result.Limit
	if limit < 1 {
		limit = 10
	}
	if result.Page > 1 && result.Page > (result.Total+limit-1)/limit {
		h.notFound(w, r, space)
		return
	}

	view := h.baseView(r, space)
	view.ProfileImage = profile.PlainText["avatar_url"]
	view.ProfileWebsite = stringValue(profile.Data["website"])
	view.ArchiveTitle = firstNonEmpty(stringValue(profile.Data["name"]), entryTitle(profile))
	view.ArchiveDescription = firstNonEmpty(stringValue(profile.Data["bio"]), stringValue(profile.Data["description"]))
	view.PageTitle = siteTitle(view.ArchiveTitle, space.Site.SEO.TitleSuffix)
	view.MetaDescription = view.ArchiveDescription
	view.CanonicalURL = absoluteURL(r, pageURL(r.URL.Path, result.Page))
	view.Posts = h.enrichCards(r, space, buildCards(view.LocaleBasePath, "posts", result.Entries))
	view.Pagination = buildPagination(r.URL.Path, result.Page, result.Limit, result.Total)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.theme.Render(w, "blog.html", view); err != nil {
		http.Error(w, "Unable to render archive", 500)
	}
}

func cardRelationIDs(entry content.Entry, kind string) []string {
	ids := relationIDs(entry.Data[kind])
	if kind == "authors" && len(ids) == 0 {
		return relationIDs(entry.Data["author"])
	}
	return ids
}

func (h *PublicHandler) publicError(w http.ResponseWriter, r *http.Request, space schema.Space, message string) {
	view := h.baseView(r, space)
	view.PageTitle = siteTitle("Unable to load page", space.Site.SEO.TitleSuffix)
	view.MetaDescription = message
	view.Newsletter.Enabled = false
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusInternalServerError)
	_ = h.theme.Render(w, "error.html", view)
}
