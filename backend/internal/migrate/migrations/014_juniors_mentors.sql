ALTER TABLE executor_profiles
    ADD COLUMN IF NOT EXISTS level TEXT NOT NULL DEFAULT 'specialist'
        CHECK (level IN ('junior', 'specialist')),
    ADD COLUMN IF NOT EXISTS mentor_id UUID REFERENCES executor_profiles(id) ON DELETE SET NULL;

ALTER TABLE tasks
    ADD COLUMN IF NOT EXISTS is_microtask BOOLEAN NOT NULL DEFAULT FALSE;

ALTER TABLE pilots
    ADD COLUMN IF NOT EXISTS is_microtask BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS mentor_id UUID REFERENCES executor_profiles(id) ON DELETE SET NULL;

CREATE INDEX IF NOT EXISTS idx_executor_profiles_mentor ON executor_profiles (mentor_id) WHERE mentor_id IS NOT NULL;
