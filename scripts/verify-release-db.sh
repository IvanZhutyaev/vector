#!/usr/bin/env bash
# Run only against the throwaway PostgreSQL service created by CI.
set -euo pipefail
: "${DATABASE_URL:?}" "${APP_DB_PASSWORD:?}" "${MIGRATOR:?}"
[[ "$DATABASE_URL" == postgres://vector:*@127.0.0.1:*/vector_test?sslmode=disable ]] || exit 2
export APP_ENV=production
sql() { psql -X -qAt -v ON_ERROR_STOP=1 "$DATABASE_URL" -c "$1"; }
"$MIGRATOR"
[[ $(sql 'select count(*) from users') == 0 ]]
sql "insert into users(email) values ('retained@example.org')"
"$MIGRATOR"
[[ $(sql "select count(*) from users where email='retained@example.org'") == 1 ]]
[[ $(sql "select has_table_privilege('vector_app','schema_migrations','UPDATE') or has_table_privilege('vector_app','users','TRUNCATE') or has_table_privilege('vector_app','activity_log','UPDATE,DELETE')") == f ]]
sql "insert into schema_migrations(version) values ('025_pitch_demo.sql')"
if "$MIGRATOR"; then echo 'Demo history accepted in production' >&2; exit 1; fi
sql "delete from schema_migrations where version='025_pitch_demo.sql'"
echo 'Clean schema, role grants, repeated upgrade and demo isolation verified'
