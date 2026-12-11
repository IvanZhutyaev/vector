-- 000_init: placeholder migration to verify the mechanism is live.
-- No domain tables are created here.

CREATE TABLE IF NOT EXISTS schema_migrations (
    version VARCHAR(255) PRIMARY KEY,
    applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO schema_migrations (version) VALUES ('000_init')
ON CONFLICT (version) DO NOTHING;

-- DOWN
DROP TABLE IF EXISTS schema_migrations;