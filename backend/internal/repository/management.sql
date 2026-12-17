WITH RECURSIVE company AS (
    SELECT id, name FROM companies WHERE owner_id=$1 AND ($2='' OR id::text=$2) ORDER BY created_at, id LIMIT 1
), portfolio AS (
    SELECT t.id, t.title, t.status, t.deadline, t.created_at, t.budget_max, t.currency,
           p.status AS pilot, p.agreed_amount, p.currency AS pilot_currency,
           p.created_at AS started, p.decided_at, p.kpi_snapshot, p.results
    FROM tasks t JOIN company c ON c.id=t.company_id
    LEFT JOIN pilots p ON p.task_id=t.id AND p.customer_id=$1
    WHERE t.customer_id=$1 AND t.status NOT IN ('DRAFT','CANCELLED')
), current_state AS (
    SELECT count(*) FILTER (WHERE status IN ('PUBLISHED','MATCHING','IN_REVIEW')) AS selection,
           count(*) FILTER (WHERE status='ASSIGNED') AS assigned,
           count(*) FILTER (WHERE status='PILOT_ACTIVE') AS running,
           count(*) FILTER (WHERE status='COMPLETED') AS completed,
           count(*) FILTER (WHERE status <> 'COMPLETED' AND deadline < now()) AS overdue,
           count(*) FILTER (WHERE pilot='SUBMITTED') AS pending,
           sum(budget_max) FILTER (WHERE pilot IS NULL AND status <> 'COMPLETED' AND currency='RUB') AS budget,
           count(*) FILTER (WHERE pilot IS NULL AND status <> 'COMPLETED' AND (currency <> 'RUB' OR budget_max IS NULL)) AS unpriced,
           sum(agreed_amount) FILTER (WHERE pilot IN ('ACTIVE','REVISION_REQUESTED','SUBMITTED') AND pilot_currency='RUB') AS committed
    FROM portfolio
), window_start AS (
    SELECT (date_trunc('month',now() AT TIME ZONE 'UTC') - interval '11 months') AT TIME ZONE 'UTC' AS since
), calendar AS (
    SELECT generate_series((SELECT since FROM window_start) AT TIME ZONE 'UTC',
                           date_trunc('month',now() AT TIME ZONE 'UTC'), interval '1 month') AS month
), events AS (
    SELECT date_trunc('month', e.at AT TIME ZONE 'UTC') AS month,
           count(*) FILTER (WHERE kind='request') AS requests,
           count(*) FILTER (WHERE kind='pilot') AS pilots,
           count(*) FILTER (WHERE kind='accepted') AS accepted,
           sum(agreed_amount) FILTER (WHERE kind='accepted' AND pilot_currency='RUB') AS amount,
           count(*) FILTER (WHERE kind='accepted' AND pilot_currency <> 'RUB') AS other_currency
    FROM portfolio
    CROSS JOIN LATERAL (VALUES ('request',created_at), ('pilot',started),
         ('accepted', CASE WHEN pilot='ACCEPTED' THEN decided_at END)) AS e(kind,at)
    WHERE e.at BETWEEN (SELECT since FROM window_start) AND now()
    GROUP BY 1
), targets AS (
    -- Compare only reported results for measurable KPIs with an explicit direction.
    SELECT date_trunc('month',p.decided_at AT TIME ZONE 'UTC') AS month,
           count(*) AS measured,
           count(*) FILTER (WHERE CASE k->>'direction'
               WHEN 'increase' THEN (r->'actual_value')::numeric >= (k->'target')::numeric
               WHEN 'decrease' THEN (r->'actual_value')::numeric <= (k->'target')::numeric END) AS achieved
    FROM portfolio p
    CROSS JOIN LATERAL jsonb_array_elements(p.kpi_snapshot) k
    CROSS JOIN LATERAL (SELECT value AS r FROM jsonb_array_elements(p.results)
                         WHERE value->>'name'=k->>'name' LIMIT 1) result
    WHERE p.pilot='ACCEPTED' AND p.decided_at BETWEEN (SELECT since FROM window_start) AND now() AND k->>'direction' IN ('increase','decrease')
      AND jsonb_typeof(k->'target')='number' AND jsonb_typeof(r->'actual_value')='number'
    GROUP BY 1
), history AS (
    SELECT to_char(c.month,'YYYY-MM') AS month, coalesce(requests,0) AS requests,
           coalesce(pilots,0) AS pilots, coalesce(accepted,0) AS accepted,
           coalesce(amount,0) AS amount, coalesce(other_currency,0) AS other_currency,
           coalesce(measured,0) AS measured, coalesce(achieved,0) AS achieved
    FROM calendar c LEFT JOIN events USING (month) LEFT JOIN targets USING (month)
), upcoming AS (
    SELECT id, title, status, deadline, pilot FROM portfolio WHERE status <> 'COMPLETED'
    ORDER BY coalesce(pilot='SUBMITTED',false) DESC, deadline ASC NULLS LAST, created_at DESC LIMIT 6
), labeled AS NOT MATERIALIZED (
    SELECT id, result_data->'process_facts'->>'label' AS label, coalesce(completed_at,created_at) AS measured
    FROM diagnostics
    WHERE user_id=$1 AND company_id=(SELECT id FROM company) AND status='COMPLETED'
      AND result_data->'process_facts'->>'label' IS NOT NULL
), latest_facts AS (
    -- One index seek per process label, skipping all older reports in that group.
    (SELECT id,label FROM labeled ORDER BY label,measured DESC,id LIMIT 1)
    UNION ALL
    SELECT next_fact.* FROM latest_facts prev
    CROSS JOIN LATERAL (
        SELECT id,label FROM labeled WHERE label > prev.label
        ORDER BY label,measured DESC,id LIMIT 1
    ) next_fact
), facts AS (
    -- Read report JSON only for the winner in each process category.
    SELECT d.id, coalesce(d.completed_at,d.created_at) AS measured_at,
           d.task_draft->>'title' AS title, d.result_data->'process_facts' AS data
    FROM latest_facts f JOIN diagnostics d ON d.id=f.id
), opportunities AS (
    SELECT 'audit' AS origin, d.id, d.title, d.audited_at AS measured_at, a.ordinality AS position, a.value AS data
    FROM knowledge_documents d CROSS JOIN LATERAL jsonb_array_elements(d.audit_items) WITH ORDINALITY a
    WHERE d.owner_id=$1 AND d.company_id=(SELECT id FROM company)
    UNION ALL
    SELECT 'diagnostic', id, title, measured_at, 1, jsonb_build_object(
        'label',data->'label','volume',data->'volume','minutes',data->'minutes','target',data->'target',
        'action',data->'advice','signal','Диагностика') FROM facts
)
SELECT json_build_object(
    'company', c.name, 'as_of', now(),
    'portfolio', (SELECT row_to_json(s) FROM current_state s),
    'history', (SELECT json_agg(h ORDER BY h.month) FROM history h),
    'attention', coalesce((SELECT json_agg(u) FROM upcoming u),'[]'),
    'opportunities', coalesce((SELECT json_agg(o ORDER BY measured_at DESC, id, position) FROM opportunities o),'[]')
) FROM company c
