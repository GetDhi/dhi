package staticexport

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
)

type transportFunc func(*http.Request) (*http.Response, error)

func (f transportFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func response(code int, body string) *http.Response {
	return &http.Response{StatusCode: code, Body: io.NopCloser(strings.NewReader(body)), Header: http.Header{}}
}
func TestProvidersPublishActualFiles(t *testing.T) {
	data, err := Archive([]File{{"index.html", []byte("<h1>Actual site</h1>")}})
	if err != nil {
		t.Fatal(err)
	}
	for _, provider := range []string{"cloudflare", "netlify", "vercel"} {
		t.Run(provider, func(t *testing.T) {
			calls := 0
			s := &Service{client: &http.Client{Transport: transportFunc(func(r *http.Request) (*http.Response, error) {
				calls++
				if r.Header.Get("Authorization") != "Bearer secret" && r.Header.Get("Authorization") != "Bearer upload-token" {
					t.Fatalf("missing authorization for %s", r.URL)
				}
				switch {
				case r.URL.Host == "api.netlify.com":
					if r.Method != "POST" || !strings.HasSuffix(r.URL.Path, "/sites/project/deploys") || r.Header.Get("Content-Type") != "application/zip" {
						t.Fatalf("invalid Netlify request: %s %s", r.Method, r.URL)
					}
					body, _ := io.ReadAll(r.Body)
					files, err := Unarchive(body)
					if err != nil || string(files[0].Data) != "<h1>Actual site</h1>" {
						t.Fatalf("not the built archive: %v", err)
					}
					return response(200, `{"id":"deploy-1","state":"ready","deploy_ssl_url":"https://deploy.netlify.app"}`), nil
				case r.URL.Host == "api.vercel.com":
					switch r.URL.Path {
					case "/v9/projects/project":
						return response(200, `{"id":"prj_real","name":"my-site"}`), nil
					case "/v2/files":
						body, _ := io.ReadAll(r.Body)
						digest := sha1.Sum(body)
						if r.Header.Get("x-vercel-digest") != hex.EncodeToString(digest[:]) {
							t.Fatal("incorrect file digest")
						}
						if string(body) != "<h1>Actual site</h1>" {
							t.Fatal("wrong file body")
						}
						return response(200, `{}`), nil
					case "/v13/deployments":
						var p map[string]any
						if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
							t.Fatal(err)
						}
						if p["project"] != "prj_real" || p["target"] != "production" {
							t.Fatalf("wrong deployment: %v", p)
						}
						return response(200, `{"id":"deploy-1","readyState":"READY","url":"site.vercel.app"}`), nil
					}
				case r.URL.Host == "api.cloudflare.com":
					switch {
					case strings.HasSuffix(r.URL.Path, "/settings"):
						return response(200, `{"success":true,"result":{}}`), nil
					case strings.HasSuffix(r.URL.Path, "/assets-upload-session"):
						var p struct {
							Manifest map[string]struct {
								Hash string
								Size int
							}
						}
						if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
							t.Fatal(err)
						}
						f := p.Manifest["/index.html"]
						if len(f.Hash) != 32 || f.Size != 20 {
							t.Fatalf("invalid manifest: %v", p)
						}
						return response(200, fmt.Sprintf(`{"success":true,"result":{"jwt":"upload-token","buckets":[[%q]]}}`, f.Hash)), nil
					case strings.HasSuffix(r.URL.Path, "/assets/upload"):
						if r.URL.Query().Get("base64") != "true" {
							t.Fatal("missing base64 mode")
						}
						if err := r.ParseMultipartForm(1 << 20); err != nil {
							t.Fatal(err)
						}
						if len(r.MultipartForm.File) != 1 {
							t.Fatal("asset not uploaded")
						}
						return response(201, `{"success":true,"result":{"jwt":"completion-token"}}`), nil
					case r.Method == "PUT":
						if err := r.ParseMultipartForm(1 << 20); err != nil {
							t.Fatal(err)
						}
						if !strings.Contains(r.FormValue("metadata"), "completion-token") {
							t.Fatal("did not attach completed assets")
						}
						if len(r.MultipartForm.File["static-site.js"]) != 1 {
							t.Fatal("missing Worker module")
						}
						return response(200, `{"success":true,"result":{"deployment_id":"deploy-1"}}`), nil
					}
				}
				t.Fatalf("unexpected request %s %s", r.Method, r.URL)
				return nil, nil
			})}}
			id, u, err := s.publish(context.Background(), Target{Provider: provider, Project: "project", Account: strings.Repeat("a", 32), SiteURL: "https://example.com/", Token: "secret"}, data)
			if err != nil {
				t.Fatal(err)
			}
			if id != "deploy-1" || !strings.HasPrefix(u, "https://") || calls == 0 {
				t.Fatalf("invalid result: %q %q calls=%d", id, u, calls)
			}
		})
	}
}
func TestProviderFailureNeverReportsSuccess(t *testing.T) {
	data, _ := Archive([]File{{"index.html", []byte("site")}})
	for _, provider := range []string{"cloudflare", "netlify", "vercel"} {
		t.Run(provider, func(t *testing.T) {
			s := &Service{client: &http.Client{Transport: transportFunc(func(*http.Request) (*http.Response, error) {
				return response(403, `{"error":"secret-token must not be echoed"}`), nil
			})}}
			_, _, err := s.publish(context.Background(), Target{Provider: provider, Project: "p", Token: "secret-token"}, data)
			if err == nil || strings.Contains(err.Error(), "secret-token") {
				t.Fatalf("unsafe provider result: %v", err)
			}
		})
	}
}
func TestQueuedDeploymentWaitsForConfirmation(t *testing.T) {
	data, _ := Archive([]File{{"index.html", []byte("site")}})
	ctx, cancel := context.WithCancel(context.Background())
	s := &Service{client: &http.Client{Transport: transportFunc(func(*http.Request) (*http.Response, error) {
		cancel()
		return response(200, `{"id":"queued","state":"processing"}`), nil
	})}}
	id, _, err := s.netlify(ctx, Target{Project: "project", Token: "secret"}, data)
	if id != "queued" || err == nil {
		t.Fatalf("queued deployment reported completion: %q %v", id, err)
	}
}
func TestCredentialsAndValidation(t *testing.T) {
	s := &Service{key: make([]byte, 32)}
	encrypted, err := s.crypt("private-token", true)
	if err != nil || strings.Contains(encrypted, "private-token") {
		t.Fatalf("not encrypted: %v", err)
	}
	plain, err := s.crypt(encrypted, false)
	if err != nil || plain != "private-token" {
		t.Fatalf("bad roundtrip: %v", err)
	}
	for _, u := range []string{"javascript:alert(1)", "https://user:pass@example.com/", "https://example.com/?q=x", "https://example.com/a/../b"} {
		o := Options{SiteURL: u, IncludeAssets: true, Routes: []string{"/"}}
		if o.Validate() == nil {
			t.Errorf("accepted invalid URL %s", u)
		}
	}
	target := Target{Name: "Production", Provider: "s3", Project: "project", SiteURL: "https://example.com/"}
	if target.Validate() == nil {
		t.Fatal("accepted unsupported provider")
	}
	target.Provider = "netlify"
	target.Project = "../../elsewhere"
	if target.Validate() == nil {
		t.Fatal("accepted unsafe project ID")
	}
}
