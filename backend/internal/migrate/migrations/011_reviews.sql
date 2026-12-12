CREATE TABLE IF NOT EXISTS reviews (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    pilot_id UUID NOT NULL REFERENCES pilots(id) ON DELETE CASCADE,
    task_id UUID NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
    author_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    author_role TEXT NOT NULL CHECK (author_role IN ('customer', 'executor')),
    subject_type TEXT NOT NULL CHECK (subject_type IN ('executor', 'customer')),
    subject_id UUID NOT NULL,
    rating SMALLINT NOT NULL CHECK (rating BETWEEN 1 AND 5),
    text TEXT NOT NULL DEFAULT '' CHECK (char_length(text) <= 2000),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (pilot_id, author_id)
);

CREATE INDEX IF NOT EXISTS idx_reviews_subject ON reviews (subject_type, subject_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_reviews_author ON reviews (author_id, created_at DESC);
