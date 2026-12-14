package site

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"html"
	"net/http"
	"net/url"
	"strings"

	"dhi/internal/blogsamples"
	"dhi/internal/content"
	"dhi/internal/schema"
	"dhi/internal/theme"
)

//go:embed preview_bridge.js
var previewBridgeScript string

// The CMS owns preview navigation, so custom theme footers need no special JS.
func injectPreviewBridge(html string, view theme.ViewData) string {
	config, _ := json.Marshal(map[string]string{"siteURL": view.SiteURL, "basePath": view.BasePath, "currentPath": view.CurrentPath, "searchURL": view.SearchURL, "anchor": view.PreviewAnchor})
	script := `<script data-dhi-preview-bridge>` + strings.Replace(previewBridgeScript, "DHI_PREVIEW_CONFIG", string(config), 1) + `</script>`
	if index := strings.LastIndex(strings.ToLower(html), "</body>"); index >= 0 {
		return html[:index] + script + html[index:]
	}
	return html + script
}

// PreviewAppearance renders a publication route with unsaved appearance values.
// It uses published snapshots or in-memory examples, and never tracks page views.
func (h *PublicHandler) PreviewAppearance(w http.ResponseWriter, r *http.Request, space schema.Space, path string, sampleContent bool) {
	if path == "" {
		path = "/"
	}
	target, err := url.Parse(path)
	if err != nil || len(path) > 2048 || target.IsAbs() || target.Host != "" || !strings.HasPrefix(target.Path, "/") || strings.Contains(target.Path, `\`) {
		http.Error(w, "Choose a page in this publication", 400)
		return
	}
	r = r.Clone(r.Context())
	u := *r.URL
	r.URL = &u
	r.URL.RawQuery = target.RawQuery
	r.SetPathValue("space", space.Slug)
	rawPath := target.Path
	prefix := "/" + space.Slug
	if rawPath == prefix {
		rawPath = "/"
	} else if strings.HasPrefix(rawPath, prefix+"/") {
		rawPath = strings.TrimPrefix(rawPath, prefix)
	}
	segments := pathSegments(rawPath)
	locale := localizationConfig(space).DefaultLocale
	if len(segments) > 0 && localeExists(localizationConfig(space), normalizeLocale(segments[0])) {
		locale = normalizeLocale(segments[0])
		segments = segments[1:]
	}
	r.SetPathValue("locale", locale)
	base := localizedBasePathForSpace(r, space, locale)
	r.URL.Path = base + "/" + strings.Join(segments, "/")
	view := h.baseView(r, space)
	view.Preview = true
	view.PreviewAnchor = target.Fragment
	view.PageTitle = space.Site.SiteName
	view.MetaDescription = space.Site.Tagline
	view.CanonicalURL = absoluteURL(r, r.URL.Path)
	all := []content.Entry{}
	if sampleContent {
		all, err = blogsamples.Preview(r.Context(), space, view.BasePath, locale)
		if err != nil {
			http.Error(w, "Unable to load sample content", 500)
			return
		}
		view.Navigation = append(view.Navigation, schema.NavigationItem{Label: "Sample page", URL: base + "/sample-about"})
	}
	get := func(kind, slug string) (content.Entry, error) {
		if sampleContent {
			for _, entry := range all {
				if entry.Collection == kind && entry.Slug == slug {
					return entry, nil
				}
			}
		}
		collection := kind
		if kind == "posts" {
			collection = space.Site.Collections.Posts
		}
		if kind == "pages" {
			collection = space.Site.Collections.Pages
		}
		return h.content.GetPublishedEntryBySlug(r.Context(), space.Slug, collection, slug, locale)
	}
	cards := func(entries []content.Entry) []theme.EntryCard {
		result := buildCards(base, "posts", entries)
		if !sampleContent {
			return h.enrichCards(r, space, result)
		}
		result = h.enrichCards(r, space, result)
		for i := range result {
			if result[i].PublishedAt != nil {
				result[i].DateLabel = space.Site.Regional.Date(*result[i].PublishedAt)
			}
			for _, kind := range []string{"authors", "topics"} {
				for _, id := range cardRelationIDs(result[i].Entry, kind) {
					for _, profile := range all {
						if profile.ID == id && profile.Collection == kind {
							link := theme.PersonLink{Name: stringValue(profile.Data["name"]), URL: base + "/" + kind + "/" + profile.Slug}
							if kind == "authors" {
								result[i].Authors = append(result[i].Authors, link)
							} else {
								result[i].Topics = append(result[i].Topics, link)
							}
						}
					}
				}
			}
		}
		return result
	}
	listPosts := func(field, value string, home bool) (content.ListResult, error) {
		page := parsePage(target.Query().Get("page"))
		limit := space.Site.PostsPerPage
		if limit < 1 {
			limit = 10
		}
		if limit > 100 {
			limit = 100
		}
		virtualReference := field == ""
		for _, entry := range all {
			if entry.ID == value && entry.Collection == field {
				virtualReference = true
			}
		}

		if !sampleContent || !virtualReference {
			return h.content.ListPublishedEntriesFiltered(r.Context(), space.Slug, space.Site.Collections.Posts, locale, page, limit, field, value, home)
		}
		entries := []content.Entry{}
		for _, entry := range all {
			if entry.Collection != "posts" {
				continue
			}
			if field != "" {
				matched := false
				for _, id := range cardRelationIDs(entry, field) {
					if id == value {
						matched = true
					}
				}
				if !matched {
					continue
				}
			}
			entries = append(entries, entry)
		}
		total := len(entries)
		start := (page - 1) * limit
		if start > total {
			start = total
		}
		end := start + limit
		if end > total {
			end = total
		}
		return content.ListResult{Entries: entries[start:end], Total: total, Page: page, Limit: limit}, nil
	}
	name := "404.html"
	missing := false
	switch {
	case len(segments) == 0 || (len(segments) == 1 && segments[0] == "blog"):
		home := len(segments) == 0
		result, listErr := listPosts("", "", home)
		if listErr != nil && !errors.Is(listErr, content.ErrNotFound) {
			http.Error(w, "Unable to load preview posts", 500)
			return
		}
		if result.Limit < 1 {
			result.Limit = 10
		}
		if result.Page < 1 {
			result.Page = 1
		}
		if result.Page > 1 && result.Page > (result.Total+result.Limit-1)/result.Limit {
			missing = true
			break
		}
		view.Posts = cards(result.Entries)
		view.Pagination = buildPagination(r.URL.Path, result.Page, result.Limit, result.Total)
		name = "blog.html"
		view.PageTitle = siteTitle("All posts", space.Site.SEO.TitleSuffix)
		if home {
			name = "home.html"
			view.PageTitle = space.Site.SiteName
		}
	case len(segments) == 2 && (segments[0] == "blog" || segments[0] == "authors" || segments[0] == "topics"):
		kind := segments[0]
		if kind == "blog" {
			kind = "posts"
		}
		entry, getErr := get(kind, segments[1])
		if getErr != nil {
			if errors.Is(getErr, content.ErrNotFound) {
				missing = true
				break
			}
			http.Error(w, "Unable to load preview entry", 500)
			return
		}
		if kind == "posts" {
			name = "post.html"
			view.Entry = entry
			view.EntryURL = r.URL.Path
			view.Article = cards([]content.Entry{entry})[0]
			view.PageTitle = siteTitle(entryTitle(entry), space.Site.SEO.TitleSuffix)
			h.attachPublicComments(r, &view, space, space.Site.Collections.Posts, entry)
			if sampleContent {
				view.CommentPresentation.Enabled = false
			}
		}
		if kind != "posts" {
			name = "blog.html"
			view.ArchiveTitle = stringValue(entry.Data["name"])
			view.ArchiveDescription = firstNonEmpty(stringValue(entry.Data["bio"]), stringValue(entry.Data["description"]))
			view.ProfileImage = entry.PlainText["avatar_url"]
			view.ProfileWebsite = stringValue(entry.Data["website"])
			view.PageTitle = siteTitle(view.ArchiveTitle, space.Site.SEO.TitleSuffix)
			result, listErr := listPosts(kind, entry.ID, false)
			if listErr != nil && !errors.Is(listErr, content.ErrNotFound) {
				http.Error(w, "Unable to load preview archive", 500)
				return
			}
			view.Posts = cards(result.Entries)
			view.Pagination = buildPagination(r.URL.Path, result.Page, result.Limit, result.Total)
		}
	case len(segments) == 1 && segments[0] == "search":
		name = "search.html"
		view.PageTitle = siteTitle("Search", space.Site.SEO.TitleSuffix)
		view.SearchQuery = strings.TrimSpace(target.Query().Get("q"))
		if view.SearchQuery != "" {
			if sampleContent {
				for _, entry := range all {
					if entry.Collection != "posts" && entry.Collection != "pages" {
						continue
					}
					if strings.Contains(strings.ToLower(entryTitle(entry)+" "+entry.PlainText["body"]), strings.ToLower(view.SearchQuery)) {
						entryURL := base + "/" + entry.Slug
						if entry.Collection == "posts" {
							entryURL = base + "/blog/" + entry.Slug
						}
						view.SearchResults = append(view.SearchResults, theme.SearchResult{Kind: entry.Collection, Title: entryTitle(entry), Excerpt: html.EscapeString(entryExcerpt(entry)), URL: entryURL})
					}
				}
			} else {
				results, searchErr := h.content.SearchPublishedEntries(r.Context(), space.Slug, locale, view.SearchQuery, 12)
				if searchErr != nil {
					http.Error(w, "Unable to search preview", 500)
					return
				}
				for _, item := range results {
					view.SearchResults = append(view.SearchResults, theme.SearchResult{Kind: item.Kind, Title: item.Title, Excerpt: item.Excerpt, URL: base + item.URL})
				}
			}
		}
	case len(segments) == 1 && segments[0] == "links":
		name = "links.html"
		result, listErr := h.content.ListPublishedEntries(r.Context(), space.Slug, space.Site.Collections.Links, locale, 1, 100)
		if listErr != nil && !errors.Is(listErr, content.ErrNotFound) {
			http.Error(w, "Unable to load preview links", 500)
			return
		}
		view.Links = buildCards(base, "links", result.Entries)
	case len(segments) == 2 && segments[0] == "forms":
		if h.forms == nil {
			missing = true
			break
		}
		form, formErr := h.forms.PublicForm(r.Context(), space.Slug, segments[1], requestBase(r))
		if formErr != nil {
			missing = true
			break
		}
		name = "form.html"
		view.PageTitle = siteTitle(form.CollectionLabel, space.Site.SEO.TitleSuffix)
		view.Form = &theme.PublicFormView{CollectionName: form.CollectionName, CollectionLabel: form.CollectionLabel, ActionURL: form.ActionURL}
		for _, field := range form.Fields {
			view.Form.Fields = append(view.Form.Fields, theme.PublicFormField{Name: field.Name, Label: field.Label, Type: field.Type, Required: field.Required, Placeholder: field.Placeholder, Options: field.Options})
		}
	case len(segments) == 1:
		if segments[0] == "rss.xml" || segments[0] == "sitemap.xml" || segments[0] == "robots.txt" {
			http.Error(w, "Feeds and downloads open outside the appearance preview", 400)
			return
		}
		entry, getErr := get("pages", segments[0])
		if getErr != nil {
			if errors.Is(getErr, content.ErrNotFound) {
				missing = true
				break
			}
			http.Error(w, "Unable to load preview page", 500)
			return
		}
		name = "page.html"
		view.Entry = entry
		view.EntryURL = r.URL.Path
		view.PageTitle = siteTitle(entryTitle(entry), space.Site.SEO.TitleSuffix)
		if !sampleContent {
			h.attachPublicComments(r, &view, space, space.Site.Collections.Pages, entry)
		}
	default:
		missing = true
	}
	if missing {
		name = "404.html"
		view.PageTitle = "Page not found"
	}
	localeKind := strings.Join(segments, "/")
	if name == "post.html" {
		localeKind = "blog"
	}
	if name == "page.html" {
		localeKind = "page"
	}
	view.AlternateLocales = alternateLocaleLinks(view, view.Entry, localeKind)
	var out bytes.Buffer
	if err := h.theme.Render(&out, name, view); err != nil {
		http.Error(w, "Unable to render preview", 500)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Robots-Tag", "noindex, nofollow")
	w.Header().Set("X-Dhi-Preview-Path", r.URL.RequestURI())
	_, _ = w.Write([]byte(injectPreviewBridge(out.String(), view)))
}
