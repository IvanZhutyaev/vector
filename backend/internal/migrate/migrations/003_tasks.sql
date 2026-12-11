CREATE TABLE IF NOT EXISTS tasks (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    customer_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    company_id UUID NOT NULL REFERENCES companies(id) ON DELETE RESTRICT,
    title TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    category TEXT NOT NULL DEFAULT '',
    industry TEXT NOT NULL DEFAULT '',
    required_skills TEXT[] NOT NULL DEFAULT '{}',
    technologies TEXT[] NOT NULL DEFAULT '{}',
    budget_min NUMERIC(12, 2),
    budget_max NUMERIC(12, 2),
    currency CHAR(3) NOT NULL DEFAULT 'RUB',
    deadline TIMESTAMPTZ,
    complexity VARCHAR(20) NOT NULL DEFAULT '',
    kpi_data JSONB NOT NULL DEFAULT '[]'::jsonb,
    status VARCHAR(20) NOT NULL DEFAULT 'DRAFT',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT tasks_budget_nonnegative_check CHECK (
        (budget_min IS NULL OR budget_min >= 0)
        AND (budget_max IS NULL OR budget_max >= 0)
    ),
    CONSTRAINT tasks_budget_range_check CHECK (
        budget_min IS NULL OR budget_max IS NULL OR budget_min <= budget_max
    ),
    CONSTRAINT tasks_complexity_check CHECK (complexity IN ('', 'low', 'medium', 'high')),
    CONSTRAINT tasks_status_check CHECK (
        status IN ('DRAFT', 'PUBLISHED', 'MATCHING', 'IN_REVIEW', 'ASSIGNED', 'PILOT_ACTIVE', 'COMPLETED', 'CANCELLED')
    )
);

CREATE INDEX IF NOT EXISTS idx_tasks_customer_created ON tasks(customer_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_tasks_status_created ON tasks(status, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_tasks_industry_category ON tasks(industry, category);

-- DOWN
DROP TABLE IF EXISTS tasks;
