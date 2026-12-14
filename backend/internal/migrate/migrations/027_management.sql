-- Keep only the most recent audit summary, on the same row as its private source.
ALTER TABLE knowledge_documents
    ADD COLUMN audit_items JSONB NOT NULL DEFAULT '[]'::jsonb CHECK (jsonb_typeof(audit_items) = 'array'),
    ADD COLUMN audited_at TIMESTAMPTZ;
