ALTER TABLE IF EXISTS entry_contribution_decisions
  DROP COLUMN IF EXISTS merge_json;

ALTER TABLE IF EXISTS entry_contribution_states
  DROP COLUMN IF EXISTS merge_json;
