-- Offers become immutable on assignment. Existing matches keep their negotiated terms.
ALTER TABLE matches ADD COLUMN offer JSONB;
CREATE UNIQUE INDEX pilot_milestone_once
    ON pilot_events (pilot_id, (details->>'position'))
    WHERE event_type = 'MILESTONE_REPORTED';
