ALTER TABLE entry_proposal_events
  ALTER COLUMN entry_id DROP NOT NULL;

ALTER TABLE entry_proposals
  ALTER COLUMN entry_id DROP NOT NULL,
  ADD COLUMN IF NOT EXISTS target_type TEXT NOT NULL DEFAULT 'existing_entry',
  ADD COLUMN IF NOT EXISTS proposed_status TEXT NOT NULL DEFAULT 'draft',
  ADD COLUMN IF NOT EXISTS proposed_locale TEXT NOT NULL DEFAULT '',
  ADD COLUMN IF NOT EXISTS proposed_scheduled_at TIMESTAMPTZ,
  ADD COLUMN IF NOT EXISTS proposed_comment_mode TEXT NOT NULL DEFAULT 'inherit';

DO $$
BEGIN
  ALTER TABLE entry_proposals
    ADD CONSTRAINT entry_proposals_target_type_check CHECK (target_type IN ('existing_entry', 'new_entry'));
EXCEPTION
  WHEN duplicate_object THEN NULL;
END $$;

UPDATE entry_proposals
SET target_type = CASE WHEN entry_id IS NULL THEN 'new_entry' ELSE 'existing_entry' END;
