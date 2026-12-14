ALTER TABLE knowledge_documents
    ADD COLUMN version INTEGER NOT NULL DEFAULT 1 CHECK (version > 0),
    ADD COLUMN indexed_at TIMESTAMPTZ;

UPDATE knowledge_documents SET indexed_at = created_at;
ALTER TABLE knowledge_documents ALTER COLUMN indexed_at SET DEFAULT now(),
    ALTER COLUMN indexed_at SET NOT NULL;
