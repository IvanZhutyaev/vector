CREATE TABLE account_factors (
    user_id uuid PRIMARY KEY REFERENCES users ON DELETE CASCADE,
    secret bytea NOT NULL,
    recovery_hash text NOT NULL,
    pending_session uuid,
    expires_at timestamptz,
    last_step bigint NOT NULL DEFAULT -1,
    attempts integer NOT NULL DEFAULT 0,
    retry_at timestamptz,
    CHECK ((pending_session IS NULL) = (expires_at IS NULL))
);

CREATE TABLE company_members (
    company_id uuid REFERENCES companies ON DELETE CASCADE,
    user_id uuid REFERENCES users ON DELETE CASCADE,
    permission text NOT NULL CHECK (permission IN ('projects','finance')),
    PRIMARY KEY(company_id,user_id)
);
CREATE INDEX member_companies ON company_members(user_id);

-- Keep identifiers and event types only. No document text, tokens, passwords or codes.
CREATE TABLE activity_log (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    occurred_at timestamptz NOT NULL DEFAULT now(),
    account_id uuid,
    company_id uuid,
    event text NOT NULL,
    subject_id uuid,
    CHECK (account_id IS NOT NULL OR company_id IS NOT NULL)
);
CREATE INDEX account_activity ON activity_log(account_id,id DESC);
CREATE INDEX company_activity ON activity_log(company_id,id DESC);

CREATE FUNCTION track_business_change() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
    org uuid;
    action text;
BEGIN
    IF TG_TABLE_NAME='pilots' THEN
        SELECT company_id INTO org FROM tasks WHERE id=NEW.task_id;
        action := 'pilot.' || NEW.status;
    ELSIF TG_TABLE_NAME='tasks' THEN
        org := NEW.company_id;
        action := 'task.' || NEW.status;
    ELSIF TG_TABLE_NAME='financial_plans' THEN
        org := NEW.company_id;
        action := CASE WHEN TG_OP='INSERT' THEN 'plan.created' ELSE 'plan.updated' END;
    ELSE
        org := COALESCE(NEW.company_id, OLD.company_id);
        action := 'document.' || lower(TG_OP);
    END IF;
    INSERT INTO activity_log(company_id,event,subject_id) VALUES(org,action,COALESCE(NEW.id,OLD.id));
    RETURN NULL;
END $$;
CREATE TRIGGER log_task AFTER INSERT OR UPDATE OF status ON tasks FOR EACH ROW EXECUTE FUNCTION track_business_change();
CREATE TRIGGER log_pilot AFTER INSERT OR UPDATE OF status ON pilots FOR EACH ROW EXECUTE FUNCTION track_business_change();
CREATE TRIGGER log_finance AFTER INSERT OR UPDATE OF revision ON financial_plans FOR EACH ROW EXECUTE FUNCTION track_business_change();
CREATE TRIGGER log_documents AFTER INSERT OR DELETE OR UPDATE OF fingerprint ON knowledge_documents FOR EACH ROW EXECUTE FUNCTION track_business_change();

CREATE FUNCTION track_session() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    INSERT INTO activity_log(account_id,event)
    VALUES(NEW.user_id,CASE WHEN TG_OP='INSERT' THEN 'session.started' ELSE 'session.revoked' END);
    RETURN NULL;
END $$;
CREATE TRIGGER log_session AFTER INSERT OR UPDATE OF revoked_at ON refresh_tokens FOR EACH ROW EXECUTE FUNCTION track_session();

CREATE TABLE deadline_notices (
    task_id uuid REFERENCES tasks ON DELETE CASCADE,
    deadline timestamptz NOT NULL,
    sent_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY(task_id,deadline)
);
CREATE INDEX tasks_due ON tasks(deadline) WHERE status IN ('PUBLISHED','MATCHING','IN_REVIEW','ASSIGNED','PILOT_ACTIVE');
