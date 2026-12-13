DROP INDEX concierge_pending_actions_conversation_idx;
ALTER TABLE concierge_classifications DROP COLUMN signals;
DELETE FROM concierge_reports WHERE kind = 'feedback';
ALTER TABLE concierge_reports DROP CONSTRAINT concierge_reports_kind_check;
ALTER TABLE concierge_reports ADD CONSTRAINT concierge_reports_kind_check CHECK (kind IN ('ui_bug', 'edge_case', 'failed_task'));
