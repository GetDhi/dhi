package staticexport

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"regexp"
	"strings"
	"time"
)

type Service struct {
	db      *sql.DB
	builder Builder
	key     []byte
	client  *http.Client
	jobs    chan struct{}
}

func NewService(db *sql.DB, builder Builder, secret string) (*Service, error) {
	key := sha256.Sum256([]byte("dhi-static-deploy:" + secret))
	s := &Service{jobs: make(chan struct{}, 2), db: db, builder: builder, key: key[:], client: &http.Client{Timeout: 90 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
	// A previous process cannot finish these jobs. Keep an honest, retryable record.
	if db == nil {
		return s, nil
	}
	_, err := db.Exec(`UPDATE static_builds SET status='error', error='Server restarted before this build finished. Build again.', finished_at=NOW() WHERE status='building'; UPDATE static_deployments SET status='error', error='Server restarted during deployment. Check the provider before retrying.', finished_at=NOW() WHERE status='deploying'`)
	return s, err
}
func (s *Service) Routes(ctx context.Context, slug string) ([]Route, error) {
	return s.builder.Routes(ctx, slug)
}
func id(prefix string) string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(err)
	}
	return prefix + hex.EncodeToString(b[:])
}
func (s *Service) StartBuild(ctx context.Context, spaceID, slug string, o Options) (Build, error) {
	if err := o.Validate(); err != nil {
		return Build{}, err
	}
	// Reject stale or fabricated routes before creating a job.
	routes, err := s.builder.Routes(ctx, slug)
	if err != nil {
		return Build{}, err
	}
	known := map[string]bool{}
	for _, r := range routes {
		known[r.Path] = true
	}
	for _, r := range o.Routes {
		if !known[r] {
			return Build{}, fmt.Errorf("route %s is no longer published; reload routes", r)
		}
	}
	b := Build{ID: id("bld_"), Status: "building", Options: o, CreatedAt: time.Now().UTC()}
	data, _ := json.Marshal(o)
	_, err = s.db.ExecContext(ctx, `INSERT INTO static_builds(id,space_id,status,options,created_at) VALUES($1,$2,$3,$4,$5)`, b.ID, spaceID, b.Status, data, b.CreatedAt)
	if err != nil {
		if strings.Contains(err.Error(), "23505") {
			return Build{}, ErrConflict
		}
		return Build{}, err
	}
	go s.runBuild(spaceID, slug, b)
	return b, nil
}
func (s *Service) runBuild(spaceID, slug string, b Build) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	var out Output
	var data []byte
	err := func() (err error) {
		defer func() {
			if recover() != nil {
				err = errors.New("build interrupted unexpectedly; try again")
			}
		}()
		select {
		case s.jobs <- struct{}{}:
			defer func() { <-s.jobs }()
		case <-ctx.Done():
			return errors.New("export queue timed out; try again")
		}
		out, err = s.builder.Build(ctx, slug, b.Options)
		if err == nil {
			data, err = Archive(out.Files)
		}
		return err
	}()
	status, message := "success", ""
	if err != nil {
		status = "error"
		message = err.Error()
	}
	persist, c := context.WithTimeout(context.Background(), 15*time.Second)
	defer c()
	_, saveErr := s.db.ExecContext(persist, `UPDATE static_builds SET status=$1,pages=$2,assets=$3,size=$4,duration_ms=$5,error=$6,archive=$7,finished_at=NOW() WHERE id=$8 AND space_id=$9`, status, out.Pages, out.Assets, len(data), time.Since(b.CreatedAt).Milliseconds(), message, data, b.ID, spaceID)
	if saveErr != nil {
		slog.Error("save static build result", "build", b.ID, "error", saveErr)
	}
}
func Archive(files []File) ([]byte, error) {
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	for _, f := range files {
		if !fs.ValidPath(f.Name) || strings.Contains(f.Name, "\\") {
			return nil, errors.New("invalid path in export archive")
		}
		p, err := w.Create(f.Name)
		if err != nil {
			return nil, err
		}
		if _, err = p.Write(f.Data); err != nil {
			return nil, err
		}
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
func Unarchive(data []byte) ([]File, error) {
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, err
	}
	files := []File{}
	total := 0
	for _, f := range z.File {
		if f.UncompressedSize64 > MaxBytes {
			return nil, errors.New("archive too large")
		}
		r, err := f.Open()
		if err != nil {
			return nil, err
		}
		body, err := io.ReadAll(io.LimitReader(r, MaxBytes+1))
		r.Close()
		if err != nil {
			return nil, err
		}
		total += len(body)
		if total > MaxBytes {
			return nil, errors.New("archive too large")
		}
		files = append(files, File{f.Name, body})
	}
	return files, nil
}
func (s *Service) Builds(ctx context.Context, space string, page int) ([]Build, int, error) {
	var total int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM static_builds WHERE space_id=$1`, space).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id,status,options,pages,assets,size,duration_ms,error,created_at,finished_at FROM static_builds WHERE space_id=$1 ORDER BY created_at DESC,id DESC LIMIT 20 OFFSET $2`, space, (page-1)*20)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	items := []Build{}
	for rows.Next() {
		var b Build
		var o []byte
		if err := rows.Scan(&b.ID, &b.Status, &o, &b.Pages, &b.Assets, &b.Size, &b.DurationMS, &b.Error, &b.CreatedAt, &b.FinishedAt); err != nil {
			return nil, 0, err
		}
		if err := json.Unmarshal(o, &b.Options); err != nil {
			return nil, 0, err
		}
		items = append(items, b)
	}
	return items, total, rows.Err()
}
func (s *Service) Download(ctx context.Context, space, build string) ([]byte, error) {
	var data []byte
	err := s.db.QueryRowContext(ctx, `SELECT archive FROM static_builds WHERE id=$1 AND space_id=$2 AND status='success'`, build, space).Scan(&data)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return data, err
}
func (s *Service) DeleteBuild(ctx context.Context, space, build string) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM static_builds b WHERE id=$1 AND space_id=$2 AND status<>'building' AND NOT EXISTS(SELECT 1 FROM static_deployments d WHERE d.build_id=b.id AND d.status='deploying')`, build, space)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrConflict
	}
	return nil
}

var identifier = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,128}$`)

func (t *Target) Validate() error {
	t.Name = strings.TrimSpace(t.Name)
	t.Project = strings.TrimSpace(t.Project)
	t.Account = strings.TrimSpace(t.Account)
	t.Token = strings.TrimSpace(t.Token)
	if t.Name == "" || len(t.Name) > 100 {
		return errors.New("enter a target name up to 100 characters")
	}
	if t.Provider != "cloudflare" && t.Provider != "netlify" && t.Provider != "vercel" {
		return errors.New("unsupported deployment provider")
	}
	if !identifier.MatchString(t.Project) || t.Account != "" && !identifier.MatchString(t.Account) {
		return errors.New("enter valid project and account identifiers")
	}
	if t.Provider == "cloudflare" && (len(t.Account) != 32 || !regexp.MustCompile(`^[a-fA-F0-9]{32}$`).MatchString(t.Account) || !regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,62}$`).MatchString(t.Project)) {
		return errors.New("Cloudflare requires a 32-character account ID and a valid Worker name")
	}
	o := Options{SiteURL: t.SiteURL, IncludeAssets: true, Routes: []string{"/"}}
	if err := o.Validate(); err != nil {
		return err
	}
	t.SiteURL = o.SiteURL
	if len(t.Token) > 4096 || strings.ContainsAny(t.Token, "\r\n") {
		return errors.New("invalid API token")
	}
	return nil
}
func (s *Service) crypt(value string, encrypt bool) (string, error) {
	block, err := aes.NewCipher(s.key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	if encrypt {
		nonce := make([]byte, gcm.NonceSize())
		if _, err = rand.Read(nonce); err != nil {
			return "", err
		}
		return base64.StdEncoding.EncodeToString(gcm.Seal(nonce, nonce, []byte(value), nil)), nil
	}
	data, err := base64.StdEncoding.DecodeString(value)
	if err != nil || len(data) < gcm.NonceSize() {
		return "", errors.New("invalid stored deployment credential")
	}
	plain, err := gcm.Open(nil, data[:gcm.NonceSize()], data[gcm.NonceSize():], nil)
	return string(plain), err
}
func (s *Service) SaveTarget(ctx context.Context, space string, t Target) (Target, error) {
	if err := t.Validate(); err != nil {
		return Target{}, err
	}
	if t.ID == "" && t.Token == "" {
		return Target{}, errors.New("enter an API token")
	}
	if t.ID == "" {
		t.ID = id("tgt_")
	}
	var encrypted string
	var err error
	if t.Token != "" {
		encrypted, err = s.crypt(t.Token, true)
		if err != nil {
			return Target{}, err
		}
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO static_deploy_targets(id,space_id,name,provider,project,account,site_url,token_ciphertext) VALUES($1,$2,$3,$4,$5,$6,$7,$8) ON CONFLICT(id) DO UPDATE SET name=$3,provider=$4,project=$5,account=$6,site_url=$7,token_ciphertext=CASE WHEN $8='' THEN static_deploy_targets.token_ciphertext ELSE $8 END WHERE static_deploy_targets.space_id=$2`, t.ID, space, t.Name, t.Provider, t.Project, t.Account, t.SiteURL, encrypted)
	t.Token = ""
	return t, err
}
func (s *Service) Targets(ctx context.Context, space string) ([]Target, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,name,provider,project,account,site_url FROM static_deploy_targets WHERE space_id=$1 ORDER BY created_at,id`, space)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []Target{}
	for rows.Next() {
		var t Target
		if err := rows.Scan(&t.ID, &t.Name, &t.Provider, &t.Project, &t.Account, &t.SiteURL); err != nil {
			return nil, err
		}
		items = append(items, t)
	}
	return items, rows.Err()
}
func (s *Service) target(ctx context.Context, space, target string) (Target, error) {
	var t Target
	var token string
	err := s.db.QueryRowContext(ctx, `SELECT id,name,provider,project,account,site_url,token_ciphertext FROM static_deploy_targets WHERE id=$1 AND space_id=$2`, target, space).Scan(&t.ID, &t.Name, &t.Provider, &t.Project, &t.Account, &t.SiteURL, &token)
	if errors.Is(err, sql.ErrNoRows) {
		return t, ErrNotFound
	}
	if err != nil {
		return t, err
	}
	t.Token, err = s.crypt(token, false)
	if err != nil {
		return t, errors.New("could not decrypt deployment token; edit the target and replace its token")
	}
	return t, nil
}
func (s *Service) DeleteTarget(ctx context.Context, space, target string) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM static_deploy_targets t WHERE id=$1 AND space_id=$2 AND NOT EXISTS(SELECT 1 FROM static_deployments d WHERE d.target_id=t.id AND d.status='deploying')`, target, space)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrConflict
	}
	return nil
}
func (s *Service) Deploy(ctx context.Context, space, build, target string) (Deployment, error) {
	t, err := s.target(ctx, space, target)
	if err != nil {
		return Deployment{}, err
	}
	data, err := s.Download(ctx, space, build)
	if err != nil {
		return Deployment{}, err
	}
	var raw []byte
	if err = s.db.QueryRowContext(ctx, `SELECT options FROM static_builds WHERE id=$1 AND space_id=$2`, build, space).Scan(&raw); err != nil {
		return Deployment{}, err
	}
	var o Options
	if err = json.Unmarshal(raw, &o); err != nil {
		return Deployment{}, err
	}
	if o.SiteURL != t.SiteURL {
		return Deployment{}, errors.New("build URL differs from the target URL; build again using the target URL")
	}
	d := Deployment{ID: id("dep_"), BuildID: build, TargetID: &t.ID, TargetName: t.Name, Provider: t.Provider, Status: "deploying", CreatedAt: time.Now().UTC(), URL: t.SiteURL}
	_, err = s.db.ExecContext(ctx, `INSERT INTO static_deployments(id,space_id,build_id,target_id,target_name,provider,status,url,created_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9)`, d.ID, space, build, t.ID, t.Name, t.Provider, d.Status, d.URL, d.CreatedAt)
	if err != nil {
		if strings.Contains(err.Error(), "23505") {
			return d, ErrConflict
		}
		return d, err
	}
	go s.runDeploy(space, d, t, data)
	return d, nil
}
func (s *Service) runDeploy(space string, d Deployment, t Target, data []byte) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	var providerID, deployURL string
	err := func() (err error) {
		defer func() {
			if recover() != nil {
				err = errors.New("deployment interrupted unexpectedly; check the provider before retrying")
			}
		}()
		select {
		case s.jobs <- struct{}{}:
			defer func() { <-s.jobs }()
		case <-ctx.Done():
			return errors.New("deployment queue timed out; try again")
		}
		providerID, deployURL, err = s.publish(ctx, t, data)
		return err
	}()
	status, message := "success", ""
	if err != nil {
		status = "error"
		message = strings.ReplaceAll(err.Error(), t.Token, "[redacted]")
	}
	if deployURL == "" {
		deployURL = t.SiteURL
	}
	persist, c := context.WithTimeout(context.Background(), 15*time.Second)
	defer c()
	_, saveErr := s.db.ExecContext(persist, `UPDATE static_deployments SET status=$1,provider_id=$2,url=$3,error=$4,finished_at=NOW() WHERE id=$5 AND space_id=$6`, status, providerID, deployURL, message, d.ID, space)
	if saveErr != nil {
		slog.Error("save static deployment result", "deployment", d.ID, "error", saveErr)
	}
}
func (s *Service) Deployments(ctx context.Context, space string, page int) ([]Deployment, int, error) {
	var total int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM static_deployments WHERE space_id=$1`, space).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id,build_id,target_id,target_name,provider,status,provider_id,url,error,created_at,finished_at FROM static_deployments WHERE space_id=$1 ORDER BY created_at DESC,id DESC LIMIT 20 OFFSET $2`, space, (page-1)*20)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	items := []Deployment{}
	for rows.Next() {
		var d Deployment
		if err := rows.Scan(&d.ID, &d.BuildID, &d.TargetID, &d.TargetName, &d.Provider, &d.Status, &d.ProviderID, &d.URL, &d.Error, &d.CreatedAt, &d.FinishedAt); err != nil {
			return nil, 0, err
		}
		items = append(items, d)
	}
	return items, total, rows.Err()
}
