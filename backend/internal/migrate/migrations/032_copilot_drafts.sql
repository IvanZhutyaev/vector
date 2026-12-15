-- An owner can keep different draft proposals for one process. Replaying the
-- same proposal for the same revision must not create another private task.
ALTER TABLE tasks ADD COLUMN copilot_origin JSONB;
CREATE UNIQUE INDEX tasks_copilot_origin ON tasks(customer_id, copilot_origin)
    WHERE copilot_origin IS NOT NULL;
