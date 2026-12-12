package forms

import (
	"context"
	"crypto/rand"
	"database/sql"
	"dhi/internal/regional"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"dhi/internal/auth"
	"dhi/internal/content"
	"dhi/internal/mail"
	"dhi/internal/permissions"
	"dhi/internal/schema"
)

var ErrNotFound = errors.New("not found")
var ErrForbidden = errors.New("forbidden")
var ErrInvalid = errors.New("invalid form input")

type Service struct {
	db         *sql.DB
	schema     *schema.Service
	content    *content.Service
	mail       *mail.Service
	httpClient *http.Client
}

type Definition struct {
	CollectionName     string                   `json:"collection_name"`
	CollectionLabel    string                   `json:"collection_label"`
	Enabled            bool                     `json:"enabled"`
	Managed            bool                     `json:"managed"`
	SuccessMessage     string                   `json:"success_message"`
	RedirectURL        string                   `json:"redirect_url"`
	EmailNotifications bool                     `json:"email_notifications"`
	NotifyEmails       []string                 `json:"notify_emails"`
	CaptchaEnabled     bool                     `json:"captcha_enabled"`
	CaptchaProvider    string                   `json:"captcha_provider"`
	CaptchaSiteKey     string                   `json:"captcha_site_key"`
	CaptchaSecretSet   bool                     `json:"captcha_secret_set"`
	Fields             []schema.FieldDefinition `json:"fields"`
	SubmissionCounts   map[string]int           `json:"submission_counts"`
}

type Submission struct {
	EntryID     string         `json:"id"`
	FormName    string         `json:"form_name"`
	FormLabel   string         `json:"form_label"`
	Data        map[string]any `json:"data"`
	Status      string         `json:"status"`
	SubmittedAt time.Time      `json:"submitted_at"`
	SubmittedIP string         `json:"ip"`
}

type PublicField struct {
	Name        string   `json:"name"`
	Label       string   `json:"label"`
	Type        string   `json:"type"`
	Required    bool     `json:"required"`
	Placeholder string   `json:"placeholder,omitempty"`
	Options     []string `json:"options,omitempty"`
}

type PublicForm struct {
	Regional        regional.Settings `json:"regional"`
	SpaceSlug       string            `json:"space_slug"`
	SpaceName       string            `json:"space_name"`
	CollectionName  string            `json:"collection_name"`
	CollectionLabel string            `json:"collection_label"`
	ActionURL       string            `json:"action_url"`
	SuccessMessage  string            `json:"success_message"`
	RedirectURL     string            `json:"redirect_url"`
	CaptchaProvider string            `json:"captcha_provider,omitempty"`
	CaptchaSiteKey  string            `json:"captcha_site_key,omitempty"`
	Fields          []PublicField     `json:"fields"`
}

type CreateFormInput struct {
	CollectionName  string `json:"collection_name"`
	CollectionLabel string `json:"collection_label"`
}

type UpdateFormConfigInput struct {
	Enabled            bool     `json:"enabled"`
	SuccessMessage     string   `json:"success_message"`
	RedirectURL        string   `json:"redirect_url"`
	EmailNotifications bool     `json:"email_notifications"`
	NotifyEmails       []string `json:"notify_emails"`
	CaptchaEnabled     bool     `json:"captcha_enabled"`
	CaptchaProvider    string   `json:"captcha_provider"`
	CaptchaSiteKey     string   `json:"captcha_site_key"`
	CaptchaSecretKey   string   `json:"captcha_secret_key"`
}

type UpdateFormSchemaInput struct {
	Label  string                   `json:"label"`
	Fields []schema.FieldDefinition `json:"fields"`
}

type SubmitResult struct {
	Entry          content.Entry `json:"entry"`
	SuccessMessage string        `json:"success_message"`
	RedirectURL    string        `json:"redirect_url"`
}

func NewService(db *sql.DB, schemaService *schema.Service, contentService *content.Service, mailService *mail.Service) *Service {
	return &Service{
		db:      db,
		schema:  schemaService,
		content: contentService,
		mail:    mailService,
		httpClient: &http.Client{
			Timeout: 8 * time.Second,
		},
	}
}

func (s *Service) ListDefinitions(ctx context.Context, userID, spaceSlug string) ([]Definition, error) {
	collections, err := s.schema.ListCollections(ctx, userID, spaceSlug)
	if err != nil {
		return nil, err
	}
	space, err := s.schema.GetSpace(ctx, userID, spaceSlug)
	if err != nil {
		return nil, err
	}
	countsByCollection, err := s.submissionCountsByCollection(ctx, space.ID)
	if err != nil {
		return nil, err
	}
	definitions := make([]Definition, 0, len(collections))
	for _, collection := range collections {
		if !collection.Settings.Form.Managed {
			continue
		}
		if _, err := publicFormFields(collection); err != nil {
			continue
		}
		definitions = append(definitions, definitionFromCollection(collection, countsByCollection[collection.Name]))
	}
	return definitions, nil
}

func (s *Service) CreateForm(ctx context.Context, userID, spaceSlug string, input CreateFormInput) (Definition, error) {
	name := strings.TrimSpace(input.CollectionName)
	label := strings.TrimSpace(input.CollectionLabel)
	if name == "" || label == "" {
		return Definition{}, fmt.Errorf("%w: collection name and label are required", ErrInvalid)
	}

	collection, err := s.schema.GetCollection(ctx, userID, spaceSlug, name)
	if err != nil {
		if !errors.Is(err, schema.ErrNotFound) {
			return Definition{}, err
		}
		created, createErr := s.schema.CreateCollection(ctx, userID, spaceSlug, schema.CreateCollectionInput{
			Name:  name,
			Label: label,
			Schema: schema.CollectionSchema{
				Localized: false,
				Fields:    defaultFormFields(),
			},
			Settings: schema.CollectionSettings{
				Form: schema.CollectionFormSettings{
					Managed:        true,
					Enabled:        false,
					SuccessMessage: "Thank you for your submission.",
					Captcha:        schema.CollectionFormCaptchaConfig{Provider: "turnstile"},
				},
			},
		})
		if createErr != nil {
			return Definition{}, createErr
		}
		return definitionFromCollection(created, map[string]int{}), nil
	}

	if collection.Settings.Form.Managed {
		return Definition{}, fmt.Errorf("%w: a form already exists for this collection", ErrInvalid)
	}
	if _, err := publicFormFields(collection); err != nil {
		return Definition{}, err
	}
	settings := collection.Settings
	settings.Form.Managed = true
	settings.Form.Enabled = false
	if strings.TrimSpace(settings.Form.SuccessMessage) == "" {
		settings.Form.SuccessMessage = "Thank you for your submission."
	}
	if strings.TrimSpace(settings.Form.Captcha.Provider) == "" {
		settings.Form.Captcha.Provider = "turnstile"
	}
	updated, err := s.schema.UpdateCollection(ctx, userID, spaceSlug, collection.Name, schema.UpdateCollectionInput{
		Label:    firstNonEmpty(label, collection.Label),
		Schema:   collection.Schema,
		Settings: settings,
	})
	if err != nil {
		return Definition{}, err
	}
	return definitionFromCollection(updated, map[string]int{}), nil
}

func (s *Service) UpdateConfig(ctx context.Context, userID, spaceSlug, collectionName string, input UpdateFormConfigInput) (Definition, error) {
	collection, err := s.schema.GetCollection(ctx, userID, spaceSlug, collectionName)
	if err != nil {
		return Definition{}, err
	}
	if _, err := publicFormFields(collection); err != nil {
		return Definition{}, err
	}
	settings := collection.Settings
	settings.Form.Managed = true
	settings.Form.Enabled = input.Enabled
	settings.Form.SuccessMessage = strings.TrimSpace(firstNonEmpty(input.SuccessMessage, settings.Form.SuccessMessage))
	settings.Form.RedirectURL = strings.TrimSpace(input.RedirectURL)
	settings.Form.EmailNotifications = input.EmailNotifications
	settings.Form.NotifyEmails = input.NotifyEmails
	settings.Form.Captcha.Enabled = input.CaptchaEnabled
	settings.Form.Captcha.Provider = input.CaptchaProvider
	settings.Form.Captcha.SiteKey = strings.TrimSpace(input.CaptchaSiteKey)
	if strings.TrimSpace(input.CaptchaSecretKey) != "" {
		settings.Form.Captcha.SecretKey = strings.TrimSpace(input.CaptchaSecretKey)
	}
	updated, err := s.schema.UpdateCollection(ctx, userID, spaceSlug, collectionName, schema.UpdateCollectionInput{
		Label:    collection.Label,
		Schema:   collection.Schema,
		Settings: settings,
	})
	if err != nil {
		return Definition{}, err
	}
	counts, err := s.submissionCountsByCollection(ctx, updated.SpaceID)
	if err != nil {
		return Definition{}, err
	}
	return definitionFromCollection(updated, counts[updated.Name]), nil
}

func (s *Service) UpdateSchema(ctx context.Context, userID, spaceSlug, collectionName string, input UpdateFormSchemaInput) (Definition, error) {
	collection, err := s.schema.GetCollection(ctx, userID, spaceSlug, collectionName)
	if err != nil {
		return Definition{}, err
	}
	fields := normalizeBuilderFields(input.Fields)
	if len(fields) == 0 {
		return Definition{}, fmt.Errorf("%w: at least one field is required", ErrInvalid)
	}
	nextCollection := collection
	nextCollection.Label = firstNonEmpty(strings.TrimSpace(input.Label), collection.Label)
	nextCollection.Schema.Fields = fields
	if _, err := publicFormFields(nextCollection); err != nil {
		return Definition{}, err
	}
	updated, err := s.schema.UpdateCollection(ctx, userID, spaceSlug, collectionName, schema.UpdateCollectionInput{
		Label:    nextCollection.Label,
		Schema:   nextCollection.Schema,
		Settings: ensureManagedFormSettings(collection.Settings),
	})
	if err != nil {
		return Definition{}, err
	}
	counts, err := s.submissionCountsByCollection(ctx, updated.SpaceID)
	if err != nil {
		return Definition{}, err
	}
	return definitionFromCollection(updated, counts[updated.Name]), nil
}

type SubmissionPage struct {
	Submissions []Submission `json:"submissions"`
	Total       int          `json:"total"`
	Page        int          `json:"page"`
	Limit       int          `json:"limit"`
}

func (s *Service) ListSubmissions(ctx context.Context, userID, spaceSlug string, allowedCollections []string, role permissions.RoleDefinition, statusFilter, formFilter string, page, limit int) (SubmissionPage, error) {
	space, err := s.schema.GetSpace(ctx, userID, spaceSlug)
	if err != nil {
		return SubmissionPage{}, err
	}
	managed, err := s.managedCollectionMap(ctx, space.ID, allowedCollections)
	if err != nil {
		return SubmissionPage{}, err
	}
	collections := []string{}
	for name := range managed {
		if permissions.CollectionActionAllowed(role, name, "read") || permissions.CollectionActionAllowed(role, name, "update") || permissions.CollectionActionAllowed(role, name, "delete") {
			collections = append(collections, name)
		}
	}
	sort.Strings(collections)
	return s.querySubmissionPage(ctx, space.ID, collections, role, statusFilter, formFilter, page, limit)
}

func (s *Service) querySubmissionPage(ctx context.Context, spaceID string, collections []string, role permissions.RoleDefinition, statusFilter, formFilter string, page, limit int) (SubmissionPage, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	statusFilter = strings.TrimSpace(statusFilter)
	if statusFilter == "all" {
		statusFilter = ""
	}
	if statusFilter != "" && statusFilter != "new" && statusFilter != "reviewed" && statusFilter != "spam" {
		return SubmissionPage{}, fmt.Errorf("%w: unsupported submission status", ErrInvalid)
	}
	result := SubmissionPage{Submissions: []Submission{}, Page: 1, Limit: limit}
	if len(collections) == 0 {
		return result, nil
	}
	args := []any{spaceID}
	placeholders := []string{}
	for _, name := range collections {
		args = append(args, name)
		placeholders = append(placeholders, fmt.Sprintf("$%d", len(args)))
	}
	where := " WHERE fs.space_id = $1 AND c.name IN (" + strings.Join(placeholders, ",") + ")"
	if statusFilter != "" {
		args = append(args, statusFilter)
		where += fmt.Sprintf(" AND e.status = $%d", len(args))
	}
	if strings.TrimSpace(formFilter) != "" {
		args = append(args, strings.TrimSpace(formFilter))
		where += fmt.Sprintf(" AND c.name = $%d", len(args))
	}
	from := " FROM form_submissions fs JOIN entries e ON e.id = fs.entry_id JOIN collections c ON c.id = e.collection_id"
	// Keep totals and rows in the same snapshot when submissions arrive or are deleted.
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return SubmissionPage{}, err
	}
	defer tx.Rollback()
	if err := tx.QueryRowContext(ctx, "SELECT COUNT(*)"+from+where, args...).Scan(&result.Total); err != nil {
		return SubmissionPage{}, fmt.Errorf("count form submissions: %w", err)
	}
	lastPage := (result.Total + limit - 1) / limit
	if lastPage < 1 {
		lastPage = 1
	}
	if page > lastPage {
		page = lastPage
	}
	result.Page = page
	args = append(args, limit, (page-1)*limit)
	rows, err := tx.QueryContext(ctx, "SELECT e.id, c.name, c.label, c.schema, e.data, e.status, fs.submitted_at, fs.submitted_ip"+from+where+fmt.Sprintf(" ORDER BY fs.submitted_at DESC, e.id DESC LIMIT $%d OFFSET $%d", len(args)-1, len(args)), args...)
	if err != nil {
		return SubmissionPage{}, fmt.Errorf("list form submissions: %w", err)
	}
	defer rows.Close()
	items := []Submission{}
	for rows.Next() {
		var item Submission
		var schemaJSON []byte
		var dataJSON []byte
		if err := rows.Scan(&item.EntryID, &item.FormName, &item.FormLabel, &schemaJSON, &dataJSON, &item.Status, &item.SubmittedAt, &item.SubmittedIP); err != nil {
			return SubmissionPage{}, fmt.Errorf("scan form submission: %w", err)
		}
		if len(dataJSON) > 0 {
			if err := json.Unmarshal(dataJSON, &item.Data); err != nil {
				return SubmissionPage{}, fmt.Errorf("decode submission data: %w", err)
			}
		}
		if item.Data == nil {
			item.Data = map[string]any{}
		}
		var schemaDef schema.CollectionSchema
		if len(schemaJSON) > 0 {
			if err := json.Unmarshal(schemaJSON, &schemaDef); err != nil {
				return SubmissionPage{}, fmt.Errorf("decode submission schema: %w", err)
			}
		}
		item.Data = filterSubmissionData(item.Data, schemaDef.Fields, item.FormName, role)
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return SubmissionPage{}, err
	}
	if err := rows.Close(); err != nil {
		return SubmissionPage{}, err
	}
	if err := tx.Commit(); err != nil {
		return SubmissionPage{}, err
	}
	result.Submissions = items
	return result, nil
}

func (s *Service) UpdateSubmissionStatus(ctx context.Context, userID, spaceSlug, entryID, status string, allowedCollections []string) (Submission, error) {
	space, err := s.schema.GetSpace(ctx, userID, spaceSlug)
	if err != nil {
		return Submission{}, err
	}
	status = strings.TrimSpace(strings.ToLower(status))
	if status != "reviewed" && status != "spam" {
		return Submission{}, fmt.Errorf("%w: unsupported submission status", ErrInvalid)
	}
	submission, collectionID, err := s.loadSubmission(ctx, space.ID, entryID)
	if err != nil {
		return Submission{}, err
	}
	if !collectionAllowed(submission.FormName, allowedCollections) {
		return Submission{}, ErrForbidden
	}
	if _, err := s.db.ExecContext(ctx, `
UPDATE entries
SET status = $2, updated_at = NOW()
WHERE id = $1 AND collection_id = $3;
`, entryID, status, collectionID); err != nil {
		return Submission{}, fmt.Errorf("update submission status: %w", err)
	}
	submission.Status = status
	return submission, nil
}

func (s *Service) DeleteSubmission(ctx context.Context, userID, spaceSlug, entryID string, allowedCollections []string) error {
	space, err := s.schema.GetSpace(ctx, userID, spaceSlug)
	if err != nil {
		return err
	}
	submission, collectionID, err := s.loadSubmission(ctx, space.ID, entryID)
	if err != nil {
		return err
	}
	if !collectionAllowed(submission.FormName, allowedCollections) {
		return ErrForbidden
	}
	if _, err := s.db.ExecContext(ctx, `DELETE FROM entries WHERE id = $1 AND collection_id = $2;`, entryID, collectionID); err != nil {
		return fmt.Errorf("delete submission entry: %w", err)
	}
	return nil
}

func (s *Service) PublicForm(ctx context.Context, spaceSlug, collectionName, baseURL string) (PublicForm, error) {
	space, collection, err := s.loadPublicManagedCollection(ctx, spaceSlug, collectionName, true)
	if err != nil {
		return PublicForm{}, err
	}
	fields, err := publicFormFields(collection)
	if err != nil {
		return PublicForm{}, err
	}
	form := PublicForm{
		Regional:        space.Site.Regional,
		SpaceSlug:       space.Slug,
		SpaceName:       space.Name,
		CollectionName:  collection.Name,
		CollectionLabel: collection.Label,
		ActionURL:       strings.TrimRight(baseURL, "/") + fmt.Sprintf("/api/v1/public/spaces/%s/forms/%s/submit", spaceSlug, collectionName),
		SuccessMessage:  collection.Settings.Form.SuccessMessage,
		RedirectURL:     collection.Settings.Form.RedirectURL,
		Fields:          fields,
	}
	if collection.Settings.Form.Captcha.Enabled {
		form.CaptchaProvider = collection.Settings.Form.Captcha.Provider
		form.CaptchaSiteKey = collection.Settings.Form.Captcha.SiteKey
	}
	return form, nil
}

func (s *Service) Submit(ctx context.Context, spaceSlug, collectionName string, payload map[string][]string, remoteIP, userAgent string) (SubmitResult, error) {
	space, collection, err := s.loadPublicManagedCollection(ctx, spaceSlug, collectionName, true)
	if err != nil {
		return SubmitResult{}, err
	}
	fields, err := publicFormFields(collection)
	if err != nil {
		return SubmitResult{}, err
	}

	if collection.Settings.Form.Captcha.Enabled {
		if err := s.verifyCaptcha(ctx, collection.Settings.Form.Captcha, firstNonEmpty(tokenValue(payload, "cf-turnstile-response"), tokenValue(payload, "g-recaptcha-response"), tokenValue(payload, "h-captcha-response")), remoteIP); err != nil {
			return SubmitResult{}, err
		}
	}

	data, err := submissionData(fields, payload)
	if err != nil {
		return SubmitResult{}, err
	}

	actorID, err := s.ensureSystemActor(ctx, space.OrganizationID)
	if err != nil {
		return SubmitResult{}, err
	}
	entry, err := s.content.CreatePublicEntry(ctx, actorID, spaceSlug, collectionName, content.PutEntryInput{
		Data:   data,
		Status: "new",
		Locale: "",
	})
	if err != nil {
		return SubmitResult{}, err
	}

	if _, err := s.db.ExecContext(ctx, `
INSERT INTO form_submissions (entry_id, space_id, collection_id, submitted_ip, submitted_user_agent, submitted_at)
VALUES ($1, $2, $3, $4, $5, $6);
`, entry.ID, space.ID, collection.ID, strings.TrimSpace(remoteIP), strings.TrimSpace(userAgent), time.Now().UTC()); err != nil {
		return SubmitResult{}, fmt.Errorf("insert form submission metadata: %w", err)
	}

	if collection.Settings.Form.EmailNotifications && len(collection.Settings.Form.NotifyEmails) > 0 {
		_ = s.sendNotifications(ctx, space, collection, entry)
	}

	return SubmitResult{
		Entry:          entry,
		SuccessMessage: collection.Settings.Form.SuccessMessage,
		RedirectURL:    collection.Settings.Form.RedirectURL,
	}, nil
}

func (s *Service) sendNotifications(ctx context.Context, space schema.Space, collection schema.Collection, entry content.Entry) error {
	if s.mail == nil {
		return nil
	}
	lines := make([]string, 0, len(entry.Data))
	for _, field := range collection.Schema.Fields {
		if value, ok := entry.Data[field.Name]; ok {
			lines = append(lines, fmt.Sprintf("%s: %v", field.Label, value))
		}
	}
	body := strings.Join(lines, "\n")
	subject := fmt.Sprintf("New submission: %s", firstNonEmpty(collection.Label, collection.Name))
	for _, email := range collection.Settings.Form.NotifyEmails {
		if err := s.mail.Send(ctx, mail.Message{
			ToEmail:   email,
			Subject:   subject,
			TextBody:  body,
			FromName:  space.Site.Email.FromName,
			FromEmail: space.Site.Email.FromEmail,
			ReplyTo:   space.Site.Email.ReplyToEmail,
		}); err != nil {
			return fmt.Errorf("send form notification: %w", err)
		}
	}
	return nil
}

func (s *Service) verifyCaptcha(ctx context.Context, cfg schema.CollectionFormCaptchaConfig, token, remoteIP string) error {
	if strings.TrimSpace(token) == "" {
		return fmt.Errorf("%w: captcha token is required", ErrInvalid)
	}
	endpoint := ""
	form := url.Values{}
	switch cfg.Provider {
	case "recaptcha":
		endpoint = "https://www.google.com/recaptcha/api/siteverify"
		form.Set("secret", cfg.SecretKey)
		form.Set("response", token)
	case "hcaptcha":
		endpoint = "https://hcaptcha.com/siteverify"
		form.Set("secret", cfg.SecretKey)
		form.Set("response", token)
	case "turnstile", "":
		endpoint = "https://challenges.cloudflare.com/turnstile/v0/siteverify"
		form.Set("secret", cfg.SecretKey)
		form.Set("response", token)
	default:
		return fmt.Errorf("%w: unsupported captcha provider", ErrInvalid)
	}
	if strings.TrimSpace(remoteIP) != "" {
		form.Set("remoteip", strings.TrimSpace(remoteIP))
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return fmt.Errorf("build captcha verification request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := s.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("%w: captcha verification failed", ErrInvalid)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return fmt.Errorf("read captcha verification response: %w", err)
	}
	var payload struct {
		Success bool `json:"success"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return fmt.Errorf("decode captcha verification response: %w", err)
	}
	if !payload.Success {
		return fmt.Errorf("%w: captcha verification failed", ErrInvalid)
	}
	return nil
}

func (s *Service) loadPublicManagedCollection(ctx context.Context, spaceSlug, collectionName string, requireEnabled bool) (schema.Space, schema.Collection, error) {
	space, err := s.schema.GetPublicSpace(ctx, spaceSlug)
	if err != nil {
		return schema.Space{}, schema.Collection{}, err
	}
	row := s.db.QueryRowContext(ctx, `
SELECT id, space_id, name, label, schema, settings, created_at, updated_at
FROM collections
WHERE space_id = $1 AND name = $2;
`, space.ID, collectionName)
	var collection schema.Collection
	var schemaJSON []byte
	var settingsJSON []byte
	if err := row.Scan(&collection.ID, &collection.SpaceID, &collection.Name, &collection.Label, &schemaJSON, &settingsJSON, &collection.CreatedAt, &collection.UpdatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return schema.Space{}, schema.Collection{}, ErrNotFound
		}
		return schema.Space{}, schema.Collection{}, fmt.Errorf("load public form collection: %w", err)
	}
	if err := json.Unmarshal(schemaJSON, &collection.Schema); err != nil {
		return schema.Space{}, schema.Collection{}, fmt.Errorf("decode form collection schema: %w", err)
	}
	if len(settingsJSON) > 0 {
		if err := json.Unmarshal(settingsJSON, &collection.Settings); err != nil {
			return schema.Space{}, schema.Collection{}, fmt.Errorf("decode form collection settings: %w", err)
		}
	}
	validatedSettings, err := schema.ValidateCollectionSettings(collection.Settings)
	if err != nil {
		return schema.Space{}, schema.Collection{}, err
	}
	collection.Settings = validatedSettings
	if !collection.Settings.Form.Managed {
		return schema.Space{}, schema.Collection{}, ErrNotFound
	}
	if requireEnabled && !collection.Settings.Form.Enabled {
		return schema.Space{}, schema.Collection{}, ErrForbidden
	}
	return space, collection, nil
}

func (s *Service) submissionCountsByCollection(ctx context.Context, spaceID string) (map[string]map[string]int, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT c.name, e.status, COUNT(*)
FROM form_submissions fs
JOIN entries e ON e.id = fs.entry_id
JOIN collections c ON c.id = fs.collection_id
WHERE fs.space_id = $1
GROUP BY c.name, e.status;
`, spaceID)
	if err != nil {
		return nil, fmt.Errorf("query submission counts: %w", err)
	}
	defer rows.Close()

	out := map[string]map[string]int{}
	for rows.Next() {
		var collectionName string
		var status string
		var count int
		if err := rows.Scan(&collectionName, &status, &count); err != nil {
			return nil, fmt.Errorf("scan submission count: %w", err)
		}
		if out[collectionName] == nil {
			out[collectionName] = map[string]int{}
		}
		out[collectionName][status] = count
		out[collectionName]["all"] += count
	}
	return out, rows.Err()
}

func (s *Service) managedCollectionMap(ctx context.Context, spaceID string, allowedCollections []string) (map[string]struct{}, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT name, settings
FROM collections
WHERE space_id = $1;
`, spaceID)
	if err != nil {
		return nil, fmt.Errorf("load managed form collections: %w", err)
	}
	defer rows.Close()
	allowed := map[string]struct{}{}
	allowedFilter := map[string]struct{}{}
	for _, name := range allowedCollections {
		allowedFilter[name] = struct{}{}
	}
	for rows.Next() {
		var name string
		var settingsJSON []byte
		if err := rows.Scan(&name, &settingsJSON); err != nil {
			return nil, fmt.Errorf("scan managed form collection: %w", err)
		}
		if len(allowedFilter) > 0 {
			if _, ok := allowedFilter[name]; !ok {
				continue
			}
		}
		settings := schema.DefaultCollectionSettings()
		if len(settingsJSON) > 0 {
			if err := json.Unmarshal(settingsJSON, &settings); err != nil {
				return nil, fmt.Errorf("decode managed form settings: %w", err)
			}
		}
		if settings.Form.Managed {
			allowed[name] = struct{}{}
		}
	}
	return allowed, rows.Err()
}

func (s *Service) GetSubmission(ctx context.Context, userID, spaceSlug, entryID string, allowedCollections []string) (Submission, error) {
	space, err := s.schema.GetSpace(ctx, userID, spaceSlug)
	if err != nil {
		return Submission{}, err
	}
	submission, _, err := s.loadSubmission(ctx, space.ID, entryID)
	if err != nil {
		return Submission{}, err
	}
	if !collectionAllowed(submission.FormName, allowedCollections) {
		return Submission{}, ErrForbidden
	}
	return submission, nil
}

func (s *Service) loadSubmission(ctx context.Context, spaceID, entryID string) (Submission, string, error) {
	row := s.db.QueryRowContext(ctx, `
SELECT e.id, c.name, c.label, e.data, e.status, fs.submitted_at, fs.submitted_ip, e.collection_id
FROM form_submissions fs
JOIN entries e ON e.id = fs.entry_id
JOIN collections c ON c.id = e.collection_id
WHERE fs.space_id = $1 AND fs.entry_id = $2;
`, spaceID, entryID)
	var item Submission
	var dataJSON []byte
	var collectionID string
	if err := row.Scan(&item.EntryID, &item.FormName, &item.FormLabel, &dataJSON, &item.Status, &item.SubmittedAt, &item.SubmittedIP, &collectionID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Submission{}, "", ErrNotFound
		}
		return Submission{}, "", fmt.Errorf("load submission: %w", err)
	}
	if err := json.Unmarshal(dataJSON, &item.Data); err != nil {
		return Submission{}, "", fmt.Errorf("decode submission payload: %w", err)
	}
	return item, collectionID, nil
}

func (s *Service) ensureSystemActor(ctx context.Context, organizationID string) (string, error) {
	email := fmt.Sprintf("forms+%s@system.dhi.local", organizationID)
	var userID string
	err := s.db.QueryRowContext(ctx, `
SELECT id FROM users WHERE organization_id = $1 AND email = $2;
`, organizationID, email).Scan(&userID)
	if err == nil {
		return userID, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return "", fmt.Errorf("load forms system actor: %w", err)
	}

	userID, err = randomID("usr")
	if err != nil {
		return "", err
	}
	passwordRaw, err := randomBytes(32)
	if err != nil {
		return "", err
	}
	hasher := auth.NewPasswordHasher()
	passwordHash, passwordAlgo, err := hasher.Hash(passwordRaw)
	if err != nil {
		return "", err
	}
	now := time.Now().UTC()
	if _, err := s.db.ExecContext(ctx, `
INSERT INTO users (id, organization_id, email, password_hash, password_algo, name, is_owner, email_verified, mfa_enabled, created_at, updated_at, last_login_at)
VALUES ($1, $2, $3, $4, $5, 'Forms Automation', FALSE, TRUE, FALSE, $6, $6, NULL);
`, userID, organizationID, email, passwordHash, passwordAlgo, now); err != nil {
		return "", fmt.Errorf("create forms system actor: %w", err)
	}
	return userID, nil
}

func defaultFormFields() []schema.FieldDefinition {
	return []schema.FieldDefinition{
		{Name: "name", Label: "Name", Type: "text", Required: true, Placeholder: "Your name"},
		{Name: "email", Label: "Email", Type: "email", Required: true, Placeholder: "you@example.com"},
		{Name: "message", Label: "Message", Type: "textarea", Required: true, Placeholder: "How can we help?"},
	}
}

func normalizeBuilderFields(fields []schema.FieldDefinition) []schema.FieldDefinition {
	out := make([]schema.FieldDefinition, 0, len(fields))
	for _, field := range fields {
		if strings.TrimSpace(field.Name) == "" && strings.TrimSpace(field.Label) != "" {
			field.Name = strings.ToLower(strings.Trim(strings.ReplaceAll(field.Label, " ", "_"), "_"))
		}
		if strings.TrimSpace(field.Type) == "checkbox" {
			field.Type = "boolean"
		}
		out = append(out, field)
	}
	return out
}

func ensureManagedFormSettings(settings schema.CollectionSettings) schema.CollectionSettings {
	settings.Form.Managed = true
	if settings.Form.SuccessMessage == "" {
		settings.Form.SuccessMessage = "Thank you for your submission."
	}
	if settings.Form.Captcha.Provider == "" {
		settings.Form.Captcha.Provider = "turnstile"
	}
	return settings
}

func publicFormFields(collection schema.Collection) ([]PublicField, error) {
	fields := make([]PublicField, 0, len(collection.Schema.Fields))
	for _, field := range collection.Schema.Fields {
		switch field.Type {
		case "text", "textarea", "email", "url", "number", "boolean", "select", "multiselect", "date", "datetime":
		default:
			return nil, fmt.Errorf("%w: field type %s is not supported in public forms", ErrInvalid, field.Type)
		}
		fields = append(fields, PublicField{
			Name:        field.Name,
			Label:       field.Label,
			Type:        field.Type,
			Required:    field.Required,
			Placeholder: field.Placeholder,
			Options:     field.Options,
		})
	}
	return fields, nil
}

func definitionFromCollection(collection schema.Collection, counts map[string]int) Definition {
	return Definition{
		CollectionName:     collection.Name,
		CollectionLabel:    firstNonEmpty(collection.Label, collection.Name),
		Enabled:            collection.Settings.Form.Enabled,
		Managed:            collection.Settings.Form.Managed,
		SuccessMessage:     collection.Settings.Form.SuccessMessage,
		RedirectURL:        collection.Settings.Form.RedirectURL,
		EmailNotifications: collection.Settings.Form.EmailNotifications,
		NotifyEmails:       collection.Settings.Form.NotifyEmails,
		CaptchaEnabled:     collection.Settings.Form.Captcha.Enabled,
		CaptchaProvider:    collection.Settings.Form.Captcha.Provider,
		CaptchaSiteKey:     collection.Settings.Form.Captcha.SiteKey,
		CaptchaSecretSet:   strings.TrimSpace(collection.Settings.Form.Captcha.SecretKey) != "",
		Fields:             collection.Schema.Fields,
		SubmissionCounts:   normalizeCounts(counts),
	}
}

func filterSubmissionData(data map[string]any, fields []schema.FieldDefinition, collectionName string, role permissions.RoleDefinition) map[string]any {
	if strings.TrimSpace(role.Name) == "" {
		return data
	}
	filtered := map[string]any{}
	for _, field := range fields {
		if !fieldReadableForRole(field, collectionName, role) {
			continue
		}
		if value, ok := data[field.Name]; ok {
			filtered[field.Name] = value
		}
	}
	return filtered
}

func fieldReadableForRole(field schema.FieldDefinition, collectionName string, role permissions.RoleDefinition) bool {
	if strings.TrimSpace(role.Name) != "" {
		switch permissions.FieldAccessFor(role, collectionName, field.Name) {
		case permissions.FieldAccessHidden:
			return false
		case permissions.FieldAccessRead, permissions.FieldAccessWrite:
		}
	}
	if len(field.ReadRoles) == 0 {
		return true
	}
	roleName := strings.TrimSpace(strings.ToLower(role.Name))
	for _, allowed := range field.ReadRoles {
		if allowed == roleName {
			return true
		}
	}
	return false
}

func normalizeCounts(counts map[string]int) map[string]int {
	if counts == nil {
		counts = map[string]int{}
	}
	return map[string]int{
		"all":      counts["all"],
		"new":      counts["new"],
		"reviewed": counts["reviewed"],
		"spam":     counts["spam"],
	}
}

func collectionAllowed(name string, allowedCollections []string) bool {
	if len(allowedCollections) == 0 {
		return true
	}
	for _, item := range allowedCollections {
		if item == name {
			return true
		}
	}
	return false
}

func tokenValue(payload map[string][]string, key string) string {
	return firstValue(payload[key])
}

func firstValue(values []string) string {
	if len(values) == 0 {
		return ""
	}
	return values[0]
}

func randomID(prefix string) (string, error) {
	buf := make([]byte, 12)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate %s id: %w", prefix, err)
	}
	return fmt.Sprintf("%s_%s", prefix, hex.EncodeToString(buf)), nil
}

func randomBytes(size int) (string, error) {
	buf := make([]byte, size)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate random bytes: %w", err)
	}
	return base64.RawStdEncoding.EncodeToString(buf), nil
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}

// FilterSubmissionForRole keeps mutation responses consistent with submission lists.
func (s *Service) FilterSubmissionForRole(ctx context.Context, userID, spaceSlug string, item Submission, role permissions.RoleDefinition) Submission {
	collection, err := s.schema.GetCollection(ctx, userID, spaceSlug, item.FormName)
	if err != nil {
		item.Data = map[string]any{}
		return item
	}
	item.Data = filterSubmissionData(item.Data, collection.Schema.Fields, item.FormName, role)
	return item
}

func submissionData(fields []PublicField, payload map[string][]string) (map[string]any, error) {
	data := map[string]any{}
	for _, field := range fields {
		raw := payload[field.Name]
		switch field.Type {
		case "multiselect":
			values := make([]string, 0, len(raw))
			for _, item := range raw {
				text := strings.TrimSpace(item)
				if text != "" {
					values = append(values, text)
				}
			}
			if field.Required && len(values) == 0 {
				return nil, fmt.Errorf("%w: %s is required", ErrInvalid, field.Label)
			}
			data[field.Name] = values
		case "boolean":
			checked := len(raw) > 0 && (raw[0] == "true" || raw[0] == "on" || raw[0] == "1")
			if field.Required && !checked {
				return nil, fmt.Errorf("%w: %s is required", ErrInvalid, field.Label)
			}
			data[field.Name] = checked
		default:
			text := strings.TrimSpace(firstValue(raw))
			if text == "" {
				if field.Required {
					return nil, fmt.Errorf("%w: %s is required", ErrInvalid, field.Label)
				}
				continue
			}
			data[field.Name] = text
		}
	}

	return data, nil
}
