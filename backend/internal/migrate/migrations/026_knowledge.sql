CREATE TABLE knowledge_documents (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    company_id UUID NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
    title TEXT NOT NULL,
    fingerprint TEXT NOT NULL,
    encoder TEXT NOT NULL,
    chunk_count INT NOT NULL CHECK (chunk_count BETWEEN 1 AND 160),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (owner_id, company_id, fingerprint)
);

CREATE TABLE knowledge_chunks (
    document_id UUID NOT NULL REFERENCES knowledge_documents(id) ON DELETE CASCADE,
    seq INT NOT NULL,
    location TEXT NOT NULL,
    body TEXT NOT NULL,
    embedding REAL[],
    terms TSVECTOR GENERATED ALWAYS AS (to_tsvector('russian', body)) STORED,
    PRIMARY KEY (document_id, seq)
);
