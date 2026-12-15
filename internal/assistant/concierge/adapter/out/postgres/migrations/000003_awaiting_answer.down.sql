UPDATE concierge_conversations SET awaiting = '' WHERE awaiting = 'answer';
ALTER TABLE concierge_conversations DROP CONSTRAINT concierge_conversations_awaiting_check;
ALTER TABLE concierge_conversations ADD CONSTRAINT concierge_conversations_awaiting_check CHECK (awaiting IN ('', 'clarify'));
