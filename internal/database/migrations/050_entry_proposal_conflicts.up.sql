ALTER TABLE entry_proposals
  ADD COLUMN IF NOT EXISTS base_data JSONB,
  ADD COLUMN IF NOT EXISTS review_state TEXT NOT NULL DEFAULT 'ready',
  ADD COLUMN IF NOT EXISTS conflicts JSONB NOT NULL DEFAULT '[]'::jsonb,
  ADD COLUMN IF NOT EXISTS base_data_pruned_at TIMESTAMPTZ,
  ADD CONSTRAINT entry_proposals_review_state_check CHECK (review_state IN ('ready', 'needs_rebase', 'has_conflicts'));

UPDATE entry_proposals p
SET base_data = COALESCE((
  SELECT ev.data
  FROM entry_versions ev
  WHERE ev.entry_id = p.entry_id
    AND ev.version = p.base_entry_version
  LIMIT 1
), p.data)
WHERE p.base_data IS NULL;

