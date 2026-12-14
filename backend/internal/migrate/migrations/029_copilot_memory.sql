-- Only explicitly saved questions and retrieval filters. No generated facts or source excerpts.
CREATE TABLE copilot_memory (
    owner_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    company_id UUID NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
    document_id UUID REFERENCES knowledge_documents(id) ON DELETE CASCADE,
    diagnostic_id UUID REFERENCES diagnostics(id) ON DELETE CASCADE,
    topic JSONB NOT NULL CHECK (jsonb_typeof(topic) = 'object'),
    PRIMARY KEY (owner_id, company_id)
);
