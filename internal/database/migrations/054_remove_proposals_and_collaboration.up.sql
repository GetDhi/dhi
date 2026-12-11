DROP TABLE IF EXISTS entry_proposal_events;
DROP TABLE IF EXISTS entry_proposals;
DROP TABLE IF EXISTS document_collab_updates;
DROP TABLE IF EXISTS document_collab_checkpoints;
DROP TABLE IF EXISTS document_collaboration_sessions;
DROP TABLE IF EXISTS entry_leases;

UPDATE spaces SET site_settings = site_settings - 'collaboration' - 'proposals';
UPDATE collections SET settings = jsonb_set(settings, '{editor}', COALESCE(settings->'editor', '{}'::jsonb) - 'proposal_mode' - 'proposal_base_snapshot_retention_days' - 'locking_policy');
UPDATE roles SET capabilities = capabilities - 'create_proposals' - 'submit_proposals' - 'review_proposals' - 'merge_proposals' - 'reject_proposals' - 'override_locks';
