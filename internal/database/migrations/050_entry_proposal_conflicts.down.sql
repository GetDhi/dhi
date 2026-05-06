ALTER TABLE entry_proposals
  DROP CONSTRAINT IF EXISTS entry_proposals_review_state_check,
  DROP COLUMN IF EXISTS base_data_pruned_at,
  DROP COLUMN IF EXISTS conflicts,
  DROP COLUMN IF EXISTS review_state,
  DROP COLUMN IF EXISTS base_data;

