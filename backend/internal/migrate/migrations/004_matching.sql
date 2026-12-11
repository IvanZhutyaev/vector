ALTER TABLE executor_profiles
    ADD COLUMN legal_form VARCHAR(40) NOT NULL DEFAULT '',
    ADD COLUMN legal_verification_status VARCHAR(20) NOT NULL DEFAULT 'unverified',
    ADD CONSTRAINT executor_profiles_legal_form_check
        CHECK (legal_form IN ('', 'individual', 'self_employed', 'individual_entrepreneur', 'company')),
    ADD CONSTRAINT executor_profiles_legal_verification_check
        CHECK (legal_verification_status IN ('unverified', 'pending', 'verified', 'rejected'));

ALTER TABLE tasks
    ADD COLUMN required_legal_forms TEXT[] NOT NULL DEFAULT '{}';

CREATE TABLE matches (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    task_id UUID NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
    executor_id UUID NOT NULL REFERENCES executor_profiles(id) ON DELETE RESTRICT,
    match_score NUMERIC(5, 2) NOT NULL CHECK (match_score >= 0 AND match_score <= 100),
    score_coverage NUMERIC(5, 2) NOT NULL CHECK (score_coverage >= 0 AND score_coverage <= 100),
    matching_details JSONB NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'INVITED',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT matches_task_executor_unique UNIQUE (task_id, executor_id),
    CONSTRAINT matches_status_check CHECK (status IN ('INVITED', 'ACCEPTED', 'DECLINED'))
);

CREATE INDEX idx_matches_task_score ON matches(task_id, match_score DESC);
CREATE INDEX idx_matches_executor_status ON matches(executor_id, status, created_at DESC);

INSERT INTO skills (name, category) VALUES
    ('Python', 'language'),
    ('Go', 'language'),
    ('FastAPI', 'framework'),
    ('PostgreSQL', 'database'),
    ('LLM', 'ai'),
    ('REST API', 'integration'),
    ('Vue.js', 'framework'),
    ('API integration', 'integration')
ON CONFLICT (name) DO NOTHING;

-- DOWN
DROP TABLE IF EXISTS matches;
DELETE FROM skills s
WHERE s.name IN ('Python', 'Go', 'FastAPI', 'PostgreSQL', 'LLM', 'REST API', 'Vue.js', 'API integration')
  AND NOT EXISTS (SELECT 1 FROM executor_skills es WHERE es.skill_id = s.id);
ALTER TABLE tasks DROP COLUMN IF EXISTS required_legal_forms;
ALTER TABLE executor_profiles
    DROP CONSTRAINT IF EXISTS executor_profiles_legal_form_check,
    DROP CONSTRAINT IF EXISTS executor_profiles_legal_verification_check,
    DROP COLUMN IF EXISTS legal_form,
    DROP COLUMN IF EXISTS legal_verification_status;
