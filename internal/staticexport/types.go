package staticexport

import (
	"context"
	"errors"
	"net/url"
	"path"
	"strings"
	"time"
)

const MaxBytes = 100 << 20

var ErrNotFound = errors.New("static export not found")
var ErrConflict = errors.New("an operation is already running")

type Options struct {
	SiteURL       string   `json:"site_url"`
	IncludeAssets bool     `json:"include_assets"`
	Sitemap       bool     `json:"sitemap"`
	Routes        []string `json:"routes"`
}

func (o *Options) Validate() error {
	if !o.IncludeAssets {
		return errors.New("static exports must include local media")
	}
	u, err := url.Parse(strings.TrimSpace(o.SiteURL))
	if err != nil || u.Hostname() == "" || (u.Scheme != "https" && u.Scheme != "http") || u.User != nil || u.RawQuery != "" || u.Fragment != "" || u.RawPath != "" || strings.Contains(u.Path, "..") || strings.Contains(u.Path, "\\") {
		return errors.New("enter an absolute site URL without credentials, query parameters, or fragments")
	}
	u.Path = strings.TrimRight(path.Clean("/"+u.Path), "/") + "/"
	o.SiteURL = u.String()
	if len(o.Routes) == 0 || len(o.Routes) > 5000 {
		return errors.New("select between 1 and 5,000 published routes")
	}
	seen := map[string]bool{}
	for _, r := range o.Routes {
		if seen[r] {
			return errors.New("duplicate route selected")
		}
		seen[r] = true
	}
	return nil
}

type Route struct {
	Path   string `json:"path"`
	Kind   string `json:"kind"`
	Source string `json:"-"`
}
type File struct {
	Name string
	Data []byte
}
type Output struct {
	Files  []File
	Pages  int
	Assets int
}
type Builder interface {
	Routes(context.Context, string) ([]Route, error)
	Build(context.Context, string, Options) (Output, error)
}
type Build struct {
	ID         string     `json:"id"`
	Status     string     `json:"status"`
	Options    Options    `json:"options"`
	Pages      int        `json:"pages"`
	Assets     int        `json:"assets"`
	Size       int64      `json:"size"`
	DurationMS int64      `json:"duration_ms"`
	Error      string     `json:"error"`
	CreatedAt  time.Time  `json:"created_at"`
	FinishedAt *time.Time `json:"finished_at"`
}
type Target struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Provider string `json:"provider"`
	Project  string `json:"project"`
	Account  string `json:"account"`
	SiteURL  string `json:"site_url"`
	Token    string `json:"token,omitempty"`
}
type Deployment struct {
	ID         string     `json:"id"`
	BuildID    string     `json:"build_id"`
	TargetID   *string    `json:"target_id"`
	TargetName string     `json:"target_name"`
	Provider   string     `json:"provider"`
	Status     string     `json:"status"`
	ProviderID string     `json:"provider_id"`
	URL        string     `json:"url"`
	Error      string     `json:"error"`
	CreatedAt  time.Time  `json:"created_at"`
	FinishedAt *time.Time `json:"finished_at"`
}
