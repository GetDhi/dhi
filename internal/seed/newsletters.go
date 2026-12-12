package seed

import (
	"context"
	"fmt"
	"time"
)

// SeedNewsletters adds newsletter examples to an existing demo without reseeding
// its users, content, settings, or subscribers.
func (s *Service) SeedNewsletters(ctx context.Context) error {
	var spaceID, userID, postEntryID string
	err := s.db.QueryRowContext(ctx, `
SELECT s.id, s.created_by, e.id
FROM spaces s
JOIN collections c ON c.space_id = s.id AND c.name = 'posts'
JOIN entries e ON e.collection_id = c.id AND e.slug = 'weeknight-pasta' AND e.locale = 'en'
WHERE s.slug = 'johns-kitchen';
`).Scan(&spaceID, &userID, &postEntryID)
	if err != nil {
		return fmt.Errorf("find newsletter demo prerequisites (run the demo seed first): %w", err)
	}
	return s.seedNewsletters(ctx, userID, spaceID, postEntryID, time.Now().UTC())
}

func (s *Service) seedNewsletters(ctx context.Context, userID, spaceID, postEntryID string, now time.Time) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin newsletter seed: %w", err)
	}
	defer tx.Rollback()

	type recipient struct {
		id    string
		email string
	}
	recipients := []recipient{{email: "mina.reader@example.com"}, {email: "sam.weeknight@example.com"}}
	for i := range recipients {
		if err := tx.QueryRowContext(ctx, `SELECT id FROM subscribers WHERE space_id = $1 AND email = $2;`, spaceID, recipients[i].email).Scan(&recipients[i].id); err != nil {
			return fmt.Errorf("find newsletter demo subscriber %s: %w", recipients[i].email, err)
		}
	}

	issues := []struct {
		key     string
		subject string
		html    string
		text    string
		daysAgo int
		failure bool
	}{
		{
			key: "weeknight-pasta", subject: "Dinner in 25 minutes: lemon pantry pasta", daysAgo: 14,
			html: `<h1>A weeknight dinner worth repeating</h1><p>A lemon, a handful of pantry staples, and 25 minutes are all you need for this week's pasta.</p><h2>Try it tonight</h2><ul><li>Salt the pasta water generously.</li><li>Save a mug of cooking water for the sauce.</li><li>Finish with lemon zest and a little olive oil.</li></ul><p>Happy cooking,<br>John</p>`,
			text: "A weeknight dinner worth repeating\n\nA lemon, a handful of pantry staples, and 25 minutes are all you need for this week's pasta.\n\nTry it tonight:\n- Salt the pasta water generously.\n- Save a mug of cooking water for the sauce.\n- Finish with lemon zest and a little olive oil.\n\nHappy cooking,\nJohn",
		},
		{
			key: "pantry-checklist", subject: "Five pantry staples for an easier week", daysAgo: 7, failure: true,
			html: `<h1>A small pantry reset</h1><p>Before the next grocery run, check your shelves for beans, rice, canned tomatoes, olive oil, and a favorite spice blend.</p><p>With those five basics, a quick soup, a rice bowl, or a pot of beans is always within reach.</p><p>What's your must-have pantry ingredient? Reply and let me know.</p><p>John</p>`,
			text: "A small pantry reset\n\nBefore the next grocery run, check your shelves for beans, rice, canned tomatoes, olive oil, and a favorite spice blend.\n\nWith those five basics, a quick soup, a rice bowl, or a pot of beans is always within reach.\n\nWhat's your must-have pantry ingredient? Reply and let me know.\n\nJohn",
		},
		{
			key: "sunday-kitchen-notes", subject: "Sunday kitchen notes: cook once, eat twice", daysAgo: 2,
			html: `<h1>Make tomorrow's dinner easier</h1><p>This Sunday, roast an extra tray of vegetables and cook a little more rice than you need.</p><h2>Two meals, one prep session</h2><p>Serve the vegetables warm with rice tonight. Tomorrow, tuck the leftovers into a flatbread with yogurt and fresh herbs.</p><p>See you next week,<br>John</p>`,
			text: "Make tomorrow's dinner easier\n\nThis Sunday, roast an extra tray of vegetables and cook a little more rice than you need.\n\nTwo meals, one prep session\n\nServe the vegetables warm with rice tonight. Tomorrow, tuck the leftovers into a flatbread with yogurt and fresh herbs.\n\nSee you next week,\nJohn",
		},
	}
	for _, issue := range issues {
		issueID := seedID("nws", spaceID+":"+issue.key)
		sentAt := now.UTC().Add(-time.Duration(issue.daysAgo) * 24 * time.Hour)
		createdAt := sentAt.Add(-30 * time.Minute)
		sourceEntryID := ""
		if issue.key == "weeknight-pasta" {
			sourceEntryID = postEntryID
		}
		_, err := tx.ExecContext(ctx, `
INSERT INTO newsletter_issues (id, space_id, subject, body_html, body_text, source_entry_id, created_by, recipient_count, scheduled_at, sent_at, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, NULLIF($6, ''), $7, $8, NULL, $9, $10, $9)
ON CONFLICT (id) DO UPDATE
SET subject = EXCLUDED.subject, body_html = EXCLUDED.body_html, body_text = EXCLUDED.body_text,
    source_entry_id = EXCLUDED.source_entry_id, recipient_count = EXCLUDED.recipient_count,
    scheduled_at = NULL, sent_at = EXCLUDED.sent_at, created_at = EXCLUDED.created_at,
    updated_at = EXCLUDED.updated_at;
`, issueID, spaceID, issue.subject, issue.html, issue.text, sourceEntryID, userID, len(recipients), sentAt, createdAt)
		if err != nil {
			return fmt.Errorf("upsert seed newsletter %s: %w", issue.key, err)
		}
		for i, recipient := range recipients {
			status, message := "sent", ""
			if issue.failure && i == 1 {
				status, message = "failed", "Demo delivery failure: recipient mailbox temporarily unavailable."
			}
			_, err := tx.ExecContext(ctx, `
INSERT INTO newsletter_deliveries (id, issue_id, subscriber_id, email, status, error, sent_at)
VALUES ($1, $2, $3, $4, $5, NULLIF($6, ''), $7)
ON CONFLICT (id) DO UPDATE
SET subscriber_id = EXCLUDED.subscriber_id, email = EXCLUDED.email, status = EXCLUDED.status,
    error = EXCLUDED.error, sent_at = EXCLUDED.sent_at;
`, seedID("nwd", issueID+":"+recipient.email), issueID, recipient.id, recipient.email, status, message, sentAt)
			if err != nil {
				return fmt.Errorf("upsert seed newsletter delivery %s: %w", issue.key, err)
			}
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit newsletter seed: %w", err)
	}
	return nil
}
