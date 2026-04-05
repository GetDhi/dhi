DROP INDEX IF EXISTS newsletter_issues_space_schedule_idx;
ALTER TABLE newsletter_issues
DROP COLUMN IF EXISTS scheduled_at;
