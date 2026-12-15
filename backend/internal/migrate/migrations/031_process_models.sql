CREATE TABLE process_models (
    document_id UUID NOT NULL REFERENCES knowledge_documents(id) ON DELETE CASCADE,
    document_version INTEGER NOT NULL CHECK (document_version > 0),
    revision INTEGER NOT NULL CHECK (revision > 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    processes JSONB NOT NULL CHECK (jsonb_typeof(processes) = 'array'),
    PRIMARY KEY (document_id, revision)
);
