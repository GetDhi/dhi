package communications

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"regexp"
	"sort"
	"strings"
	"time"

	"dhi/internal/automation"
	"dhi/internal/content"
	"dhi/internal/mail"
	"dhi/internal/schema"
)

var ErrNotFound = errors.New("not found")
var ErrInvalid = errors.New("invalid communications input")
var ErrForbidden = errors.New("forbidden")
var ErrRateLimited = errors.New("rate limited")

var linkPattern = regexp.MustCompile(`https?://[^\s]+|www\.[^\s]+`)
var htmlTagPattern = regexp.MustCompile(`(?s)<!--.*?-->|</?[A-Za-z](?:[^>"']|"[^"]*"|'[^']*')*>`)
var htmlHiddenPattern = regexp.MustCompile(`(?is)<script\b[^>]*>.*?</script\s*>|<style\b[^>]*>.*?</style\s*>|<template\b[^>]*>.*?</template\s*>`)

type Service struct {
	db      *sql.DB
	auto    *automation.Service
	content *content.Service
	mail    *mail.Service
}

type Comment struct {
	ID           string     `json:"id"`
	SpaceID      string     `json:"space_id"`
	EntryID      string     `json:"entry_id"`
	ParentID     string     `json:"parent_id,omitempty"`
	AuthorUserID string     `json:"author_user_id,omitempty"`
	AuthorName   string     `json:"author_name"`
	AuthorEmail  string     `json:"author_email"`
	Body         string     `json:"body"`
	Status       string     `json:"status"`
	ApprovedAt   *time.Time `json:"approved_at,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
	Replies      []Comment  `json:"replies,omitempty"`
}

type ModerationComment struct {
	Comment
	ParentAuthorName string              `json:"parent_author_name,omitempty"`
	ParentBody       string              `json:"parent_body,omitempty"`
	Collection       string              `json:"collection"`
	CollectionLabel  string              `json:"collection_label"`
	EntrySlug        string              `json:"entry_slug"`
	EntryTitle       string              `json:"entry_title"`
	Replies          []ModerationComment `json:"replies,omitempty"`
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
	ID             string                    `json:"id"`
	SpaceID        string                    `json:"space_id"`
	Subject        string                    `json:"subject"`
	BodyHTML       string                    `json:"body_html"`
	BodyText       string                    `json:"body_text"`
	SourceEntryID  string                    `json:"source_entry_id,omitempty"`
	CreatedBy      string                    `json:"created_by"`
	RecipientCount int                       `json:"recipient_count"`
	ScheduledAt    *time.Time                `json:"scheduled_at,omitempty"`
	SentAt         *time.Time                `json:"sent_at,omitempty"`
	CreatedAt      time.Time                 `json:"created_at"`
	UpdatedAt      time.Time                 `json:"updated_at"`
	Delivery       NewsletterDeliverySummary `json:"delivery"`
}

type NewsletterDeliverySummary struct {
	Total   int `json:"total"`
	Sent    int `json:"sent"`
	Failed  int `json:"failed"`
	Pending int `json:"pending"`
}

type NewsletterDelivery struct {
	ID     string     `json:"id"`
	Email  string     `json:"email"`
	Status string     `json:"status"`
	Error  string     `json:"error,omitempty"`
	SentAt *time.Time `json:"sent_at,omitempty"`
}

type CreateCommentInput struct {
	AuthorName  string `json:"author_name"`
	AuthorEmail string `json:"author_email"`
	Body        string `json:"body"`
	ParentID    string `json:"parent_id"`
}

type PublicCommentAuthor struct {
	UserID string
	Email  string
	Name   string
}

type PublicCommentRequest struct {
	IP        string
	UserAgent string
}

type PublicCommentResult struct {
	Comment Comment
	Policy  schema.CommentPolicy
}

type PublicCommentPresentation struct {
	Policy             schema.CommentPolicy
	CommentsOpen       bool
	FormEnabled        bool
	ClosedReason       string
	RequireLogin       bool
	EmailRequired      bool
	AnonymousAllowed   bool
	RequiresModeration bool
}

type publicCommentTarget struct {
	Entry        content.Entry
	Space        schema.Space
	Collection   schema.Collection
	Policy       schema.CommentPolicy
	Presentation PublicCommentPresentation
}

type CreateSubscriberInput struct {
	Email string         `json:"email"`
	Name  string         `json:"name"`
	Meta  map[string]any `json:"metadata"`
}

type ImportSubscribersInput struct {
	CSV         string `json:"csv"`
	SendWelcome bool   `json:"send_welcome"`
}

type ImportSubscribersResult struct {
	TotalRows     int                     `json:"total_rows"`
	Imported      int                     `json:"imported"`
	Updated       int                     `json:"updated"`
	Reactivated   int                     `json:"reactivated"`
	Skipped       int                     `json:"skipped"`
	WelcomeFailed int                     `json:"welcome_failed"`
	Errors        []ImportSubscriberError `json:"errors,omitempty"`
}

type ImportSubscriberError struct {
	Row   int    `json:"row"`
	Email string `json:"email,omitempty"`
	Error string `json:"error"`
}

type SendNewsletterInput struct {
	Subject       string `json:"subject"`
	BodyHTML      string `json:"body_html"`
	BodyText      string `json:"body_text"`
	SourceEntryID string `json:"source_entry_id"`
	ScheduledAt   string `json:"scheduled_at"`
}

func NewService(db *sql.DB, automationService *automation.Service, contentService *content.Service, mailService *mail.Service) *Service {
	return &Service{db: db, auto: automationService, content: contentService, mail: mailService}
}

func (s *Service) ListComments(ctx context.Context, spaceSlug, collectionName, entrySlug string, includePending bool) ([]Comment, error) {
	entry, err := s.content.GetPublishedEntryBySlug(ctx, spaceSlug, collectionName, entrySlug, "")
	if err != nil {
		return nil, err
	}

	query := `
SELECT id, space_id, entry_id, COALESCE(parent_id, ''), COALESCE(author_user_id, ''), author_name, author_email, body, status, approved_at, created_at, updated_at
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

func (s *Service) PublicListComments(ctx context.Context, spaceSlug, collectionName, entrySlug string) ([]Comment, PublicCommentPresentation, error) {
	target, err := s.loadPublicCommentTarget(ctx, spaceSlug, collectionName, entrySlug)
	if err != nil {
		return nil, PublicCommentPresentation{}, err
	}
	if !target.Policy.Enabled {
		return []Comment{}, target.Presentation, nil
	}
	rows, err := s.db.QueryContext(ctx, `
SELECT id, space_id, entry_id, COALESCE(parent_id, ''), COALESCE(author_user_id, ''), author_name, author_email, body, status, approved_at, created_at, updated_at
FROM comments
WHERE entry_id = $1 AND status = 'approved'
ORDER BY created_at ASC;
`, target.Entry.ID)
	if err != nil {
		return nil, PublicCommentPresentation{}, fmt.Errorf("list public comments: %w", err)
	}
	defer rows.Close()
	comments := []Comment{}
	for rows.Next() {
		comment, err := scanComment(rows)
		if err != nil {
			return nil, PublicCommentPresentation{}, err
		}
		comments = append(comments, comment)
	}
	if err := rows.Err(); err != nil {
		return nil, PublicCommentPresentation{}, fmt.Errorf("iterate public comments: %w", err)
	}
	return nestComments(comments), target.Presentation, nil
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
INSERT INTO comments (id, space_id, entry_id, parent_id, author_name, author_email, body, status, approved_at, author_ip_hash, user_agent, created_at, updated_at)
VALUES ($1, $2, $3, NULLIF($4, ''), $5, $6, $7, $8, NULL, '', '', $9, $9);
`, comment.ID, comment.SpaceID, comment.EntryID, comment.ParentID, comment.AuthorName, comment.AuthorEmail, comment.Body, comment.Status, now)
	if err != nil {
		return Comment{}, fmt.Errorf("insert comment: %w", err)
	}
	return comment, nil
}

func (s *Service) CreatePublicComment(ctx context.Context, spaceSlug, collectionName, entrySlug string, input CreateCommentInput, author PublicCommentAuthor, request PublicCommentRequest) (PublicCommentResult, error) {
	target, err := s.loadPublicCommentTarget(ctx, spaceSlug, collectionName, entrySlug)
	if err != nil {
		return PublicCommentResult{}, err
	}
	if !target.Policy.Enabled {
		return PublicCommentResult{}, fmt.Errorf("%w: comments are disabled for this content", ErrForbidden)
	}
	if !target.Presentation.CommentsOpen {
		return PublicCommentResult{}, fmt.Errorf("%w: comments are closed for this entry", ErrForbidden)
	}
	if target.Policy.RequireLogin && strings.TrimSpace(author.UserID) == "" {
		return PublicCommentResult{}, fmt.Errorf("%w: login is required to comment", ErrForbidden)
	}

	resolvedName := strings.TrimSpace(input.AuthorName)
	resolvedEmail := strings.ToLower(strings.TrimSpace(input.AuthorEmail))
	if strings.TrimSpace(author.UserID) != "" {
		resolvedName = strings.TrimSpace(firstNonEmpty(author.Name, resolvedName))
		resolvedEmail = strings.ToLower(strings.TrimSpace(firstNonEmpty(author.Email, resolvedEmail)))
	}
	if !target.Policy.AnonymousAllowed && resolvedName == "" {
		return PublicCommentResult{}, fmt.Errorf("%w: author name is required", ErrInvalid)
	}
	if target.Policy.EmailRequired && !strings.Contains(resolvedEmail, "@") {
		return PublicCommentResult{}, fmt.Errorf("%w: a valid email is required", ErrInvalid)
	}
	if resolvedName == "" {
		resolvedName = "Anonymous"
	}
	if resolvedEmail != "" && !strings.Contains(resolvedEmail, "@") {
		return PublicCommentResult{}, fmt.Errorf("%w: a valid email is required", ErrInvalid)
	}

	body := strings.TrimSpace(input.Body)
	if body == "" {
		return PublicCommentResult{}, fmt.Errorf("%w: comment body is required", ErrInvalid)
	}
	if target.Policy.MaxLinks >= 0 && countLinks(body) > target.Policy.MaxLinks {
		return PublicCommentResult{}, fmt.Errorf("%w: comment contains too many links", ErrInvalid)
	}
	if target.Policy.SpamCheckEnabled {
		if err := s.checkCommentSpam(ctx, target.Entry.ID, body, author, request); err != nil {
			return PublicCommentResult{}, err
		}
	}
	if err := s.enforceCommentRateLimit(ctx, target.Entry.ID, target.Policy, author, request); err != nil {
		return PublicCommentResult{}, err
	}

	parentID := strings.TrimSpace(input.ParentID)
	if !target.Policy.RepliesEnabled && parentID != "" {
		return PublicCommentResult{}, fmt.Errorf("%w: replies are disabled for this collection", ErrForbidden)
	}
	if parentID != "" {
		depth, err := s.validateCommentParent(ctx, target.Entry.ID, parentID)
		if err != nil {
			return PublicCommentResult{}, err
		}
		if depth >= target.Policy.MaxNestingDepth {
			return PublicCommentResult{}, fmt.Errorf("%w: maximum reply depth reached", ErrInvalid)
		}
	}

	now := time.Now().UTC()
	commentID, err := randomID("cmt")
	if err != nil {
		return PublicCommentResult{}, err
	}
	status := "pending"
	var approvedAt *time.Time
	if target.Policy.ModerationMode == "auto_approve" {
		status = "approved"
		approvedAt = &now
	}
	comment := Comment{
		ID:           commentID,
		SpaceID:      target.Entry.SpaceID,
		EntryID:      target.Entry.ID,
		ParentID:     parentID,
		AuthorUserID: strings.TrimSpace(author.UserID),
		AuthorName:   resolvedName,
		AuthorEmail:  resolvedEmail,
		Body:         body,
		Status:       status,
		ApprovedAt:   approvedAt,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	_, err = s.db.ExecContext(ctx, `
INSERT INTO comments (id, space_id, entry_id, parent_id, author_user_id, author_name, author_email, body, status, approved_at, author_ip_hash, user_agent, created_at, updated_at)
VALUES ($1, $2, $3, NULLIF($4, ''), NULLIF($5, ''), $6, $7, $8, $9, $10, $11, $12, $13, $13);
`, comment.ID, comment.SpaceID, comment.EntryID, comment.ParentID, comment.AuthorUserID, comment.AuthorName, comment.AuthorEmail, comment.Body, comment.Status, comment.ApprovedAt, hashCommentIP(request.IP), truncate(strings.TrimSpace(request.UserAgent), 255), now)
	if err != nil {
		return PublicCommentResult{}, fmt.Errorf("insert comment: %w", err)
	}
	if target.Policy.NotificationEmailEnabled {
		_ = s.sendCommentNotification(ctx, target.Space, target.Collection, target.Entry, comment)
	}
	return PublicCommentResult{Comment: comment, Policy: target.Policy}, nil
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
RETURNING id, space_id, entry_id, COALESCE(parent_id, ''), COALESCE(author_user_id, ''), author_name, author_email, body, status, approved_at, created_at, updated_at;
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
	space, err := s.contentSpace(ctx, spaceSlug)
	if err != nil {
		return Subscriber{}, err
	}
	if space.Site.Publication["newsletter_enabled"] == false {
		return Subscriber{}, fmt.Errorf("%w: newsletter signup is disabled", ErrForbidden)
	}

	return s.upsertSubscriber(ctx, subscriberUpsertInput{
		SpaceID:     spaceID,
		SpaceSlug:   spaceSlug,
		Email:       input.Email,
		Name:        input.Name,
		Metadata:    input.Meta,
		Status:      "active",
		SendWelcome: true,
	})
}

func (s *Service) ImportSubscribers(ctx context.Context, spaceSlug string, input ImportSubscribersInput) (ImportSubscribersResult, error) {
	spaceID, err := s.lookupSpaceID(ctx, spaceSlug)
	if err != nil {
		return ImportSubscribersResult{}, err
	}

	rows, err := parseSubscriberImportCSV(input.CSV)
	if err != nil {
		return ImportSubscribersResult{}, err
	}

	result := ImportSubscribersResult{TotalRows: len(rows)}
	seen := map[string]int{}

	for _, row := range rows {
		email := strings.ToLower(strings.TrimSpace(row.Email))
		if email == "" {
			result.Skipped++
			result.Errors = append(result.Errors, ImportSubscriberError{
				Row:   row.Row,
				Error: "email is required",
			})
			continue
		}
		if duplicateRow, ok := seen[email]; ok {
			result.Skipped++
			result.Errors = append(result.Errors, ImportSubscriberError{
				Row:   row.Row,
				Email: email,
				Error: fmt.Sprintf("duplicate email in import file (already seen on row %d)", duplicateRow),
			})
			continue
		}
		seen[email] = row.Row

		existing, existingStatus, err := s.lookupSubscriberState(ctx, spaceID, email)
		if err != nil {
			result.Skipped++
			result.Errors = append(result.Errors, ImportSubscriberError{
				Row:   row.Row,
				Email: email,
				Error: err.Error(),
			})
			continue
		}

		subscriber, err := s.upsertSubscriber(ctx, subscriberUpsertInput{
			SpaceID:   spaceID,
			SpaceSlug: spaceSlug,
			Email:     email,
			Name:      row.Name,
			Status:    row.Status,
		})
		if err != nil {
			result.Skipped++
			result.Errors = append(result.Errors, ImportSubscriberError{
				Row:   row.Row,
				Email: email,
				Error: err.Error(),
			})
			continue
		}

		if input.SendWelcome && subscriber.Status == "active" {
			if err := s.sendSubscriberWelcome(ctx, spaceID, spaceSlug, subscriber); err != nil {
				result.WelcomeFailed++
				result.Errors = append(result.Errors, ImportSubscriberError{
					Row: row.Row, Email: email,
					Error: "Subscriber saved; welcome email could not be sent.",
				})
			}
		}

		switch {
		case !existing:
			result.Imported++
		case existingStatus == "unsubscribed" && row.Status == "active":
			result.Reactivated++
		default:
			result.Updated++
		}
	}

	return result, nil
}

type subscriberUpsertInput struct {
	SpaceID     string
	SpaceSlug   string
	Email       string
	Name        string
	Metadata    map[string]any
	Status      string
	SendWelcome bool
}

func (s *Service) upsertSubscriber(ctx context.Context, input subscriberUpsertInput) (Subscriber, error) {
	email := strings.ToLower(strings.TrimSpace(input.Email))
	name := strings.TrimSpace(input.Name)
	status := normalizeImportedSubscriberStatus(input.Status)
	if email == "" || !strings.Contains(email, "@") {
		return Subscriber{}, fmt.Errorf("%w: valid email is required", ErrInvalid)
	}
	if status == "" {
		status = "active"
	}

	now := time.Now().UTC()
	subscriberID, err := randomID("sub")
	if err != nil {
		return Subscriber{}, err
	}
	token, err := randomToken()
	if err != nil {
		return Subscriber{}, err
	}
	metadataJSON, err := json.Marshal(input.Metadata)
	if err != nil {
		return Subscriber{}, fmt.Errorf("marshal subscriber metadata: %w", err)
	}

	row := s.db.QueryRowContext(ctx, `
INSERT INTO subscribers (id, space_id, email, name, status, unsubscribe_token, metadata, subscribed_at, unsubscribed_at, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8,
	CASE WHEN $5 = 'unsubscribed' THEN $8::timestamptz ELSE NULL END,
	$8, $8)
ON CONFLICT (space_id, email) DO UPDATE
SET name = EXCLUDED.name,
    status = EXCLUDED.status,
    metadata = CASE WHEN EXCLUDED.metadata = 'null'::jsonb THEN subscribers.metadata ELSE EXCLUDED.metadata END,
    unsubscribed_at = CASE
      WHEN EXCLUDED.status = 'unsubscribed' THEN COALESCE(subscribers.unsubscribed_at, EXCLUDED.subscribed_at)
      ELSE NULL
    END,
    updated_at = EXCLUDED.updated_at
RETURNING id, space_id, email, name, status, unsubscribe_token, metadata, subscribed_at, unsubscribed_at;
`, subscriberID, input.SpaceID, email, name, status, token, metadataJSON, now)

	subscriber, err := scanSubscriber(row)
	if err != nil {
		return Subscriber{}, fmt.Errorf("upsert subscriber: %w", err)
	}

	if input.SendWelcome && subscriber.Status == "active" {
		_ = s.sendSubscriberWelcome(ctx, input.SpaceID, input.SpaceSlug, subscriber)
	}
	return subscriber, nil
}

func (s *Service) sendSubscriberWelcome(ctx context.Context, spaceID, spaceSlug string, subscriber Subscriber) error {
	if s.mail == nil {
		return fmt.Errorf("mail service is unavailable")
	}
	emailSettings := s.loadSpaceEmailSettings(ctx, spaceID)
	return s.mail.Send(ctx, mail.Message{
		ToEmail:   subscriber.Email,
		ToName:    subscriber.Name,
		Subject:   "Welcome to the newsletter",
		TextBody:  composeTextBody(fmt.Sprintf("Hi %s,\n\nYou are subscribed.\n\nTo unsubscribe later, visit /api/v1/public/spaces/%s/newsletter/unsubscribe?token=%s\n", firstNonEmpty(subscriber.Name, "there"), spaceSlug, subscriber.UnsubscribeToken), emailSettings.FooterText),
		HTMLBody:  composeHTMLBody("", emailSettings.FooterHTML),
		FromName:  emailSettings.FromName,
		FromEmail: emailSettings.FromEmail,
		ReplyTo:   emailSettings.ReplyToEmail,
	})
}

func (s *Service) Unsubscribe(ctx context.Context, token string) (Subscriber, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return Subscriber{}, fmt.Errorf("%w: unsubscribe token is required", ErrInvalid)
	}
	row := s.db.QueryRowContext(ctx, `
UPDATE subscribers
SET status = 'unsubscribed', unsubscribed_at = NOW(), updated_at = NOW()
WHERE unsubscribe_token = $1
RETURNING id, space_id, email, name, status, unsubscribe_token, metadata, subscribed_at, unsubscribed_at;
`, token)
	subscriber, err := scanSubscriber(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Subscriber{}, ErrNotFound
		}
		return Subscriber{}, fmt.Errorf("unsubscribe subscriber: %w", err)
	}
	return subscriber, nil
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

	now := time.Now().UTC()
	scheduledAt, err := parseScheduledAt(input.ScheduledAt)
	if err != nil {
		return NewsletterIssue{}, err
	}
	if scheduledAt != nil && !scheduledAt.After(now) {
		return NewsletterIssue{}, fmt.Errorf("%w: scheduled send must be in the future", ErrInvalid)
	}
	issue := NewsletterIssue{
		ID:             mustID("nws"),
		SpaceID:        spaceID,
		Subject:        subject,
		BodyHTML:       bodyHTML,
		BodyText:       bodyText,
		SourceEntryID:  strings.TrimSpace(input.SourceEntryID),
		CreatedBy:      userID,
		RecipientCount: 0,
		ScheduledAt:    scheduledAt,
		SentAt:         nil,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	if bodyText == "" {
		bodyText = stripHTML(bodyHTML)
		issue.BodyText = bodyText
	}
	if issue.SourceEntryID != "" {
		var exists bool
		if err := s.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM entries WHERE id = $1 AND space_id = $2);`, issue.SourceEntryID, spaceID).Scan(&exists); err != nil {
			return NewsletterIssue{}, fmt.Errorf("validate newsletter source: %w", err)
		}
		if !exists {
			return NewsletterIssue{}, fmt.Errorf("%w: source entry does not belong to this space", ErrInvalid)
		}
	}

	_, err = s.db.ExecContext(ctx, `
INSERT INTO newsletter_issues (id, space_id, subject, body_html, body_text, source_entry_id, created_by, recipient_count, scheduled_at, sent_at, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, NULLIF($6, ''), $7, $8, $9, $10, $11, $11);
`, issue.ID, issue.SpaceID, issue.Subject, issue.BodyHTML, issue.BodyText, issue.SourceEntryID, issue.CreatedBy, issue.RecipientCount, issue.ScheduledAt, issue.SentAt, issue.CreatedAt)
	if err != nil {
		return NewsletterIssue{}, fmt.Errorf("insert newsletter issue: %w", err)
	}

	if scheduledAt == nil {
		if err := s.dispatchNewsletterIssue(ctx, spaceSlug, issue.ID); err != nil {
			return NewsletterIssue{}, err
		}
		issue, err = s.getIssue(ctx, spaceID, issue.ID)
		if err != nil {
			return NewsletterIssue{}, err
		}
		return issue, nil
	}

	return issue, nil
}

func (s *Service) ListIssues(ctx context.Context, spaceSlug string) ([]NewsletterIssue, error) {
	spaceID, err := s.lookupSpaceID(ctx, spaceSlug)
	if err != nil {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx, `
SELECT i.id, i.space_id, i.subject, i.body_html, i.body_text, COALESCE(i.source_entry_id, ''), i.created_by, i.recipient_count, i.scheduled_at, i.sent_at, i.created_at, i.updated_at,
       COALESCE(d.total, 0),
       COALESCE(d.sent, 0),
       COALESCE(d.failed, 0)
FROM newsletter_issues i
LEFT JOIN (
  SELECT issue_id,
         COUNT(*) AS total,
         SUM(CASE WHEN status = 'sent' THEN 1 ELSE 0 END) AS sent,
         SUM(CASE WHEN status = 'failed' THEN 1 ELSE 0 END) AS failed
  FROM newsletter_deliveries
  GROUP BY issue_id
) d ON d.issue_id = i.id
WHERE i.space_id = $1
ORDER BY COALESCE(i.sent_at, i.scheduled_at, i.created_at) DESC, i.created_at DESC;
`, spaceID)
	if err != nil {
		return nil, fmt.Errorf("list issues: %w", err)
	}
	defer rows.Close()

	issues := []NewsletterIssue{}
	for rows.Next() {
		var issue NewsletterIssue
		if err := rows.Scan(
			&issue.ID,
			&issue.SpaceID,
			&issue.Subject,
			&issue.BodyHTML,
			&issue.BodyText,
			&issue.SourceEntryID,
			&issue.CreatedBy,
			&issue.RecipientCount,
			&issue.ScheduledAt,
			&issue.SentAt,
			&issue.CreatedAt,
			&issue.UpdatedAt,
			&issue.Delivery.Total,
			&issue.Delivery.Sent,
			&issue.Delivery.Failed,
		); err != nil {
			return nil, fmt.Errorf("scan newsletter issue: %w", err)
		}
		if issue.SentAt == nil && issue.ScheduledAt != nil {
			issue.Delivery.Pending = issue.RecipientCount
		}
		issues = append(issues, issue)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate issues: %w", err)
	}
	return issues, nil
}

func (s *Service) ListIssueDeliveries(ctx context.Context, spaceSlug, issueID string) ([]NewsletterDelivery, error) {
	spaceID, err := s.lookupSpaceID(ctx, spaceSlug)
	if err != nil {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx, `
SELECT d.id, d.email, d.status, COALESCE(d.error, ''), d.sent_at
FROM newsletter_deliveries d
JOIN newsletter_issues i ON i.id = d.issue_id
WHERE i.space_id = $1 AND i.id = $2
ORDER BY d.sent_at DESC, d.email ASC;
`, spaceID, issueID)
	if err != nil {
		return nil, fmt.Errorf("list issue deliveries: %w", err)
	}
	defer rows.Close()

	deliveries := []NewsletterDelivery{}
	for rows.Next() {
		var delivery NewsletterDelivery
		if err := rows.Scan(&delivery.ID, &delivery.Email, &delivery.Status, &delivery.Error, &delivery.SentAt); err != nil {
			return nil, fmt.Errorf("scan issue delivery: %w", err)
		}
		deliveries = append(deliveries, delivery)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate issue deliveries: %w", err)
	}
	return deliveries, nil
}

func (s *Service) GetIssue(ctx context.Context, spaceSlug, issueID string) (NewsletterIssue, error) {
	spaceID, err := s.lookupSpaceID(ctx, spaceSlug)
	if err != nil {
		return NewsletterIssue{}, err
	}
	return s.getIssue(ctx, spaceID, issueID)
}

func (s *Service) RunDueScheduledIssues(ctx context.Context) (int, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT id, space_id
FROM newsletter_issues
WHERE sent_at IS NULL AND scheduled_at IS NOT NULL AND scheduled_at <= NOW()
ORDER BY scheduled_at ASC;
`)
	if err != nil {
		return 0, fmt.Errorf("list due scheduled newsletters: %w", err)
	}
	defer rows.Close()

	type dueIssue struct {
		ID      string
		SpaceID string
	}
	var due []dueIssue
	for rows.Next() {
		var issue dueIssue
		if err := rows.Scan(&issue.ID, &issue.SpaceID); err != nil {
			return 0, fmt.Errorf("scan due scheduled newsletter: %w", err)
		}
		due = append(due, issue)
	}
	if err := rows.Err(); err != nil {
		return 0, fmt.Errorf("iterate due scheduled newsletters: %w", err)
	}

	count := 0
	for _, issue := range due {
		spaceSlug, err := s.lookupSpaceSlug(ctx, issue.SpaceID)
		if err != nil {
			return count, err
		}
		if err := s.dispatchNewsletterIssue(ctx, spaceSlug, issue.ID); err != nil {
			return count, err
		}
		count++
	}
	return count, nil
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
	var authorUserID string
	err := row.Scan(&comment.ID, &comment.SpaceID, &comment.EntryID, &parentID, &authorUserID, &comment.AuthorName, &comment.AuthorEmail, &comment.Body, &comment.Status, &comment.ApprovedAt, &comment.CreatedAt, &comment.UpdatedAt)
	if err != nil {
		return Comment{}, err
	}
	comment.ParentID = parentID
	comment.AuthorUserID = strings.TrimSpace(authorUserID)
	return comment, nil
}

func (s *Service) loadPublicCommentTarget(ctx context.Context, spaceSlug, collectionName, entrySlug string) (publicCommentTarget, error) {
	space, err := s.contentSpace(ctx, spaceSlug)
	if err != nil {
		return publicCommentTarget{}, err
	}
	collection, err := s.loadCollectionByName(ctx, space.ID, collectionName)
	if err != nil {
		return publicCommentTarget{}, err
	}
	policy := schema.EffectiveCommentPolicy(space.Site.Comments, collection.Settings.Comments)
	entry, err := s.loadPublicCommentEntry(ctx, space, collection, entrySlug, policy.PublishedOnly)
	if err != nil {
		return publicCommentTarget{}, err
	}
	policy, forceClosed := applyEntryCommentMode(policy, entry.CommentMode)
	presentation := PublicCommentPresentation{
		Policy:             policy,
		CommentsOpen:       policy.Enabled && !forceClosed && !commentsClosed(entry, policy),
		FormEnabled:        policy.Enabled && !forceClosed && !commentsClosed(entry, policy),
		RequireLogin:       policy.RequireLogin,
		EmailRequired:      policy.EmailRequired,
		AnonymousAllowed:   policy.AnonymousAllowed,
		RequiresModeration: policy.ModerationMode != "auto_approve",
	}
	if !policy.Enabled {
		presentation.FormEnabled = false
		presentation.ClosedReason = "Comments are disabled for this collection."
	} else if forceClosed {
		presentation.FormEnabled = false
		presentation.ClosedReason = "Comments are closed for this entry."
	} else if commentsClosed(entry, policy) {
		presentation.FormEnabled = false
		presentation.ClosedReason = "Comments are closed for this entry."
	}
	return publicCommentTarget{
		Entry:        entry,
		Space:        space,
		Collection:   collection,
		Policy:       policy,
		Presentation: presentation,
	}, nil
}

func (s *Service) loadCollectionByName(ctx context.Context, spaceID, collectionName string) (schema.Collection, error) {
	row := s.db.QueryRowContext(ctx, `
SELECT id, space_id, name, label, schema, settings, created_at, updated_at
FROM collections
WHERE space_id = $1 AND name = $2;
`, spaceID, collectionName)
	return schemaScanCollection(row)
}

func (s *Service) loadPublicCommentEntry(ctx context.Context, space schema.Space, collection schema.Collection, entrySlug string, publishedOnly bool) (content.Entry, error) {
	config := space.Site.Localization
	locale := strings.TrimSpace(strings.ToLower(config.DefaultLocale))
	if locale == "" {
		locale = "en"
	}

	query := `
SELECT id, space_id, collection_id, translation_key, data, status, locale, COALESCE(slug, ''), created_by, updated_by, published_at, created_at, updated_at, current_version, scheduled_at, COALESCE(comment_mode, 'inherit')
FROM entries
WHERE space_id = $1 AND collection_id = $2 AND slug = $3 AND locale = $4`
	if publishedOnly {
		query = strings.Replace(query, "FROM entries", "FROM published_entries", 1)
		query += ` AND status = 'published'`
	}
	query += `
ORDER BY
  CASE WHEN status = 'published' THEN 0 ELSE 1 END,
  updated_at DESC,
  created_at DESC
LIMIT 1;`

	row := s.db.QueryRowContext(ctx, query, space.ID, collection.ID, entrySlug, locale)
	entry, err := scanContentEntry(row, collection.Name)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return content.Entry{}, ErrNotFound
		}
		return content.Entry{}, fmt.Errorf("load public comment entry: %w", err)
	}
	return entry, nil
}

func scanContentEntry(row interface{ Scan(dest ...any) error }, collectionName string) (content.Entry, error) {
	var entry content.Entry
	var dataJSON []byte
	err := row.Scan(
		&entry.ID,
		&entry.SpaceID,
		&entry.CollectionID,
		&entry.TranslationKey,
		&dataJSON,
		&entry.Status,
		&entry.Locale,
		&entry.Slug,
		&entry.CreatedBy,
		&entry.UpdatedBy,
		&entry.PublishedAt,
		&entry.CreatedAt,
		&entry.UpdatedAt,
		&entry.CurrentVersion,
		&entry.ScheduledAt,
		&entry.CommentMode,
	)
	if err != nil {
		return content.Entry{}, err
	}
	if len(dataJSON) > 0 {
		if err := json.Unmarshal(dataJSON, &entry.Data); err != nil {
			return content.Entry{}, err
		}
	}
	if entry.Data == nil {
		entry.Data = map[string]any{}
	}
	entry.Collection = collectionName
	if entry.CommentMode == "" {
		entry.CommentMode = "inherit"
	}
	return entry, nil
}

func applyEntryCommentMode(policy schema.CommentPolicy, mode string) (schema.CommentPolicy, bool) {
	switch strings.TrimSpace(strings.ToLower(mode)) {
	case "", "inherit":
		return policy, false
	case "disabled":
		policy.Enabled = false
		return policy, false
	case "open":
		policy.Enabled = true
		return policy, false
	case "closed":
		policy.Enabled = true
		return policy, true
	default:
		return policy, false
	}
}

func commentsClosed(entry content.Entry, policy schema.CommentPolicy) bool {
	if policy.CloseAfterDays <= 0 {
		return false
	}
	if entry.PublishedAt == nil {
		return false
	}
	return time.Since(*entry.PublishedAt) > time.Duration(policy.CloseAfterDays)*24*time.Hour
}

func (s *Service) contentSpace(ctx context.Context, spaceSlug string) (schema.Space, error) {
	row := s.db.QueryRowContext(ctx, `
SELECT id, organization_id, name, slug, description, '' AS role, site_settings, created_at, updated_at
FROM spaces
WHERE slug = $1;
`, spaceSlug)
	return schemaScanSpace(row)
}

func (s *Service) loadCollection(ctx context.Context, collectionID string) (schema.Collection, error) {
	row := s.db.QueryRowContext(ctx, `
SELECT id, space_id, name, label, schema, settings, created_at, updated_at
FROM collections
WHERE id = $1;
`, collectionID)
	return schemaScanCollection(row)
}

func schemaScanSpace(row interface{ Scan(dest ...any) error }) (schema.Space, error) {
	var space schema.Space
	var siteJSON []byte
	if err := row.Scan(&space.ID, &space.OrganizationID, &space.Name, &space.Slug, &space.Description, &space.Role, &siteJSON, &space.CreatedAt, &space.UpdatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return schema.Space{}, ErrNotFound
		}
		return schema.Space{}, err
	}
	if len(siteJSON) == 0 {
		space.Site = schema.DefaultSiteSettings(space.Name)
		return space, nil
	}
	if err := json.Unmarshal(siteJSON, &space.Site); err != nil {
		return schema.Space{}, err
	}
	validated, err := schema.ValidateSiteSettings(space.Site, schema.DefaultSiteSettings(space.Name))
	if err != nil {
		return schema.Space{}, err
	}
	space.Site = validated
	return space, nil
}

func schemaScanCollection(row interface{ Scan(dest ...any) error }) (schema.Collection, error) {
	var collection schema.Collection
	var schemaJSON []byte
	var settingsJSON []byte
	if err := row.Scan(&collection.ID, &collection.SpaceID, &collection.Name, &collection.Label, &schemaJSON, &settingsJSON, &collection.CreatedAt, &collection.UpdatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return schema.Collection{}, ErrNotFound
		}
		return schema.Collection{}, err
	}
	if err := json.Unmarshal(schemaJSON, &collection.Schema); err != nil {
		return schema.Collection{}, err
	}
	if len(settingsJSON) == 0 {
		collection.Settings = schema.DefaultCollectionSettings()
		return collection, nil
	}
	if err := json.Unmarshal(settingsJSON, &collection.Settings); err != nil {
		return schema.Collection{}, err
	}
	validated, err := schema.ValidateCollectionSettings(collection.Settings)
	if err != nil {
		return schema.Collection{}, err
	}
	collection.Settings = validated
	return collection, nil
}

func (s *Service) validateCommentParent(ctx context.Context, entryID, parentID string) (int, error) {
	depth := 1
	current := parentID
	for current != "" {
		var nextParent string
		var status string
		err := s.db.QueryRowContext(ctx, `
SELECT COALESCE(parent_id, ''), status
FROM comments
WHERE id = $1 AND entry_id = $2;
`, current, entryID).Scan(&nextParent, &status)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return 0, fmt.Errorf("%w: reply target does not exist", ErrInvalid)
			}
			return 0, err
		}
		if strings.TrimSpace(strings.ToLower(status)) != "approved" {
			return 0, fmt.Errorf("%w: replies are only allowed on approved comments", ErrForbidden)
		}
		current = strings.TrimSpace(nextParent)
		if current != "" {
			depth++
		}
	}
	return depth, nil
}

func (s *Service) enforceCommentRateLimit(ctx context.Context, entryID string, policy schema.CommentPolicy, author PublicCommentAuthor, request PublicCommentRequest) error {
	window, limit := commentRateLimitProfile(policy.RateLimit)
	if limit <= 0 {
		return nil
	}
	count, err := s.recentCommentCount(ctx, entryID, author, request, window)
	if err != nil {
		return err
	}
	if count >= limit {
		return fmt.Errorf("%w: comment rate limit exceeded", ErrRateLimited)
	}
	return nil
}

func commentRateLimitProfile(mode string) (time.Duration, int) {
	switch strings.TrimSpace(strings.ToLower(mode)) {
	case "relaxed":
		return 10 * time.Minute, 5
	case "strict":
		return 10 * time.Minute, 1
	default:
		return 10 * time.Minute, 3
	}
}

func (s *Service) recentCommentCount(ctx context.Context, entryID string, author PublicCommentAuthor, request PublicCommentRequest, window time.Duration) (int, error) {
	identityField, identityValue := commentIdentity(author, request)
	if identityField == "" || identityValue == "" {
		return 0, nil
	}
	query := fmt.Sprintf(`
SELECT COUNT(*)
FROM comments
WHERE entry_id = $1 AND %s = $2 AND created_at >= $3;
`, identityField)
	var count int
	if err := s.db.QueryRowContext(ctx, query, entryID, identityValue, time.Now().UTC().Add(-window)).Scan(&count); err != nil {
		return 0, fmt.Errorf("count recent comments: %w", err)
	}
	return count, nil
}

func (s *Service) checkCommentSpam(ctx context.Context, entryID, body string, author PublicCommentAuthor, request PublicCommentRequest) error {
	identityField, identityValue := commentIdentity(author, request)
	if identityField == "" || identityValue == "" {
		return nil
	}
	query := fmt.Sprintf(`
SELECT COUNT(*)
FROM comments
WHERE entry_id = $1 AND %s = $2 AND body = $3 AND created_at >= $4;
`, identityField)
	var count int
	if err := s.db.QueryRowContext(ctx, query, entryID, identityValue, strings.TrimSpace(body), time.Now().UTC().Add(-24*time.Hour)).Scan(&count); err != nil {
		return fmt.Errorf("check duplicate comments: %w", err)
	}
	if count > 0 {
		return fmt.Errorf("%w: duplicate comment detected", ErrInvalid)
	}
	return nil
}

func commentIdentity(author PublicCommentAuthor, request PublicCommentRequest) (string, string) {
	if userID := strings.TrimSpace(author.UserID); userID != "" {
		return "author_user_id", userID
	}
	if email := strings.ToLower(strings.TrimSpace(author.Email)); email != "" {
		return "author_email", email
	}
	if ipHash := hashCommentIP(request.IP); ipHash != "" {
		return "author_ip_hash", ipHash
	}
	return "", ""
}

func hashCommentIP(ip string) string {
	ip = strings.TrimSpace(ip)
	if ip == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(ip))
	return hex.EncodeToString(sum[:])
}

func countLinks(body string) int {
	return len(linkPattern.FindAllString(strings.ToLower(body), -1))
}

func (s *Service) sendCommentNotification(ctx context.Context, space schema.Space, collection schema.Collection, entry content.Entry, comment Comment) error {
	if s.mail == nil {
		return nil
	}
	email := strings.TrimSpace(space.Site.Email.ReplyToEmail)
	if email == "" {
		email = strings.TrimSpace(space.Site.Email.FromEmail)
	}
	if email == "" {
		return nil
	}
	title := extractEntryTitle(entry.Slug, mustJSON(entry.Data))
	subject := fmt.Sprintf("[%s] New comment on %s", firstNonEmpty(space.Site.SiteName, space.Name), title)
	return s.mail.Send(ctx, mail.Message{
		ToEmail:   email,
		Subject:   subject,
		TextBody:  fmt.Sprintf("A new comment was submitted in %s.\n\nCollection: %s\nEntry: %s\nAuthor: %s\nEmail: %s\nStatus: %s\n\n%s", firstNonEmpty(space.Site.SiteName, space.Name), collection.Label, title, comment.AuthorName, firstNonEmpty(comment.AuthorEmail, "(none)"), comment.Status, comment.Body),
		FromName:  firstNonEmpty(space.Site.Email.FromName, space.Site.SiteName, space.Name),
		FromEmail: space.Site.Email.FromEmail,
		ReplyTo:   space.Site.Email.ReplyToEmail,
	})
}

func mustJSON(data map[string]any) []byte {
	encoded, _ := json.Marshal(data)
	return encoded
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func truncate(value string, limit int) string {
	if limit <= 0 || len(value) <= limit {
		return value
	}
	return value[:limit]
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
	byID := make(map[string]Comment, len(flat))
	for _, comment := range flat {
		comment.Replies = nil
		byID[comment.ID] = comment
	}

	byParent := map[string][]Comment{}
	for _, comment := range byID {
		parentID := strings.TrimSpace(comment.ParentID)
		if parentID != "" {
			if parentID == comment.ID {
				parentID = ""
			} else if _, ok := byID[parentID]; !ok {
				parentID = ""
			}
		}
		byParent[parentID] = append(byParent[parentID], comment)
	}

	attached := map[string]bool{}
	var attach func(parentID string, stack map[string]bool) []Comment
	attach = func(parentID string, stack map[string]bool) []Comment {
		children := append([]Comment(nil), byParent[parentID]...)
		sort.SliceStable(children, func(i, j int) bool {
			return children[i].CreatedAt.Before(children[j].CreatedAt)
		})
		out := make([]Comment, 0, len(children))
		for _, child := range children {
			if attached[child.ID] || stack[child.ID] {
				continue
			}
			nextStack := make(map[string]bool, len(stack)+1)
			for key, value := range stack {
				nextStack[key] = value
			}
			nextStack[child.ID] = true
			child.Replies = attach(child.ID, nextStack)
			attached[child.ID] = true
			out = append(out, child)
		}
		return out
	}

	roots := attach("", map[string]bool{})
	if len(attached) == len(byID) {
		return roots
	}

	fallback := make([]Comment, 0, len(byID)-len(attached))
	for _, comment := range byID {
		if attached[comment.ID] {
			continue
		}
		comment.ParentID = ""
		comment.Replies = attach(comment.ID, map[string]bool{comment.ID: true})
		attached[comment.ID] = true
		fallback = append(fallback, comment)
	}
	sort.SliceStable(fallback, func(i, j int) bool {
		return fallback[i].CreatedAt.Before(fallback[j].CreatedAt)
	})
	return append(roots, fallback...)
}

func nestModerationComments(flat []ModerationComment) []ModerationComment {
	byID := make(map[string]ModerationComment, len(flat))
	for _, comment := range flat {
		comment.Replies = nil
		byID[comment.ID] = comment
	}

	byParent := map[string][]ModerationComment{}
	for _, comment := range byID {
		parentID := strings.TrimSpace(comment.ParentID)
		if parentID != "" {
			if parentID == comment.ID {
				parentID = ""
			} else if _, ok := byID[parentID]; !ok {
				parentID = ""
			}
		}
		byParent[parentID] = append(byParent[parentID], comment)
	}

	attached := map[string]bool{}
	var attach func(parentID string, stack map[string]bool) []ModerationComment
	attach = func(parentID string, stack map[string]bool) []ModerationComment {
		children := append([]ModerationComment(nil), byParent[parentID]...)
		sort.SliceStable(children, func(i, j int) bool {
			if children[i].CreatedAt.Equal(children[j].CreatedAt) {
				return children[i].ID > children[j].ID
			}
			return children[i].CreatedAt.After(children[j].CreatedAt)
		})
		out := make([]ModerationComment, 0, len(children))
		for _, child := range children {
			if attached[child.ID] || stack[child.ID] {
				continue
			}
			nextStack := make(map[string]bool, len(stack)+1)
			for key, value := range stack {
				nextStack[key] = value
			}
			nextStack[child.ID] = true
			child.Replies = attach(child.ID, nextStack)
			attached[child.ID] = true
			out = append(out, child)
		}
		return out
	}

	roots := attach("", map[string]bool{})
	if len(attached) == len(byID) {
		return roots
	}

	fallback := make([]ModerationComment, 0, len(byID)-len(attached))
	for _, comment := range byID {
		if attached[comment.ID] {
			continue
		}
		comment.ParentID = ""
		comment.Replies = attach(comment.ID, map[string]bool{comment.ID: true})
		attached[comment.ID] = true
		fallback = append(fallback, comment)
	}
	sort.SliceStable(fallback, func(i, j int) bool {
		if fallback[i].CreatedAt.Equal(fallback[j].CreatedAt) {
			return fallback[i].ID > fallback[j].ID
		}
		return fallback[i].CreatedAt.After(fallback[j].CreatedAt)
	})
	return append(roots, fallback...)
}

func extractEntryTitle(slug string, dataJSON []byte) string {
	var data map[string]any
	if len(dataJSON) > 0 && json.Unmarshal(dataJSON, &data) == nil {
		for _, key := range []string{"title", "name", "headline"} {
			if value, ok := data[key].(string); ok && strings.TrimSpace(value) != "" {
				return strings.TrimSpace(value)
			}
		}
	}
	if strings.TrimSpace(slug) != "" {
		return slug
	}
	return "Untitled entry"
}

type importedSubscriberRow struct {
	Row    int
	Email  string
	Name   string
	Status string
}

func parseSubscriberImportCSV(raw string) ([]importedSubscriberRow, error) {
	reader := csv.NewReader(strings.NewReader(strings.TrimPrefix(strings.TrimSpace(raw), "\uFEFF")))
	reader.FieldsPerRecord = -1
	reader.TrimLeadingSpace = true

	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("%w: invalid CSV", ErrInvalid)
	}
	if len(records) == 0 {
		return nil, fmt.Errorf("%w: CSV file is empty", ErrInvalid)
	}

	header := map[string]int{}
	for i, column := range records[0] {
		header[normalizeCSVHeader(column)] = i
	}
	emailIdx, ok := header["email"]
	if !ok {
		return nil, fmt.Errorf("%w: CSV must include an email column", ErrInvalid)
	}
	nameIdx, hasName := header["name"]
	statusIdx, hasStatus := header["status"]

	rows := make([]importedSubscriberRow, 0, len(records)-1)
	for i := 1; i < len(records); i++ {
		record := records[i]
		if rowIsBlank(record) {
			continue
		}
		email := csvValue(record, emailIdx)
		name := ""
		if hasName {
			name = csvValue(record, nameIdx)
		}
		status := "active"
		if hasStatus {
			status = normalizeImportedSubscriberStatus(csvValue(record, statusIdx))
			if status == "" {
				return nil, fmt.Errorf("%w: row %d has unsupported status %q", ErrInvalid, i+1, csvValue(record, statusIdx))
			}
		}
		rows = append(rows, importedSubscriberRow{
			Row:    i + 1,
			Email:  email,
			Name:   name,
			Status: status,
		})
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("%w: CSV must include at least one subscriber row", ErrInvalid)
	}
	return rows, nil
}

func normalizeCSVHeader(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	value = strings.ReplaceAll(value, " ", "_")
	value = strings.ReplaceAll(value, "-", "_")
	return value
}

func csvValue(record []string, index int) string {
	if index < 0 || index >= len(record) {
		return ""
	}
	return strings.TrimSpace(record[index])
}

func rowIsBlank(record []string) bool {
	for _, value := range record {
		if strings.TrimSpace(value) != "" {
			return false
		}
	}
	return true
}

func parseScheduledAt(value string) (*time.Time, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, nil
	}
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid scheduled send timestamp", ErrInvalid)
	}
	parsed = parsed.UTC()
	return &parsed, nil
}

func normalizeImportedSubscriberStatus(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "", "active", "subscribed":
		return "active"
	case "unsubscribed", "inactive":
		return "unsubscribed"
	default:
		return ""
	}
}

func (s *Service) lookupSubscriberState(ctx context.Context, spaceID, email string) (bool, string, error) {
	var status string
	err := s.db.QueryRowContext(ctx, `
SELECT status
FROM subscribers
WHERE space_id = $1 AND email = $2;
`, spaceID, email).Scan(&status)
	if err == nil {
		return true, status, nil
	}
	if errors.Is(err, sql.ErrNoRows) {
		return false, "", nil
	}
	return false, "", fmt.Errorf("lookup subscriber: %w", err)
}

func (s *Service) lookupSpaceSlug(ctx context.Context, id string) (string, error) {
	var slug string
	if err := s.db.QueryRowContext(ctx, `SELECT slug FROM spaces WHERE id = $1;`, id).Scan(&slug); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", ErrNotFound
		}
		return "", fmt.Errorf("lookup space slug: %w", err)
	}
	return slug, nil
}

func (s *Service) loadSpaceEmailSettings(ctx context.Context, spaceID string) schema.SiteEmail {
	settings, _ := loadSpaceEmailSettings(ctx, s.db, spaceID)
	return settings
}

type newsletterQuerier interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func loadSpaceEmailSettings(ctx context.Context, db newsletterQuerier, spaceID string) (schema.SiteEmail, error) {
	var raw []byte
	if err := db.QueryRowContext(ctx, `SELECT site_settings FROM spaces WHERE id = $1;`, spaceID).Scan(&raw); err != nil {
		return schema.SiteEmail{}, fmt.Errorf("load newsletter email settings: %w", err)
	}
	var settings schema.SiteSettings
	if err := json.Unmarshal(raw, &settings); err != nil {
		return schema.SiteEmail{}, fmt.Errorf("decode newsletter email settings: %w", err)
	}
	return settings.Email, nil
}

func composeTextBody(body, footer string) string {
	body = strings.TrimSpace(body)
	footer = strings.TrimSpace(footer)
	if footer == "" {
		return body
	}
	if body == "" {
		return footer
	}
	return body + "\n\n" + footer
}

func composeHTMLBody(body, footer string) string {
	body = strings.TrimSpace(body)
	footer = strings.TrimSpace(footer)
	if footer == "" {
		return body
	}
	if body == "" {
		return footer
	}
	return body + footer
}

func (s *Service) getIssue(ctx context.Context, spaceID, issueID string) (NewsletterIssue, error) {
	row := s.db.QueryRowContext(ctx, `
SELECT i.id, i.space_id, i.subject, i.body_html, i.body_text, COALESCE(i.source_entry_id, ''), i.created_by, i.recipient_count, i.scheduled_at, i.sent_at, i.created_at, i.updated_at,
       COALESCE(d.total, 0),
       COALESCE(d.sent, 0),
       COALESCE(d.failed, 0)
FROM newsletter_issues i
LEFT JOIN (
  SELECT issue_id,
         COUNT(*) AS total,
         SUM(CASE WHEN status = 'sent' THEN 1 ELSE 0 END) AS sent,
         SUM(CASE WHEN status = 'failed' THEN 1 ELSE 0 END) AS failed
  FROM newsletter_deliveries
  GROUP BY issue_id
) d ON d.issue_id = i.id
WHERE i.space_id = $1 AND i.id = $2;
`, spaceID, issueID)
	var issue NewsletterIssue
	if err := row.Scan(
		&issue.ID,
		&issue.SpaceID,
		&issue.Subject,
		&issue.BodyHTML,
		&issue.BodyText,
		&issue.SourceEntryID,
		&issue.CreatedBy,
		&issue.RecipientCount,
		&issue.ScheduledAt,
		&issue.SentAt,
		&issue.CreatedAt,
		&issue.UpdatedAt,
		&issue.Delivery.Total,
		&issue.Delivery.Sent,
		&issue.Delivery.Failed,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return NewsletterIssue{}, ErrNotFound
		}
		return NewsletterIssue{}, fmt.Errorf("scan newsletter issue: %w", err)
	}
	if issue.SentAt == nil && issue.ScheduledAt != nil {
		issue.Delivery.Pending = issue.RecipientCount
	}
	return issue, nil
}

func listActiveSubscribers(ctx context.Context, db newsletterQuerier, spaceID string) ([]Subscriber, error) {
	rows, err := db.QueryContext(ctx, `
SELECT id, space_id, email, name, status, unsubscribe_token, metadata, subscribed_at, unsubscribed_at
FROM subscribers
WHERE space_id = $1 AND status = 'active'
ORDER BY subscribed_at ASC;
`, spaceID)
	if err != nil {
		return nil, fmt.Errorf("list active subscribers: %w", err)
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
		return nil, fmt.Errorf("iterate active subscribers: %w", err)
	}
	return subscribers, nil
}

func (s *Service) dispatchNewsletterIssue(ctx context.Context, spaceSlug, issueID string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin newsletter dispatch transaction: %w", err)
	}
	defer tx.Rollback()

	var issue NewsletterIssue
	if err := tx.QueryRowContext(ctx, `
SELECT id, space_id, subject, body_html, body_text, COALESCE(source_entry_id, ''), created_by, recipient_count, scheduled_at, sent_at, created_at, updated_at
FROM newsletter_issues
WHERE id = $1
FOR UPDATE;
`, issueID).Scan(
		&issue.ID,
		&issue.SpaceID,
		&issue.Subject,
		&issue.BodyHTML,
		&issue.BodyText,
		&issue.SourceEntryID,
		&issue.CreatedBy,
		&issue.RecipientCount,
		&issue.ScheduledAt,
		&issue.SentAt,
		&issue.CreatedAt,
		&issue.UpdatedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		return fmt.Errorf("load newsletter issue: %w", err)
	}
	if issue.SentAt != nil {
		return nil
	}

	subscribers, err := listActiveSubscribers(ctx, tx, issue.SpaceID)
	if err != nil {
		return err
	}

	emailSettings, err := loadSpaceEmailSettings(ctx, tx, issue.SpaceID)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	for _, subscriber := range subscribers {
		status := "failed"
		sendErr := fmt.Errorf("mail service is unavailable")
		if s.mail != nil {
			unsubscribeURL := fmt.Sprintf("/api/v1/public/spaces/%s/newsletter/unsubscribe?token=%s", spaceSlug, subscriber.UnsubscribeToken)
			sendErr = s.mail.Send(ctx, mail.Message{
				ToEmail:   subscriber.Email,
				ToName:    subscriber.Name,
				Subject:   issue.Subject,
				HTMLBody:  composeHTMLBody(issue.BodyHTML+fmt.Sprintf(`<p><a href="%s">Unsubscribe</a></p>`, unsubscribeURL), emailSettings.FooterHTML),
				TextBody:  composeTextBody(issue.BodyText+"\n\nUnsubscribe: "+unsubscribeURL, emailSettings.FooterText),
				FromName:  emailSettings.FromName,
				FromEmail: emailSettings.FromEmail,
				ReplyTo:   emailSettings.ReplyToEmail,
			})
			if sendErr == nil {
				status = "sent"
			}
		}

		if _, err := tx.ExecContext(ctx, `
INSERT INTO newsletter_deliveries (id, issue_id, subscriber_id, email, status, error, sent_at)
VALUES ($1, $2, $3, $4, $5, NULLIF($6, ''), $7);
`, mustID("nwd"), issue.ID, subscriber.ID, subscriber.Email, status, errorText(sendErr), now); err != nil {
			return fmt.Errorf("insert newsletter delivery: %w", err)
		}
	}

	if _, err := tx.ExecContext(ctx, `
UPDATE newsletter_issues
SET recipient_count = $2,
    sent_at = $3,
    updated_at = $3
WHERE id = $1;
`, issue.ID, len(subscribers), now); err != nil {
		return fmt.Errorf("finalize newsletter issue: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit newsletter dispatch transaction: %w", err)
	}
	if s.auto != nil {
		issue.RecipientCount = len(subscribers)
		issue.SentAt = &now
		issue.UpdatedAt = now
		s.auto.EmitEvent(context.Background(), automation.Event{
			Name:      "newsletter.sent",
			Timestamp: now,
			SpaceID:   issue.SpaceID,
			Data: automation.EventPayload("newsletter_issue", issue.ID, map[string]any{
				"issue": issue,
			}),
		})
	}
	return nil
}

func stripHTML(value string) string {
	out := htmlHiddenPattern.ReplaceAllString(value, " ")
	out = htmlTagPattern.ReplaceAllString(out, " ")
	return strings.Join(strings.Fields(html.UnescapeString(out)), " ")
}

func errorText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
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
