package staticexport

import (
	"bytes"
	"context"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"path"
	"strings"
	"time"
)

func (s *Service) request(ctx context.Context, method, endpoint, token, contentType string, body io.Reader, out any) error {
	req, err := http.NewRequestWithContext(ctx, method, endpoint, body)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	res, err := s.client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return errors.New("deployment timed out or was interrupted; check the provider before retrying")
		}
		return errors.New("could not reach the deployment provider; check connectivity before retrying")
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		switch res.StatusCode {
		case 401, 403:
			return fmt.Errorf("provider denied access (HTTP %d); check the token and project permissions", res.StatusCode)
		case 404:
			return errors.New("provider project was not found; check its identifiers")
		case 429:
			return errors.New("provider rate limit reached; try again later")
		default:
			return fmt.Errorf("provider request failed (HTTP %d); check the provider dashboard before retrying", res.StatusCode)
		}
	}
	if out != nil {
		if err := json.NewDecoder(io.LimitReader(res.Body, 4<<20)).Decode(out); err != nil {
			return errors.New("provider returned an unreadable response; check its dashboard before retrying")
		}
	} else {
		_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, 4<<20))
	}
	return nil
}
func (s *Service) jsonRequest(ctx context.Context, method, endpoint, token string, input, out any) error {
	var body io.Reader
	if input != nil {
		data, err := json.Marshal(input)
		if err != nil {
			return err
		}
		body = bytes.NewReader(data)
	}
	return s.request(ctx, method, endpoint, token, "application/json", body, out)
}
func waitPoll(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return errors.New("provider has not confirmed completion; check its dashboard before retrying")
	case <-time.After(2 * time.Second):
		return nil
	}
}
func (s *Service) publish(ctx context.Context, t Target, data []byte) (string, string, error) {
	switch t.Provider {
	case "netlify":
		return s.netlify(ctx, t, data)
	case "vercel":
		return s.vercel(ctx, t, data)
	case "cloudflare":
		return s.cloudflare(ctx, t, data)
	default:
		return "", "", errors.New("unsupported deployment provider")
	}
}

type netlifyDeploy struct {
	ID        string `json:"id"`
	State     string `json:"state"`
	URL       string `json:"ssl_url"`
	DeployURL string `json:"deploy_ssl_url"`
}

func (s *Service) netlify(ctx context.Context, t Target, data []byte) (string, string, error) {
	var d netlifyDeploy
	if err := s.request(ctx, "POST", "https://api.netlify.com/api/v1/sites/"+url.PathEscape(t.Project)+"/deploys", t.Token, "application/zip", bytes.NewReader(data), &d); err != nil {
		return "", "", err
	}
	if d.ID == "" {
		return "", "", errors.New("Netlify did not return a deployment ID")
	}
	id := d.ID
	for {
		switch d.State {
		case "ready":
			return id, validProviderURL(d.DeployURL, t.SiteURL), nil
		case "error", "failed":
			return id, "", errors.New("Netlify deployment failed; open the project deploy log")
		}
		if err := waitPoll(ctx); err != nil {
			return id, "", err
		}
		if err := s.jsonRequest(ctx, "GET", "https://api.netlify.com/api/v1/deploys/"+url.PathEscape(id), t.Token, nil, &d); err != nil {
			return id, "", err
		}
	}
}
func (s *Service) vercel(ctx context.Context, t Target, data []byte) (string, string, error) {
	files, err := Unarchive(data)
	if err != nil {
		return "", "", err
	}
	query := ""
	if t.Account != "" {
		query = "?teamId=" + url.QueryEscape(t.Account)
	}
	var project struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	if err = s.jsonRequest(ctx, "GET", "https://api.vercel.com/v9/projects/"+url.PathEscape(t.Project)+query, t.Token, nil, &project); err != nil {
		return "", "", err
	}
	if project.ID == "" || project.Name == "" {
		return "", "", errors.New("Vercel returned an invalid project")
	}
	entries := []map[string]any{}
	seen := map[string]bool{}
	for _, f := range files {
		hash := sha1.Sum(f.Data)
		digest := hex.EncodeToString(hash[:])
		entries = append(entries, map[string]any{"file": f.Name, "sha": digest, "size": len(f.Data)})
		if seen[digest] {
			continue
		}
		seen[digest] = true
		req, err := http.NewRequestWithContext(ctx, "POST", "https://api.vercel.com/v2/files"+query, bytes.NewReader(f.Data))
		if err != nil {
			return "", "", err
		}
		req.Header.Set("Authorization", "Bearer "+t.Token)
		req.Header.Set("Content-Type", "application/octet-stream")
		req.Header.Set("x-vercel-digest", digest)
		req.Header.Set("x-vercel-size", fmt.Sprint(len(f.Data)))
		res, err := s.client.Do(req)
		if err != nil {
			return "", "", errors.New("Vercel file upload failed; check connectivity and retry")
		}
		res.Body.Close()
		if res.StatusCode < 200 || res.StatusCode >= 300 {
			return "", "", fmt.Errorf("Vercel file upload failed (HTTP %d)", res.StatusCode)
		}
	}
	var d struct {
		ID         string `json:"id"`
		URL        string `json:"url"`
		ReadyState string `json:"readyState"`
	}
	payload := map[string]any{"name": project.Name, "project": project.ID, "target": "production", "files": entries, "projectSettings": map[string]any{"framework": nil, "buildCommand": nil, "installCommand": nil, "outputDirectory": nil}}
	if err = s.jsonRequest(ctx, "POST", "https://api.vercel.com/v13/deployments"+query, t.Token, payload, &d); err != nil {
		return "", "", err
	}
	if d.ID == "" {
		return "", "", errors.New("Vercel did not return a deployment ID")
	}
	id := d.ID
	for {
		switch d.ReadyState {
		case "READY":
			return id, validProviderURL("https://"+d.URL, t.SiteURL), nil
		case "ERROR", "CANCELED":
			return id, "", errors.New("Vercel deployment failed; open the project deployment log")
		}
		if err := waitPoll(ctx); err != nil {
			return id, "", err
		}
		if err = s.jsonRequest(ctx, "GET", "https://api.vercel.com/v13/deployments/"+url.PathEscape(id)+query, t.Token, nil, &d); err != nil {
			return id, "", err
		}
	}
}

type cfResult[T any] struct {
	Success bool `json:"success"`
	Result  T    `json:"result"`
}
type cfSession struct {
	JWT     string     `json:"jwt"`
	Buckets [][]string `json:"buckets"`
}

func (s *Service) cloudflare(ctx context.Context, t Target, data []byte) (string, string, error) {
	files, err := Unarchive(data)
	if err != nil {
		return "", "", err
	}
	root := "https://api.cloudflare.com/client/v4/accounts/" + t.Account
	script := root + "/workers/scripts/" + t.Project
	// Only deploy to an existing Worker. Configuration and domains stay with the provider.
	var settings cfResult[json.RawMessage]
	if err = s.jsonRequest(ctx, "GET", script+"/settings", t.Token, nil, &settings); err != nil {
		return "", "", err
	}
	if !settings.Success {
		return "", "", errors.New("Cloudflare could not read the Worker settings")
	}
	manifest := map[string]any{}
	byHash := map[string]File{}
	for _, f := range files {
		ext := strings.TrimPrefix(path.Ext(f.Name), ".")
		hash := sha256.Sum256([]byte(base64.StdEncoding.EncodeToString(f.Data) + ext))
		digest := hex.EncodeToString(hash[:])[:32]
		manifest["/"+f.Name] = map[string]any{"hash": digest, "size": len(f.Data)}
		byHash[digest] = f
	}
	var session cfResult[cfSession]
	if err = s.jsonRequest(ctx, "POST", script+"/assets-upload-session", t.Token, map[string]any{"manifest": manifest}, &session); err != nil {
		return "", "", err
	}
	if !session.Success || session.Result.JWT == "" {
		return "", "", errors.New("Cloudflare did not authorize the asset upload")
	}
	completion := session.Result.JWT
	for _, bucket := range session.Result.Buckets {
		var buf bytes.Buffer
		writer := multipart.NewWriter(&buf)
		for _, hash := range bucket {
			f, ok := byHash[hash]
			if !ok {
				return "", "", errors.New("Cloudflare requested an unknown asset")
			}
			header := textproto.MIMEHeader{}
			header.Set("Content-Disposition", mime.FormatMediaType("form-data", map[string]string{"name": hash, "filename": hash}))
			ct := mime.TypeByExtension(path.Ext(f.Name))
			if ct == "" {
				ct = "application/octet-stream"
			}
			header.Set("Content-Type", ct)
			part, err := writer.CreatePart(header)
			if err != nil {
				return "", "", err
			}
			if _, err = io.WriteString(part, base64.StdEncoding.EncodeToString(f.Data)); err != nil {
				return "", "", err
			}
		}
		if err = writer.Close(); err != nil {
			return "", "", err
		}
		var uploaded cfResult[cfSession]
		if err = s.request(ctx, "POST", root+"/workers/assets/upload?base64=true", session.Result.JWT, writer.FormDataContentType(), &buf, &uploaded); err != nil {
			return "", "", err
		}
		if !uploaded.Success {
			return "", "", errors.New("Cloudflare asset upload failed")
		}
		if uploaded.Result.JWT != "" {
			completion = uploaded.Result.JWT
		}
	}
	if len(session.Result.Buckets) > 0 && completion == session.Result.JWT {
		return "", "", errors.New("Cloudflare did not confirm the completed asset upload")
	}
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	metadata := map[string]any{"main_module": "static-site.js", "compatibility_date": "2026-01-01", "assets": map[string]any{"jwt": completion, "config": map[string]any{"html_handling": "auto-trailing-slash", "not_found_handling": "none"}}}
	meta, _ := json.Marshal(metadata)
	if err = writer.WriteField("metadata", string(meta)); err != nil {
		return "", "", err
	}
	header := textproto.MIMEHeader{}
	header.Set("Content-Disposition", `form-data; name="static-site.js"; filename="static-site.js"`)
	header.Set("Content-Type", "application/javascript+module")
	part, err := writer.CreatePart(header)
	if err != nil {
		return "", "", err
	}
	if _, err = io.WriteString(part, `export default { fetch() { return new Response("Not found", {status: 404}); } };`); err != nil {
		return "", "", err
	}
	if err = writer.Close(); err != nil {
		return "", "", err
	}
	var result cfResult[struct {
		ID           string `json:"id"`
		DeploymentID string `json:"deployment_id"`
	}]
	if err = s.request(ctx, "PUT", script, t.Token, writer.FormDataContentType(), &buf, &result); err != nil {
		return "", "", err
	}
	if !result.Success {
		return "", "", errors.New("Cloudflare did not confirm deployment; check the Worker dashboard")
	}
	return result.Result.DeploymentID, t.SiteURL, nil
}
func validProviderURL(value, fallback string) string {
	u, err := url.Parse(value)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil {
		return fallback
	}
	return u.String()
}
