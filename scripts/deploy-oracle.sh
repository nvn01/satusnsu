#!/usr/bin/env bash
set -Eeuo pipefail

application="${1:?application required}"
version="${2:?version required}"
[[ "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]]
case "$application" in
  full-stack) services=(satusnsu-api data-web); migrate=true ;;
  backend) services=(satusnsu-api); migrate=false ;;
  main-portal) services=(data-web); migrate=false ;;
  database) services=(); migrate=true ;;
  *) echo 'Unknown component' >&2; exit 1 ;;
esac

cd /docker/satusnsu-preview
test -f .env && test -f compose.yml && test -f compose.pending.yml
exec 9>.local-release.lock
flock -n 9 || { echo 'Another production release is active' >&2; exit 1; }
database_id="$(docker inspect -f '{{.Id}}' satusnsu-preview-postgres-1)"
test "$(docker inspect -f '{{index .Config.Labels "com.docker.compose.project"}}' "$database_id")" = satusnsu-preview
test "$(docker inspect -f '{{.State.Health.Status}}' "$database_id")" = healthy

umask 077
mkdir -p rollback backups releases
stamp="$(date -u +%Y%m%dT%H%M%SZ)"
receipt="releases/$application-$version-$stamp"
mkdir "$receipt"
cp compose.yml "rollback/compose-$stamp.yml"
cp .env "rollback/env-$stamp"
cp .env .env.pending
compose() { docker compose --env-file .env -f compose.yml "$@"; }
pending() { docker compose --env-file .env.pending -f compose.pending.yml "$@"; }
chmod +x scripts/update-version.sh

if [[ "$application" = full-stack || "$application" = backend ]]; then
  scripts/update-version.sh .env.pending BACKEND_VERSION "$version"
fi
if [[ "$application" = full-stack || "$application" = main-portal ]]; then
  scripts/update-version.sh .env.pending MAIN_PORTAL_WEB_VERSION "$version"
fi
if "$migrate"; then
  scripts/update-version.sh .env.pending DATABASE_VERSION "$version"
  pending --profile tools pull database-migrate
fi
if ((${#services[@]})); then pending pull "${services[@]}"; fi

# Inspect the actual production dump; do not create a staging/restore stack.
sql='SELECT concat_ws(chr(124),(SELECT count(*) FROM permohonan_layanan),(SELECT count(*) FROM aktivitas_layanan),(SELECT count(*) FROM versi_dokumen_laboratorium),(SELECT count(*) FROM akip_rekaman))'
counts() { compose exec -T postgres sh -c 'psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -Atqc "$1"' sh "$sql"; }
before="$(counts)"
printf '%s\n' "$before" > "$receipt/counts-before.txt"
expected="$before"
if "$migrate"; then
  # Only this reviewed one-time projection may add requests. Derive its exact
  # delta from active evidence, excluding UUIDs already in the common model.
  # Every other count, and every later migration, retains the equality guard.
  request_delta_sql=$(cat <<'SQL'
SELECT CASE WHEN EXISTS (
 SELECT 1 FROM _prisma_migrations WHERE migration_name='202611170002_project_published_massa'
 AND finished_at IS NOT NULL AND rolled_back_at IS NULL
) THEN 0 ELSE (
 SELECT count(*) FROM sparta_identitas_aktif i JOIN laboratorium l ON l.id=i.laboratorium_id
 WHERE i.schema_version='V2' AND i.resolution='V2_ONLY' AND l.slug='lab-massa' AND l.kode_direktorat='SNSU_MRB'
 AND NOT EXISTS(SELECT 1 FROM permohonan_layanan p WHERE p.id=md5('SPARTA:kalibrasi:'||i.source_key)::uuid)
) END
SQL
)
  request_delta="$(compose exec -T postgres sh -c 'psql -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$POSTGRES_DB" -Atqc "$1"' sh "$request_delta_sql")"
  [[ "$request_delta" =~ ^[0-9]+$ ]]
  IFS='|' read -r requests activities documents akip <<< "$before"
  expected="$((requests + request_delta))|$activities|$documents|$akip"
  printf '%s\n' "$request_delta" > "$receipt/expected-request-delta.txt"
fi
printf '%s\n' "$expected" > "$receipt/counts-expected.txt"
backup=none
if "$migrate"; then
  backup="backups/before-$application-$version-$stamp.dump"
  compose exec -T postgres sh -c 'pg_dump -U "$POSTGRES_USER" -d "$POSTGRES_DB" -Fc' > "$backup"
  test -s "$backup"
  compose exec -T postgres pg_restore -l < "$backup" > "$receipt/backup-toc.txt"
  sha256sum "$backup" > "$receipt/backup.sha256"
fi

configured=false
rollback() {
  code=$?
  trap - ERR
  set +e
  if "$configured"; then
    cp "rollback/compose-$stamp.yml" compose.yml
    cp "rollback/env-$stamp" .env
    if ((${#services[@]})); then compose up -d --no-deps --pull never "${services[@]}"; fi
  fi
  printf 'failed=%s backup=%s rollback=rollback/env-%s\n' "$application" "$backup" "$stamp" > "$receipt/failure.txt"
  exit "$code"
}
trap rollback ERR
configured=true
cp compose.pending.yml compose.yml
mv .env.pending .env
if "$migrate"; then compose --profile tools run --rm --no-deps database-migrate > "$receipt/migrations.log" 2>&1; fi
if ((${#services[@]})); then compose up -d --no-deps --pull never "${services[@]}"; fi

for attempt in $(seq 1 40); do
  if compose exec -T satusnsu-api wget -qO- http://127.0.0.1:8080/readyz >/dev/null 2>&1 &&
     curl --max-time 5 -fsS http://127.0.0.1:3100/healthz >/dev/null; then break; fi
  if [[ "$attempt" = 40 ]]; then echo 'Production readiness failed' >&2; false; fi
  sleep 3
done
test "$(curl --max-time 5 -s -o /dev/null -w '%{http_code}' http://127.0.0.1:3100/api/auth/me)" = 401
test "$(docker inspect -f '{{.Id}}' satusnsu-preview-postgres-1)" = "$database_id"
after="$(counts)"
printf '%s\n' "$after" > "$receipt/counts-after.txt"
test "$expected" = "$after"
docker inspect --format '{{.Name}} {{.Image}} {{.Config.Image}} {{.State.Health.Status}}' \
  satusnsu-preview-postgres-1 satusnsu-preview-satusnsu-api-1 satusnsu-preview-data-web-1 > "$receipt/runtime.txt"
trap - ERR
compose ps
printf 'deployed=%s version=%s backup=%s rollback=rollback/env-%s receipt=%s\n' "$application" "$version" "$backup" "$stamp" "$receipt"
