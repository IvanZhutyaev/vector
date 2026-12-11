ALTER TABLE pilots
    ADD COLUMN first_submitted_at TIMESTAMPTZ,
    ADD COLUMN deadline_exception_reason VARCHAR(30) NOT NULL DEFAULT 'NONE'
        CHECK (deadline_exception_reason IN ('NONE', 'CUSTOMER_DELAY', 'SCOPE_CHANGE', 'UNRECORDED'));

UPDATE pilots
SET first_submitted_at = submitted_at
WHERE submitted_at IS NOT NULL;

UPDATE pilots
SET deadline_exception_reason = 'UNRECORDED'
WHERE status = 'ACCEPTED';

ALTER TABLE matches
    ADD COLUMN responded_at TIMESTAMPTZ,
    ADD COLUMN closed_at TIMESTAMPTZ;

-- Existing invitations predate response tracking and must not be counted as missed.
UPDATE matches SET closed_at = created_at;

CREATE INDEX idx_matches_executor_response
    ON matches(executor_id, created_at, responded_at, closed_at);

-- DOWN
DROP INDEX IF EXISTS idx_matches_executor_response;
ALTER TABLE matches DROP COLUMN IF EXISTS closed_at, DROP COLUMN IF EXISTS responded_at;
ALTER TABLE pilots
    DROP COLUMN IF EXISTS deadline_exception_reason,
    DROP COLUMN IF EXISTS first_submitted_at;
