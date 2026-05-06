DELETE FROM entry_proposal_events
WHERE entry_id IS NULL;

DELETE FROM entry_proposals
WHERE entry_id IS NULL;

ALTER TABLE entry_proposals
  DROP CONSTRAINT IF EXISTS entry_proposals_target_type_check,
  DROP COLUMN IF EXISTS target_type,
  DROP COLUMN IF EXISTS proposed_status,
  DROP COLUMN IF EXISTS proposed_locale,
  DROP COLUMN IF EXISTS proposed_scheduled_at,
  DROP COLUMN IF EXISTS proposed_comment_mode,
  ALTER COLUMN entry_id SET NOT NULL;

ALTER TABLE entry_proposal_events
  ALTER COLUMN entry_id SET NOT NULL;
