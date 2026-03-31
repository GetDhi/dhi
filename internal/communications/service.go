package communications

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"dhi/internal/content"
	"dhi/internal/mail"
)

var ErrNotFound = errors.New("not found")
var ErrInvalid = errors.New("invalid communications input")

type Service struct {
	db      *sql.DB
	content *content.Service
	mail    *mail.Service
}

type Comment struct {
	ID          string     `json:"id"`
	SpaceID     string     `json:"space_id"`
	EntryID     string     `json:"entry_id"`
	ParentID    string     `json:"parent_id,omitempty"`
	AuthorName  string     `json:"author_name"`
	AuthorEmail string     `json:"author_email"`
	Body        string     `json:"body"`
	Status      string     `json:"status"`
	ApprovedAt  *time.Time `json:"approved_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	Replies     []Comment  `json:"replies,omitempty"`
}

type Subscriber struct {
	ID               string         `json:"id"`
	SpaceID          string         `json:"space_id"`
	Email            string         `json:"email"`
	Name             string         `json:"name"`
	Status           string         `json:"status"`
	UnsubscribeToken string         `json:"unsubscribe_token,omitempty"`
	Metadata         map[string]any `json:"metadata,omitempty"`
	SubscribedAt     time.Time      `json:"subscribed_at"`
	UnsubscribedAt   *time.Time     `json:"unsubscribed_at,omitempty"`
}

type NewsletterIssue struct {
	ID             string     `json:"id"`
	SpaceID        string     `json:"space_id"`
	Subject        string     `json:"subject"`
	BodyHTML       string     `json:"body_html"`
	BodyText       string     `json:"body_text"`
	SourceEntryID  string     `json:"source_entry_id,omitempty"`
	CreatedBy      string     `json:"created_by"`
	RecipientCount int        `json:"recipient_count"`
	SentAt         *time.Time `json:"sent_at,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

type CreateCommentInput struct {
	AuthorName  string `json:"author_name"`
	AuthorEmail string `json:"author_email"`
	Body        string `json:"body"`
	ParentID    string `json:"parent_id"`
}

type CreateSubscriberInput struct {
	Email string         `json:"email"`
	Name  string         `json:"name"`
	Meta  map[string]any `json:"metadata"`
}

type SendNewsletterInput struct {
	Subject       string `json:"subject"`
	BodyHTML      string `json:"body_html"`
	BodyText      string `json:"body_text"`
	SourceEntryID string `json:"source_entry_id"`
}

func NewService(db *sql.DB, contentService *content.Service, mailService *mail.Service) *Service {
	return &Service{db: db, content: contentService, mail: mailService}
}

func (s *Service) ListComments(ctx context.Context, spaceSlug, collectionName, entrySlug string, includePending bool) ([]Comment, error) {
	entry, err := s.content.GetPublishedEntryBySlug(ctx, spaceSlug, collectionName, entrySlug, "")
	if err != nil {
		return nil, err
	}

	query := `
SELECT id, space_id, entry_id, COALESCE(parent_id, ''), author_name, author_email, body, status, approved_at, created_at, updated_at
FROM comments
WHERE entry_id = $1
`
	args := []any{entry.ID}
	if !includePending {
		query += ` AND status = 'approved'`
	}
	query += ` ORDER BY created_at ASC;`

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list comments: %w", err)
	}
	defer rows.Close()

	comments := []Comment{}
	for rows.Next() {
		comment, err := scanComment(rows)
		if err != nil {
			return nil, err
		}
		comments = append(comments, comment)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate comments: %w", err)
	}
	return nestComments(comments), nil
}

func (s *Service) CreateComment(ctx context.Context, spaceSlug, collectionName, entrySlug string, input CreateCommentInput) (Comment, error) {
	entry, err := s.content.GetPublishedEntryBySlug(ctx, spaceSlug, collectionName, entrySlug, "")
	if err != nil {
		return Comment{}, err
	}

	authorName := strings.TrimSpace(input.AuthorName)
	authorEmail := strings.ToLower(strings.TrimSpace(input.AuthorEmail))
	body := strings.TrimSpace(input.Body)
	if authorName == "" || !strings.Contains(authorEmail, "@") || body == "" {
		return Comment{}, fmt.Errorf("%w: valid author name, email, and body are required", ErrInvalid)
	}

	now := time.Now().UTC()
	commentID, err := randomID("cmt")
	if err != nil {
		return Comment{}, err
	}
	comment := Comment{
		ID:          commentID,
		SpaceID:     entry.SpaceID,
		EntryID:     entry.ID,
		ParentID:    strings.TrimSpace(input.ParentID),
		AuthorName:  authorName,
		AuthorEmail: authorEmail,
		Body:        body,
		Status:      "pending",
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	_, err = s.db.ExecContext(ctx, `
INSERT INTO comments (id, space_id, entry_id, parent_id, author_name, author_email, body, status, approved_at, created_at, updated_at)
VALUES ($1, $2, $3, NULLIF($4, ''), $5, $6, $7, $8, NULL, $9, $9);
`, comment.ID, comment.SpaceID, comment.EntryID, comment.ParentID, comment.AuthorName, comment.AuthorEmail, comment.Body, comment.Status, now)
	if err != nil {
		return Comment{}, fmt.Errorf("insert comment: %w", err)
	}
	return comment, nil
}

func (s *Service) ModerateComment(ctx context.Context, spaceSlug, commentID, status string) (Comment, error) {
	status = strings.TrimSpace(strings.ToLower(status))
	if status != "approved" && status != "rejected" {
		return Comment{}, fmt.Errorf("%w: moderation status must be approved or rejected", ErrInvalid)
	}

	spaceID, err := s.lookupSpaceID(ctx, spaceSlug)
	if err != nil {
		return Comment{}, err
	}

	row := s.db.QueryRowContext(ctx, `
UPDATE comments
SET status = $3,
    approved_at = CASE WHEN $3 = 'approved' THEN NOW() ELSE NULL END,
    updated_at = NOW()
WHERE id = $1 AND space_id = $2
RETURNING id, space_id, entry_id, COALESCE(parent_id, ''), author_name, author_email, body, status, approved_at, created_at, updated_at;
`, commentID, spaceID, status)

	comment, err := scanComment(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Comment{}, ErrNotFound
		}
		return Comment{}, err
	}
	return comment, nil
}

func (s *Service) ListSubscribers(ctx context.Context, spaceSlug string) ([]Subscriber, error) {
	spaceID, err := s.lookupSpaceID(ctx, spaceSlug)
	if err != nil {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx, `
SELECT id, space_id, email, name, status, unsubscribe_token, metadata, subscribed_at, unsubscribed_at
FROM subscribers
WHERE space_id = $1
ORDER BY subscribed_at DESC;
`, spaceID)
	if err != nil {
		return nil, fmt.Errorf("list subscribers: %w", err)
	}
	defer rows.Close()

	subscribers := []Subscriber{}
	for rows.Next() {
		subscriber, err := scanSubscriber(rows)
		if err != nil {
			return nil, err
		}
		subscribers = append(subscribers, subscriber)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate subscribers: %w", err)
	}
	return subscribers, nil
}

func (s *Service) Subscribe(ctx context.Context, spaceSlug string, input CreateSubscriberInput) (Subscriber, error) {
	spaceID, err := s.lookupSpaceID(ctx, spaceSlug)
	if err != nil {
		return Subscriber{}, err
	}
	email := strings.ToLower(strings.TrimSpace(input.Email))
	name := strings.TrimSpace(input.Name)
	if email == "" || !strings.Contains(email, "@") {
		return Subscriber{}, fmt.Errorf("%w: valid email is required", ErrInvalid)
	}

	now := time.Now().UTC()
	token, err := randomToken()
	if err != nil {
		return Subscriber{}, err
	}
	metadataJSON, err := json.Marshal(input.Meta)
	if err != nil {
		return Subscriber{}, fmt.Errorf("marshal subscriber metadata: %w", err)
	}

	row := s.db.QueryRowContext(ctx, `
INSERT INTO subscribers (id, space_id, email, name, status, unsubscribe_token, metadata, subscribed_at, unsubscribed_at, created_at, updated_at)
VALUES ($1, $2, $3, $4, 'active', $5, $6, $7, NULL, $7, $7)
ON CONFLICT (space_id, email) DO UPDATE
SET name = EXCLUDED.name,
    status = 'active',
    unsubscribe_token = EXCLUDED.unsubscribe_token,
    metadata = EXCLUDED.metadata,
    unsubscribed_at = NULL,
    updated_at = EXCLUDED.updated_at
RETURNING id, space_id, email, name, status, unsubscribe_token, metadata, subscribed_at, unsubscribed_at;
`, seedLikeID("sub", spaceSlug+":"+email), spaceID, email, name, token, metadataJSON, now)

	subscriber, err := scanSubscriber(row)
	if err != nil {
		return Subscriber{}, fmt.Errorf("upsert subscriber: %w", err)
	}

	if s.mail != nil {
		_ = s.mail.Send(ctx, mail.Message{
			ToEmail:  subscriber.Email,
			ToName:   subscriber.Name,
			Subject:  "Welcome to the newsletter",
			TextBody: fmt.Sprintf("Hi %s,\n\nYou are subscribed.\n\nTo unsubscribe later, visit /api/v1/public/spaces/%s/newsletter/unsubscribe?token=%s\n", firstNonEmpty(subscriber.Name, "there"), spaceSlug, subscriber.UnsubscribeToken),
		})
	}

	return subscriber, nil
}

func (s *Service) Unsubscribe(ctx context.Context, token string) error {
	token = strings.TrimSpace(token)
	if token == "" {
		return fmt.Errorf("%w: unsubscribe token is required", ErrInvalid)
	}
	result, err := s.db.ExecContext(ctx, `
UPDATE subscribers
SET status = 'unsubscribed', unsubscribed_at = NOW(), updated_at = NOW()
WHERE unsubscribe_token = $1;
`, token)
	if err != nil {
		return fmt.Errorf("unsubscribe subscriber: %w", err)
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Service) SendNewsletter(ctx context.Context, userID, spaceSlug string, input SendNewsletterInput) (NewsletterIssue, error) {
	spaceID, err := s.lookupSpaceID(ctx, spaceSlug)
	if err != nil {
		return NewsletterIssue{}, err
	}
	subject := strings.TrimSpace(input.Subject)
	bodyHTML := strings.TrimSpace(input.BodyHTML)
	bodyText := strings.TrimSpace(input.BodyText)
	if subject == "" || bodyHTML == "" {
		return NewsletterIssue{}, fmt.Errorf("%w: subject and html body are required", ErrInvalid)
	}

	rows, err := s.db.QueryContext(ctx, `
SELECT id, space_id, email, name, status, unsubscribe_token, metadata, subscribed_at, unsubscribed_at
FROM subscribers
WHERE space_id = $1 AND status = 'active'
ORDER BY subscribed_at ASC;
`, spaceID)
	if err != nil {
		return NewsletterIssue{}, fmt.Errorf("list active subscribers: %w", err)
	}
	defer rows.Close()

	subscribers := []Subscriber{}
	for rows.Next() {
		subscriber, err := scanSubscriber(rows)
		if err != nil {
			return NewsletterIssue{}, err
		}
		subscribers = append(subscribers, subscriber)
	}
	if err := rows.Err(); err != nil {
		return NewsletterIssue{}, fmt.Errorf("iterate active subscribers: %w", err)
	}

	now := time.Now().UTC()
	issue := NewsletterIssue{
		ID:             mustID("nws"),
		SpaceID:        spaceID,
		Subject:        subject,
		BodyHTML:       bodyHTML,
		BodyText:       bodyText,
		SourceEntryID:  strings.TrimSpace(input.SourceEntryID),
		CreatedBy:      userID,
		RecipientCount: len(subscribers),
		SentAt:         &now,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	if bodyText == "" {
		bodyText = stripHTML(bodyHTML)
		issue.BodyText = bodyText
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return NewsletterIssue{}, fmt.Errorf("begin newsletter transaction: %w", err)
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `
INSERT INTO newsletter_issues (id, space_id, subject, body_html, body_text, source_entry_id, created_by, recipient_count, sent_at, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, NULLIF($6, ''), $7, $8, $9, $10, $10);
`, issue.ID, issue.SpaceID, issue.Subject, issue.BodyHTML, issue.BodyText, issue.SourceEntryID, issue.CreatedBy, issue.RecipientCount, issue.SentAt, issue.CreatedAt)
	if err != nil {
		return NewsletterIssue{}, fmt.Errorf("insert newsletter issue: %w", err)
	}

	for _, subscriber := range subscribers {
		status := "sent"
		var sendErr error
		if s.mail != nil {
			unsubscribeURL := fmt.Sprintf("/api/v1/public/spaces/%s/newsletter/unsubscribe?token=%s", spaceSlug, subscriber.UnsubscribeToken)
			sendErr = s.mail.Send(ctx, mail.Message{
				ToEmail:  subscriber.Email,
				ToName:   subscriber.Name,
				Subject:  issue.Subject,
				HTMLBody: issue.BodyHTML + fmt.Sprintf(`<p><a href="%s">Unsubscribe</a></p>`, unsubscribeURL),
				TextBody: issue.BodyText + "\n\nUnsubscribe: " + unsubscribeURL,
			})
			if sendErr != nil {
				status = "failed"
			}
		}

		_, err = tx.ExecContext(ctx, `
INSERT INTO newsletter_deliveries (id, issue_id, subscriber_id, email, status, error, sent_at)
VALUES ($1, $2, $3, $4, $5, NULLIF($6, ''), $7);
`, mustID("nwd"), issue.ID, subscriber.ID, subscriber.Email, status, errorText(sendErr), now)
		if err != nil {
			return NewsletterIssue{}, fmt.Errorf("insert newsletter delivery: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return NewsletterIssue{}, fmt.Errorf("commit newsletter transaction: %w", err)
	}
	return issue, nil
}

func (s *Service) ListIssues(ctx context.Context, spaceSlug string) ([]NewsletterIssue, error) {
	spaceID, err := s.lookupSpaceID(ctx, spaceSlug)
	if err != nil {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx, `
SELECT id, space_id, subject, body_html, body_text, COALESCE(source_entry_id, ''), created_by, recipient_count, sent_at, created_at, updated_at
FROM newsletter_issues
WHERE space_id = $1
ORDER BY created_at DESC;
`, spaceID)
	if err != nil {
		return nil, fmt.Errorf("list issues: %w", err)
	}
	defer rows.Close()

	issues := []NewsletterIssue{}
	for rows.Next() {
		var issue NewsletterIssue
		if err := rows.Scan(&issue.ID, &issue.SpaceID, &issue.Subject, &issue.BodyHTML, &issue.BodyText, &issue.SourceEntryID, &issue.CreatedBy, &issue.RecipientCount, &issue.SentAt, &issue.CreatedAt, &issue.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan newsletter issue: %w", err)
		}
		issues = append(issues, issue)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate issues: %w", err)
	}
	return issues, nil
}

func (s *Service) lookupSpaceID(ctx context.Context, slug string) (string, error) {
	var spaceID string
	if err := s.db.QueryRowContext(ctx, `SELECT id FROM spaces WHERE slug = $1;`, slug).Scan(&spaceID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", ErrNotFound
		}
		return "", fmt.Errorf("lookup space: %w", err)
	}
	return spaceID, nil
}

func scanComment(row interface{ Scan(dest ...any) error }) (Comment, error) {
	var comment Comment
	var parentID string
	err := row.Scan(&comment.ID, &comment.SpaceID, &comment.EntryID, &parentID, &comment.AuthorName, &comment.AuthorEmail, &comment.Body, &comment.Status, &comment.ApprovedAt, &comment.CreatedAt, &comment.UpdatedAt)
	if err != nil {
		return Comment{}, err
	}
	comment.ParentID = parentID
	return comment, nil
}

func scanSubscriber(row interface{ Scan(dest ...any) error }) (Subscriber, error) {
	var subscriber Subscriber
	var metadataJSON []byte
	if err := row.Scan(&subscriber.ID, &subscriber.SpaceID, &subscriber.Email, &subscriber.Name, &subscriber.Status, &subscriber.UnsubscribeToken, &metadataJSON, &subscriber.SubscribedAt, &subscriber.UnsubscribedAt); err != nil {
		return Subscriber{}, err
	}
	if err := json.Unmarshal(metadataJSON, &subscriber.Metadata); err != nil {
		return Subscriber{}, fmt.Errorf("decode subscriber metadata: %w", err)
	}
	if subscriber.Metadata == nil {
		subscriber.Metadata = map[string]any{}
	}
	return subscriber, nil
}

func nestComments(flat []Comment) []Comment {
	byParent := map[string][]Comment{}
	for _, comment := range flat {
		comment.Replies = nil
		parentID := strings.TrimSpace(comment.ParentID)
		byParent[parentID] = append(byParent[parentID], comment)
	}

	var attach func(parentID string) []Comment
	attach = func(parentID string) []Comment {
		children := append([]Comment(nil), byParent[parentID]...)
		sort.SliceStable(children, func(i, j int) bool {
			return children[i].CreatedAt.Before(children[j].CreatedAt)
		})
		for i := range children {
			children[i].Replies = attach(children[i].ID)
		}
		return children
	}

	return attach("")
}

func stripHTML(value string) string {
	replacer := strings.NewReplacer("<br>", "\n", "<br/>", "\n", "</p>", "\n\n", "<p>", "")
	out := replacer.Replace(value)
	out = strings.NewReplacer("<", " <", ">", "> ").Replace(out)
	fields := strings.Fields(out)
	return strings.TrimSpace(strings.Join(fields, " "))
}

func errorText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}

func randomID(prefix string) (string, error) {
	buf := make([]byte, 12)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate %s id: %w", prefix, err)
	}
	return fmt.Sprintf("%s_%s", prefix, hex.EncodeToString(buf)), nil
}

func randomToken() (string, error) {
	buf := make([]byte, 24)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func mustID(prefix string) string {
	id, err := randomID(prefix)
	if err != nil {
		panic(err)
	}
	return id
}

func seedLikeID(prefix, key string) string {
	sum := hex.EncodeToString([]byte(key))
	if len(sum) > 24 {
		sum = sum[:24]
	}
	return prefix + "_" + sum
}
