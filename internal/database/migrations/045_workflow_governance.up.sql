ALTER TABLE IF EXISTS entry_contribution_states
  ADD COLUMN IF NOT EXISTS merge_json JSONB;

ALTER TABLE IF EXISTS entry_contribution_decisions
  ADD COLUMN IF NOT EXISTS merge_json JSONB;
