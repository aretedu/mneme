ALTER TABLE concierge_reports DROP CONSTRAINT concierge_reports_kind_check;
ALTER TABLE concierge_reports ADD CONSTRAINT concierge_reports_kind_check CHECK (kind IN ('ui_bug', 'edge_case', 'failed_task', 'feedback'));
ALTER TABLE concierge_classifications ADD COLUMN signals jsonb NOT NULL DEFAULT '{}';
CREATE INDEX concierge_pending_actions_conversation_idx ON concierge_pending_actions (conversation_id, created_at DESC);
