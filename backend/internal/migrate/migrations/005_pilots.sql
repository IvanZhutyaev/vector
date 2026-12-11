ALTER TABLE tasks
    ADD COLUMN assigned_executor_id UUID REFERENCES executor_profiles(id) ON DELETE SET NULL;

ALTER TABLE matches
    DROP CONSTRAINT matches_status_check,
    ADD CONSTRAINT matches_status_check
        CHECK (status IN ('INVITED', 'ACCEPTED', 'DECLINED', 'SELECTED', 'NOT_SELECTED'));

CREATE TABLE pilots (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    task_id UUID NOT NULL UNIQUE REFERENCES tasks(id) ON DELETE RESTRICT,
    customer_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    executor_id UUID NOT NULL REFERENCES executor_profiles(id) ON DELETE RESTRICT,
    status VARCHAR(30) NOT NULL DEFAULT 'ACTIVE',
    kpi_snapshot JSONB NOT NULL CHECK (
        jsonb_typeof(kpi_snapshot) = 'array' AND jsonb_array_length(kpi_snapshot) > 0
    ),
    results JSONB CHECK (results IS NULL OR jsonb_typeof(results) = 'array'),
    customer_note TEXT NOT NULL DEFAULT '',
    agreed_amount NUMERIC(12, 2) NOT NULL CHECK (agreed_amount > 0),
    currency CHAR(3) NOT NULL,
    submitted_at TIMESTAMPTZ,
    decided_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT pilots_status_check CHECK (
        status IN ('ACTIVE', 'SUBMITTED', 'REVISION_REQUESTED', 'ACCEPTED', 'CANCELLED')
    )
);

CREATE INDEX idx_pilots_customer_created ON pilots(customer_id, created_at DESC);
CREATE INDEX idx_pilots_executor_created ON pilots(executor_id, created_at DESC);

CREATE TABLE simulated_escrows (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    pilot_id UUID NOT NULL UNIQUE REFERENCES pilots(id) ON DELETE RESTRICT,
    amount NUMERIC(12, 2) NOT NULL CHECK (amount > 0),
    currency CHAR(3) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'HELD',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT simulated_escrows_status_check CHECK (status IN ('HELD', 'RELEASED', 'REFUNDED'))
);

-- DOWN
DROP TABLE IF EXISTS simulated_escrows;
DROP TABLE IF EXISTS pilots;
UPDATE matches SET status = 'ACCEPTED' WHERE status = 'SELECTED';
UPDATE matches SET status = 'DECLINED' WHERE status = 'NOT_SELECTED';
ALTER TABLE matches
    DROP CONSTRAINT matches_status_check,
    ADD CONSTRAINT matches_status_check CHECK (status IN ('INVITED', 'ACCEPTED', 'DECLINED'));
ALTER TABLE tasks DROP COLUMN IF EXISTS assigned_executor_id;