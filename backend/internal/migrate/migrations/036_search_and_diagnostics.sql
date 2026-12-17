-- The leading user_id also supports lookups previously using idx_diagnostics_user_id.
CREATE INDEX diagnostics_user_recent ON diagnostics (user_id, created_at DESC, id);
DROP INDEX idx_diagnostics_user_id;

-- Same expression, eligibility and tie break as the dashboard's latest_facts.
CREATE INDEX diagnostics_latest_facts ON diagnostics (
    user_id, company_id, (result_data->'process_facts'->>'label'),
    (coalesce(completed_at, created_at)) DESC, id
) WHERE status = 'COMPLETED' AND result_data->'process_facts'->>'label' IS NOT NULL;

CREATE INDEX knowledge_chunks_terms ON knowledge_chunks USING gin (terms);
