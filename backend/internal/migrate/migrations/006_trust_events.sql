CREATE TABLE trust_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    pilot_id UUID NOT NULL UNIQUE REFERENCES pilots(id) ON DELETE RESTRICT,
    task_id UUID NOT NULL REFERENCES tasks(id) ON DELETE RESTRICT,
    executor_id UUID NOT NULL REFERENCES executor_profiles(id) ON DELETE RESTRICT,
    customer_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    event_type VARCHAR(40) NOT NULL CHECK (event_type = 'PILOT_ACCEPTED'),
    event_data JSONB NOT NULL CHECK (jsonb_typeof(event_data) = 'object'),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_trust_events_executor_created
    ON trust_events(executor_id, created_at DESC);

-- DOWN
DROP TABLE IF EXISTS trust_events;
