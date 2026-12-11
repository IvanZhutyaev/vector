-- 002_diagnostics: AI diagnostics and conversation history

CREATE TABLE IF NOT EXISTS diagnostics (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    company_id UUID REFERENCES companies(id) ON DELETE RESTRICT,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    status VARCHAR(50) NOT NULL DEFAULT 'IN_PROGRESS',
    business_context JSONB NOT NULL DEFAULT '{}'::jsonb,
    result_data JSONB,
    task_draft JSONB,
    ai_source VARCHAR(50) NOT NULL DEFAULT 'demo',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completed_at TIMESTAMPTZ,
    CONSTRAINT diagnostics_status_check CHECK (status IN ('IN_PROGRESS', 'COMPLETED', 'CANCELLED', 'FAILED'))
);

CREATE INDEX IF NOT EXISTS idx_diagnostics_user_id ON diagnostics(user_id);
CREATE INDEX IF NOT EXISTS idx_diagnostics_company_id ON diagnostics(company_id);
CREATE INDEX IF NOT EXISTS idx_diagnostics_status ON diagnostics(status);

CREATE TABLE IF NOT EXISTS diagnostic_messages (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    diagnostic_id UUID NOT NULL REFERENCES diagnostics(id) ON DELETE CASCADE,
    sender_type VARCHAR(20) NOT NULL,
    content TEXT NOT NULL,
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT diagnostic_messages_sender_check CHECK (sender_type IN ('user', 'assistant', 'system'))
);

CREATE INDEX IF NOT EXISTS idx_diagnostic_messages_diagnostic_id_created
    ON diagnostic_messages(diagnostic_id, created_at);

-- DOWN
DROP TABLE IF EXISTS diagnostic_messages;
DROP TABLE IF EXISTS diagnostics;
