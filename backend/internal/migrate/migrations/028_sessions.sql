CREATE UNIQUE INDEX refresh_tokens_unique_digest ON refresh_tokens(token_hash);
DROP INDEX IF EXISTS idx_refresh_tokens_hash;
CREATE INDEX refresh_tokens_expiry ON refresh_tokens(expires_at);
