#!/usr/bin/env bash
# Release operations. All commands require an explicit environment.
set -euo pipefail
umask 077
cd "$(dirname "$0")"
mode=${1:-}
action=${2:-}
fail() { echo "$*" >&2; exit 1; }
args=(-f infrastructure/docker-compose.prod.yml)
site=localhost
case "$mode" in
  offline) project=vector-accept; port=58443; args+=(-f infrastructure/staging/offline.yml)
    export GIGACHAT_AUTH_KEY=offline-fixture ;;
  stage) project=vector-stage; port=59443; args+=(-f infrastructure/staging/online.yml) ;;
  prod) project=vector-prod; site=${3:-} ;;
  *) fail 'Usage: ./deploy.sh offline|stage|prod init|up|activate|status|check|backup|restore-check|metrics|alerts|monitor|probe|verify|stop|rollback' ;;
esac
envfile=.env.$mode
state=.operations/$mode
mkdir -p "$state/backups"
exec 9>"$state/lock"
flock -w 30 9 || fail 'Release operation in progress'
if [[ "$action" == init ]]; then
  [[ ! -e $envfile ]] || fail "$envfile already exists"
  if [[ "$mode" == prod ]]; then
    [[ "$site" =~ ^[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$ ]] || fail 'Specify a production DNS name'
  fi
  set -C
  {
    printf 'SITE_ADDRESS=%s\n' "$site"
    for name in POSTGRES_PASSWORD APP_DB_PASSWORD JWT_SECRET MFA_SECRET; do
      printf '%s=%s\n' "$name" "$(openssl rand -hex 32)"
    done
    printf 'GIGACHAT_AUTH_KEY=\nGIGACHAT_SCOPE=GIGACHAT_API_PERS\n'
  } >"$envfile"
  echo "Generated private $envfile"
  exit 0
fi
[[ -f $envfile && $(stat -c %a "$envfile") == 600 ]] || fail "Initialize $mode first and keep $envfile mode 600"
# Do not source the dotenv file or print the resolved configuration.
unset SITE_ADDRESS POSTGRES_PASSWORD APP_DB_PASSWORD JWT_SECRET MFA_SECRET HTTP_BIND HTTPS_BIND COMPOSE_FILE COMPOSE_PROJECT_NAME
site=$(sed -n 's/^SITE_ADDRESS=//p' "$envfile")
if [[ "$mode" == prod ]]; then
  [[ "$site" =~ ^[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$ ]] || fail 'Invalid production hostname'
  url="https://$site"
else
  [[ "$site" == localhost ]] || fail 'Stand must use localhost'
  url="https://localhost:$port"
fi
export MODEL_UID=$(id -u) MODEL_GID=$(id -g)
if [[ "$MODEL_UID" == 0 ]]; then export MODEL_UID=65534 MODEL_GID=65534; fi
if [[ -n ${VECTOR_BUILD_CA:-} ]]; then args+=(-f infrastructure/build-ca.yml); fi
compose() { docker compose --env-file "$envfile" -p "$project" "${args[@]}" "$@"; }
active=$(cat "$state/current" 2>/dev/null || echo local)
export RELEASE_TAG=$active
compose config --quiet
backup() {
  local name="vector-$(date -u +%Y%m%dT%H%M%SZ)-$$.dump"
  local file="$state/backups/$name"
  compose exec -T postgres pg_dump -U vector -d vector -Fc --no-owner --no-acl >"$file.part"
  compose exec -T postgres pg_restore --list <"$file.part" >/dev/null
  mv "$file.part" "$file"
  (cd "$state/backups" && sha256sum "$name" >"$name.sha256")
  printf '%s\n' "$name" >"$state/latest"
  echo "Backup: $file"
}
restore_check() (
  cd "$state/backups"
  local name
  name=$(cat ../latest)
  [[ "$name" =~ ^vector-[0-9TZ-]+\.dump$ ]] || fail 'Invalid archive name'
  sha256sum --check "$name.sha256"
  local container
  container=$(docker run --rm -d --network none --tmpfs /var/lib/postgresql/data \
    -e POSTGRES_HOST_AUTH_METHOD=trust -e POSTGRES_USER=vector -e POSTGRES_DB=verify postgres:16-alpine)
  trap 'docker stop "$container" >/dev/null' EXIT
  for i in {1..45}; do
    if docker exec "$container" pg_isready -h 127.0.0.1 -U vector -d verify >/dev/null; then break; fi
    sleep 1
  done
  docker exec -i "$container" pg_restore --exit-on-error --single-transaction --no-owner --no-acl -U vector -d verify <"$name"
  docker exec "$container" psql -X -U vector -d verify -v ON_ERROR_STOP=1 -c \
    'SELECT (SELECT count(*) FROM users) AS users, (SELECT count(*) FROM companies) AS companies,
     (SELECT count(*) FROM schema_migrations) AS migrations, (SELECT count(*) FROM knowledge_documents) AS documents'
  # Archives made before the operations migration are valid rollback points.
  if [[ $(docker exec "$container" psql -XAt -U vector -d verify -c "SELECT to_regclass('public.activity_log') IS NOT NULL") == t ]]; then
    docker exec "$container" psql -X -U vector -d verify -v ON_ERROR_STOP=1 -c \
      'SELECT (SELECT count(*) FROM company_members) AS members,
       (SELECT count(*) FROM account_factors WHERE pending_session IS NULL) AS protected_accounts,
       (SELECT count(*) FROM activity_log) AS events,
       (SELECT count(*) FROM deadline_notices) AS reminders,
       (SELECT count(*) FROM financial_plans) AS plans'
  fi
)
check() {
  local opts=()
  if [[ "$mode" != prod ]]; then
    compose exec -T caddy cat /data/caddy/pki/authorities/local/root.crt >"$state/ca.pem"
    opts=(--cacert "$state/ca.pem")
  fi
  curl -fsS --max-time 12 "${opts[@]}" "$url/readyz" | grep -q '"status":"ok"' || fail 'Readiness failed'
  curl -fsS --max-time 12 "${opts[@]}" "$url/copilot" | grep -q 'id="app"' || fail 'Frontend unavailable'
  echo "$mode HTTPS, SPA, API, database and AI Core OK"
}
probe() {
  [[ "$mode" != offline ]] || fail 'Real provider probe is disabled in offline mode'
  compose exec -T ai python -m app.check_provider
}
alerts() {
  compose exec -T backend wget -Y off -T 8 -qO- http://prometheus:9090/api/v1/alerts |
    python3 scripts/operations/check-alerts.py
}
case "$action" in
  up|activate|rollback)
    compose config --format json | python3 scripts/operations/check-release.py "$mode"
    if [[ "$action" != rollback ]]; then
      export RELEASE_TAG="$mode-$(git rev-parse --short=12 HEAD)"
      if [[ $mode == prod ]] && [[ -n $(git status --porcelain) ]]; then fail 'Use a clean release checkout'; fi
      bash scripts/models/download-rag.sh --encoder-only
      if [[ $(id -u) == 0 ]]; then chmod 644 tmp/models/{model.onnx,tokenizer.json}; fi
      if [[ "$action" == up ]]; then compose build frontend backend ai; fi
    else
      [[ -s "$state/previous" ]] || fail 'No previous release'
      export RELEASE_TAG=$(cat "$state/previous")
    fi
    for service in api web ai; do docker image inspect "vector-$service:$RELEASE_TAG" >/dev/null; done
    compose up -d --wait --wait-timeout 90 postgres
    if [[ $(compose exec -T postgres psql -X -U vector -d vector -Atc "select to_regclass('public.users') is not null") == t ]]; then
      backup
    fi
    if [[ $mode != offline ]]; then
      compose run --rm --no-deps ai python -m app.check_provider
    fi
    compose up -d --no-build --wait --wait-timeout 200
    compose exec -T caddy caddy reload --config /etc/caddy/Caddyfile --adapter caddyfile
    for i in {1..30}; do if (check) 2>/dev/null; then break; fi; sleep 3; done
    check
    if [[ $active != local && $active != "$RELEASE_TAG" ]]; then echo "$active" >"$state/previous"; fi
    echo "$RELEASE_TAG" >"$state/current"
    ;;
  stop) compose stop ;;
  status) compose ps -a ;;
  check) check ;;
  probe) probe ;;
  metrics)
    compose exec -T caddy wget -Y off -qO- http://127.0.0.1:2019/metrics
    compose exec -T backend wget -Y off -T 8 -qO- http://127.0.0.1:9090/metrics
    ;;
  alerts) alerts ;;
  backup) backup ;;
  restore-check) restore_check ;;
  monitor)
    check
    alerts
    [[ -s $state/latest ]] || fail 'No backup'
    last="$state/backups/$(cat "$state/latest")"
    [[ -s "$last" && $(find "$last" -mmin -1560 -print) ]] || fail 'Backup missing or older than 26 hours'
    [[ $(df -Pk "$state" | awk 'END {print $4}') -gt 1048576 ]] || fail 'Low archive disk space'
    ;;
  verify)
    [[ $mode == offline ]] || fail 'Synthetic journeys run against the offline stand only'
    check
    export SSL_CERT_FILE="$state/ca.pem" VECTOR_API_URL="$url/api/v1" VECTOR_REQUIRE_RAG=1
    python3 scripts/operations/acceptance.py "$SSL_CERT_FILE"
    python3 scripts/e2e/e2e_scenario.py
    python3 scripts/e2e/e2e_knowledge.py
    python3 scripts/e2e/check-sessions.py
    ;;
  *) fail "Unknown operation: $action" ;;
esac
