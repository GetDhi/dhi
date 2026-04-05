ALTER TABLE newsletter_issues
ADD COLUMN scheduled_at TIMESTAMPTZ;

CREATE INDEX IF NOT EXISTS newsletter_issues_space_schedule_idx
ON newsletter_issues(space_id, scheduled_at DESC);
