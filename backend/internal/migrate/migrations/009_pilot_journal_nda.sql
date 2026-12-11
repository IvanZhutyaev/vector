ALTER TABLE pilots
    ADD COLUMN nda_required BOOLEAN NOT NULL DEFAULT FALSE;

CREATE TABLE pilot_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    pilot_id UUID NOT NULL REFERENCES pilots(id) ON DELETE RESTRICT,
    actor_id UUID REFERENCES users(id) ON DELETE SET NULL,
    event_type VARCHAR(40) NOT NULL,
    details JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_pilot_events_pilot_created ON pilot_events(pilot_id, created_at);

CREATE TABLE nda_agreements (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    pilot_id UUID NOT NULL UNIQUE REFERENCES pilots(id) ON DELETE RESTRICT,
    customer_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    executor_id UUID NOT NULL REFERENCES executor_profiles(id) ON DELETE RESTRICT,
    status VARCHAR(30) NOT NULL DEFAULT 'PENDING'
        CHECK (status IN ('PENDING', 'ACCEPTED_BY_CUSTOMER', 'ACCEPTED_BY_EXECUTOR', 'ACCEPTED', 'REJECTED', 'CANCELLED')),
    accepted_by_customer_at TIMESTAMPTZ,
    accepted_by_executor_at TIMESTAMPTZ,
    document_reference TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- DOWN
DROP TABLE IF EXISTS nda_agreements;
DROP TABLE IF EXISTS pilot_events;
ALTER TABLE pilots DROP COLUMN IF EXISTS nda_required;
