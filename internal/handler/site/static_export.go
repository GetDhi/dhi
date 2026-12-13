package site

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"errors"
	"fmt"
	stdhtml "html"
	"io"
	"io/fs"
	"net/http/httptest"
	"net/url"
	"os"
	"path"
	"sort"
	"strings"

	"dhi/internal/assets"
	"dhi/internal/content"
	"dhi/internal/staticexport"
	"golang.org/x/net/html"
)

const staticExportKey contextKey = "static_export"

// StaticExporter renders locally: no HTTP crawling, cookies, analytics, or draft access.
type StaticExporter struct {
	Public *PublicHandler
	Assets *assets.Service
}

func (s *StaticExporter) Routes(ctx context.Context, slug string) ([]staticexport.Route, error) {
	space, err := s.Public.schema.GetPublicSpace(ctx, slug)
	if err != nil {
		return nil, err
	}
	config := localizationConfig(space)
	locales := []string{config.DefaultLocale}
	if config.Enabled && len(config.Locales) > 1 {
		locales = nil
		for _, l := range config.Locales {
			locales = append(locales, l.Code)
		}
	}
	routes := []staticexport.Route{}
	add := func(p, kind, source string) {
		routes = append(routes, staticexport.Route{Path: p, Kind: kind, Source: source})
	}
	if config.Enabled && len(config.Locales) > 1 {
		add("/", "Locale redirect", "/"+config.DefaultLocale+"/")
	}
	for _, locale := range locales {
		prefix := ""
		if config.Enabled && len(config.Locales) > 1 {
			prefix = "/" + locale
		}
		add(prefix+"/", "Home", prefix+"/")
		add(prefix+"/blog/", "Archive", prefix+"/blog")
		add(prefix+"/links/", "Links", prefix+"/links")
		for _, kind := range []string{"posts", "pages", "authors", "topics"} {
			collection := space.Site.Collections.Posts
			if kind == "pages" {
				collection = space.Site.Collections.Pages
			}
			if kind == "authors" || kind == "topics" {
				collection = kind
			}
			if collection == "" {
				continue
			}
			for pageNum := 1; ; pageNum++ {
				result, err := s.Public.content.ListPublishedEntries(ctx, slug, collection, locale, pageNum, 100)
				if errors.Is(err, content.ErrNotFound) {
					break
				}
				if err != nil {
					return nil, err
				}
				if kind == "posts" && pageNum == 1 {
					limit := space.Site.PostsPerPage
					if limit < 1 {
						limit = 10
					}
					if limit > 100 {
						limit = 100
					}
					for n := 2; n <= (result.Total+limit-1)/limit; n++ {
						add(fmt.Sprintf("%s/blog/page/%d/", prefix, n), "Archive", fmt.Sprintf("%s/blog?page=%d", prefix, n))
						source := prefix
						if source == "" {
							source = "/"
						}
						add(fmt.Sprintf("%s/page/%d/", prefix, n), "Home", fmt.Sprintf("%s?page=%d", source, n))
					}
				}
				for _, entry := range result.Entries {
					p := prefix + "/" + entry.Slug + "/"
					if kind == "posts" {
						p = prefix + "/blog/" + entry.Slug + "/"
					} else if kind == "authors" || kind == "topics" {
						p = prefix + "/" + kind + "/" + entry.Slug + "/"
					}
					add(p, collection, strings.TrimRight(p, "/"))
					if kind == "authors" || kind == "topics" {
						matches, err := s.Public.content.ListPublishedEntriesFiltered(ctx, slug, space.Site.Collections.Posts, locale, 1, 1, kind, entry.ID, false)
						if err != nil && !errors.Is(err, content.ErrNotFound) {
							return nil, err
						}
						limit := space.Site.PostsPerPage
						if limit < 1 {
							limit = 10
						}
						for n := 2; n <= (matches.Total+limit-1)/limit; n++ {
							add(fmt.Sprintf("%s/page/%d/", strings.TrimRight(p, "/"), n), collection, fmt.Sprintf("%s?page=%d", strings.TrimRight(p, "/"), n))
						}
					}

				}
				if len(routes) > 5000 {
					return nil, errors.New("site exceeds the 5,000 route export limit")
				}
				if pageNum*100 >= result.Total {
					break
				}
			}
		}
	}
	sort.Slice(routes, func(i, j int) bool { return routes[i].Path < routes[j].Path })
	seen := map[string]bool{}
	for _, r := range routes {
		if strings.Contains(r.Path, "\\") || path.Clean(r.Path) != strings.TrimRight(r.Path, "/") && r.Path != "/" {
			return nil, fmt.Errorf("invalid public route %s", r.Path)
		}
		if seen[r.Path] {
			return nil, fmt.Errorf("conflicting public route %s", r.Path)
		}
		seen[r.Path] = true
	}
	return routes, nil
}

func (s *StaticExporter) Build(ctx context.Context, slug string, o staticexport.Options) (staticexport.Output, error) {
	routes, err := s.Routes(ctx, slug)
	if err != nil {
		return staticexport.Output{}, err
	}
	space, err := s.Public.schema.GetPublicSpace(ctx, slug)
	if err != nil {
		return staticexport.Output{}, err
	}
	config := localizationConfig(space)
	localeCodes := map[string]bool{}
	if config.Enabled && len(config.Locales) > 1 {
		for _, l := range config.Locales {
			localeCodes[l.Code] = true
		}
	}
	known := map[string]staticexport.Route{}
	sourceMap := map[string]string{}
	for _, r := range routes {
		known[r.Path] = r
		sourceMap[r.Source] = r.Path
		sourceMap[strings.TrimRight(r.Path, "/")] = r.Path
	}
	files := map[string][]byte{}
	total := 0
	add := func(name string, data []byte) error {
		if _, ok := files[name]; ok {
			return nil
		}
		if len(data) > 25<<20 {
			return fmt.Errorf("file %s exceeds the 25 MB export limit", name)
		}
		total += len(data)
		if total > staticexport.MaxBytes {
			return errors.New("export exceeds the 100 MB limit")
		}
		files[name] = data
		return nil
	}
	base, _ := url.Parse(o.SiteURL)
	basePath := strings.TrimRight(base.Path, "/")
	assetCache := map[string]string{}
	var rewriteErr error
	rewrite := func(raw, source string) string {
		if strings.HasPrefix(raw, "#") || raw == "" {
			return raw
		}
		u, e := url.Parse(raw)
		if e != nil {
			return raw
		}
		absolute := u.Host == "static-export.invalid"
		if u.IsAbs() && !absolute || u.Host != "" && !absolute {
			return raw
		}
		if absolute {
			u.Scheme = ""
			u.Host = ""
		}
		src, _ := url.Parse("https://static-export.invalid" + source)
		u = src.ResolveReference(u)
		if strings.HasPrefix(u.Path, "/uploads/") {
			if !strings.HasPrefix(u.Path, "/uploads/"+slug+"/") {
				rewriteErr = errors.New("content references media belonging to another space")
				return raw
			}
			key := u.RequestURI()
			if cached, ok := assetCache[key]; ok {
				return cached
			}
			parts := strings.Split(strings.TrimPrefix(u.Path, "/uploads/"), "/")
			if len(parts) != 3 {
				rewriteErr = errors.New("invalid media URL in content")
				return raw
			}
			transform, e := assets.ParseTransformRequest(u.Query())
			if e != nil {
				rewriteErr = fmt.Errorf("invalid media transform for %s", u.Path)
				return raw
			}
			variant, e := s.Assets.ResolveVariant(ctx, slug, parts[1], transform)
			if e != nil || variant.Filename != parts[2] {
				rewriteErr = fmt.Errorf("could not bundle media %s", u.Path)
				return raw
			}
			file, e := os.Open(variant.AbsolutePath)
			if e != nil {
				rewriteErr = fmt.Errorf("could not open media %s", u.Path)
				return raw
			}
			data, e := io.ReadAll(io.LimitReader(file, (25<<20)+1))
			file.Close()
			if e != nil {
				rewriteErr = fmt.Errorf("could not read media %s", u.Path)
				return raw
			}
			ext := path.Ext(u.Path)
			switch variant.ContentType {
			case "image/png":
				ext = ".png"
			case "image/jpeg":
				ext = ".jpg"
			}
			hash := sha256.Sum256([]byte(key))
			name := "media/" + hex.EncodeToString(hash[:8]) + ext
			if e := add(name, data); e != nil {
				rewriteErr = e
				return raw
			}
			result := basePath + "/" + name
			assetCache[key] = result
			return result
		}
		if strings.HasPrefix(u.Path, "/_themes/") {
			return basePath + u.Path
		}
		// Content can contain links copied from Dhi's space-prefixed public site.
		if u.Path == "/"+slug || strings.HasPrefix(u.Path, "/"+slug+"/") {
			u.Path = strings.TrimPrefix(u.Path, "/"+slug)
		}
		key := strings.TrimRight(u.Path, "/")
		if key == "" {
			key = "/"
		}
		if u.RawQuery != "" {
			key += "?" + u.RawQuery
		}
		dest, ok := sourceMap[key]
		if !ok && len(localeCodes) > 0 {
			suffix := key
			parts := pathSegments(u.Path)
			if len(parts) > 0 && localeCodes[parts[0]] {
				suffix = strings.TrimPrefix(key, "/"+parts[0])
			}
			current := pathSegments(strings.Split(source, "?")[0])
			if len(current) > 0 && localeCodes[current[0]] {
				dest, ok = sourceMap["/"+current[0]+suffix]
			}
			if !ok {
				dest, ok = sourceMap["/"+config.DefaultLocale+suffix]
			}
		}
		if !ok {
			dest = u.Path
		}
		if absolute {
			return strings.TrimRight(o.SiteURL, "/") + dest
		}
		return basePath + dest + fragment(u)
	}
	clone := *s.Public
	clone.analytics = nil
	for _, selected := range o.Routes {
		if err := ctx.Err(); err != nil {
			return staticexport.Output{}, err
		}
		route, ok := known[selected]
		if !ok {
			return staticexport.Output{}, fmt.Errorf("route %s is no longer published; reload routes", selected)
		}
		if route.Kind == "Locale redirect" {
			dest := basePath + route.Source
			page := fmt.Sprintf(`<!doctype html><html lang="en"><head><meta charset="utf-8"><meta http-equiv="refresh" content="0;url=%s"><link rel="canonical" href="%s"><title>Redirecting</title></head><body><a href="%s">Continue to site</a></body></html>`, stdhtml.EscapeString(dest), stdhtml.EscapeString(strings.TrimRight(o.SiteURL, "/")+route.Source), stdhtml.EscapeString(dest))
			if err := add("index.html", []byte(page)); err != nil {
				return staticexport.Output{}, err
			}
			continue
		}
		req := httptest.NewRequest("GET", "https://static-export.invalid"+route.Source, nil)
		req = req.WithContext(context.WithValue(context.WithValue(ctx, domainModeKey, true), staticExportKey, true))
		req.SetPathValue("space", slug)
		rec := httptest.NewRecorder()
		handled := clone.routeSegments(rec, req, pathSegments(req.URL.Path))
		if !handled || rec.Code != 200 {
			return staticexport.Output{}, fmt.Errorf("could not render %s (HTTP %d)", selected, rec.Code)
		}
		doc, err := html.Parse(bytes.NewReader(rec.Body.Bytes()))
		if err != nil {
			return staticexport.Output{}, err
		}
		var walk func(*html.Node)
		walk = func(n *html.Node) {
			for i := range n.Attr {
				a := &n.Attr[i]
				switch a.Key {
				case "href", "src", "poster":
					a.Val = rewrite(a.Val, route.Source)
				case "srcset":
					if !strings.Contains(a.Val, "data:") {
						items := strings.Split(a.Val, ",")
						for j, v := range items {
							p := strings.Fields(v)
							if len(p) > 0 {
								p[0] = rewrite(p[0], route.Source)
								items[j] = strings.Join(p, " ")
							}
						}
						a.Val = strings.Join(items, ", ")
					}
				case "content":
					if n.Data == "meta" && strings.HasPrefix(a.Val, "https://static-export.invalid") {
						a.Val = rewrite(a.Val, route.Source)
					}
				}
			}
			for c := n.FirstChild; c != nil; {
				next := c.NextSibling
				if c.Type == html.ElementNode && c.Data == "link" {
					href, hreflang := "", false
					for _, a := range c.Attr {
						if a.Key == "href" {
							href = a.Val
						}
						if a.Key == "hreflang" {
							hreflang = true
						}
					}
					if hreflang {
						u, _ := url.Parse(href)
						if u != nil {
							key := strings.TrimRight(u.Path, "/")
							if key == "" {
								key = "/"
							}
							if _, exists := sourceMap[key]; !exists {
								n.RemoveChild(c)
								c = next
								continue
							}
						}
					}
				}
				if c.Type == html.ElementNode && c.Data == "form" {
					n.RemoveChild(c)
					c = next
					continue
				}
				if c.Type == html.ElementNode && c.Data == "a" {
					for _, a := range c.Attr {
						if a.Key == "href" {
							u, _ := url.Parse(a.Val)
							if u != nil && u.Host == "" && (strings.HasSuffix(u.Path, "/search") || strings.Contains(u.Path, "/forms/") || strings.HasSuffix(u.Path, "/rss.xml")) {
								c.Data = "span"
								attrs := c.Attr[:0]
								for _, a := range c.Attr {
									if a.Key != "href" {
										attrs = append(attrs, a)
									}
								}
								c.Attr = attrs
								break
							}
						}
					}
				}
				walk(c)
				c = next
			}
		}
		walk(doc)
		var canonical func(*html.Node)
		canonical = func(n *html.Node) {
			isCanonical, isOG := false, false
			for _, a := range n.Attr {
				if n.Data == "link" && a.Key == "rel" && a.Val == "canonical" {
					isCanonical = true
				}
				if n.Data == "meta" && a.Key == "property" && a.Val == "og:url" {
					isOG = true
				}
			}
			for i := range n.Attr {
				a := &n.Attr[i]
				if isCanonical && a.Key == "href" || isOG && a.Key == "content" {
					a.Val = strings.TrimRight(o.SiteURL, "/") + selected
				}
			}
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				canonical(c)
			}
		}
		canonical(doc)
		if rewriteErr != nil {
			return staticexport.Output{}, rewriteErr
		}
		var rendered bytes.Buffer
		if err := html.Render(&rendered, doc); err != nil {
			return staticexport.Output{}, err
		}
		name := strings.TrimPrefix(selected, "/") + "index.html"
		if err := add(name, rendered.Bytes()); err != nil {
			return staticexport.Output{}, err
		}
	}
	themeFS, err := s.Public.theme.StaticFS(space.Site.Theme.Key)
	if err != nil {
		return staticexport.Output{}, err
	}
	if err := fs.WalkDir(themeFS, ".", func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.IsDir() {
			return nil
		}
		data, e := fs.ReadFile(themeFS, p)
		if e != nil {
			return e
		}
		return add("_themes/"+space.Site.Theme.Key+"/"+p, data)
	}); err != nil {
		return staticexport.Output{}, err
	}
	if o.Sitemap {
		type loc struct {
			URL string `xml:"loc"`
		}
		type sitemap struct {
			XMLName xml.Name `xml:"urlset"`
			NS      string   `xml:"xmlns,attr"`
			URLs    []loc    `xml:"url"`
		}
		sm := sitemap{NS: "http://www.sitemaps.org/schemas/sitemap/0.9"}
		for _, r := range o.Routes {
			sm.URLs = append(sm.URLs, loc{strings.TrimRight(o.SiteURL, "/") + r})
		}
		data, err := xml.Marshal(sm)
		if err != nil {
			return staticexport.Output{}, err
		}
		if err := add("sitemap.xml", append([]byte(xml.Header), data...)); err != nil {
			return staticexport.Output{}, err
		}
		if err := add("robots.txt", []byte("User-agent: *\nAllow: /\nSitemap: "+o.SiteURL+"sitemap.xml\n")); err != nil {
			return staticexport.Output{}, err
		}
	}
	// Interactive search, forms, subscriptions and comment submission are deliberately omitted.
	assetCount := 0
	for name := range files {
		if strings.HasPrefix(name, "media/") || strings.HasPrefix(name, "_themes/") {
			assetCount++
		}
	}
	out := staticexport.Output{Pages: len(o.Routes), Assets: assetCount}
	for name, data := range files {
		out.Files = append(out.Files, staticexport.File{Name: strings.TrimPrefix(basePath+"/"+name, "/"), Data: data})
	}
	sort.Slice(out.Files, func(i, j int) bool { return out.Files[i].Name < out.Files[j].Name })
	return out, nil
}
func fragment(u *url.URL) string {
	if u.Fragment != "" {
		return "#" + u.EscapedFragment()
	}
	return ""
}
