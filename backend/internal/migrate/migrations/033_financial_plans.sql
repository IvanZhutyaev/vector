-- A confirmed budget is a standalone baseline. Revisions apply only to actuals.
CREATE TABLE financial_plans (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    company_id UUID NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    baseline JSONB NOT NULL CHECK (jsonb_typeof(baseline) = 'object'),
    actuals JSONB NOT NULL DEFAULT '[]' CHECK (jsonb_typeof(actuals) = 'array'),
    revision INTEGER NOT NULL DEFAULT 1 CHECK (revision > 0)
);
CREATE INDEX financial_plans_company ON financial_plans(owner_id, company_id, created_at DESC);
