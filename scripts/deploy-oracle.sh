#!/usr/bin/env bash
set -euo pipefail

application="${1:?application required}"
version="${2:?version required}"
cd /docker/satusnsu-preview
test -f .env && test -f compose.yml && test -f compose.pending.yml
test "$(docker inspect -f '{{index .Config.Labels "com.docker.compose.project"}}' satusnsu-preview-postgres-1)" = satusnsu-preview

mkdir -p rollback backups
chmod 700 rollback backups
stamp="$(date -u +%Y%m%dT%H%M%SZ)"
backup="none"
cp compose.yml "rollback/compose-$stamp.yml"
cp .env "rollback/env-$stamp"
chmod 600 "rollback/env-$stamp"
cp compose.pending.yml compose.yml
chmod +x scripts/update-version.sh scripts/verify-preview-backup.sh

compose() {
  docker compose --env-file .env -f compose.yml "$@"
}

if [[ "$application" = full-stack || "$application" = database ]]; then
  compose up -d postgres
  backup="backups/before-$application-$version-$stamp.dump"
  compose exec -T postgres sh -c 'pg_dump -U "$POSTGRES_USER" -d "$POSTGRES_DB" -Fc' > "$backup"
  test -s "$backup"
  compose exec -T postgres pg_restore -l < "$backup" >/dev/null
  bash scripts/verify-preview-backup.sh "$backup"
  scripts/update-version.sh .env DATABASE_VERSION "$version"
  compose --profile tools pull database-migrate
  compose --profile tools run --rm database-migrate
fi

if [[ "$application" = full-stack || "$application" = backend ]]; then
  scripts/update-version.sh .env BACKEND_VERSION "$version"
fi
if [[ "$application" = full-stack || "$application" = main-portal ]]; then
  scripts/update-version.sh .env MAIN_PORTAL_WEB_VERSION "$version"
fi
if [[ "$application" = full-stack || "$application" = lab-massa ]]; then
  scripts/update-version.sh .env LAB_MASSA_WEB_VERSION "$version"
fi

case "$application" in
  full-stack)
    compose pull satusnsu-api data-web labmassa-web
    compose up -d --remove-orphans
    ;;
  backend)
    compose pull satusnsu-api
    compose up -d --no-deps --force-recreate satusnsu-api
    ;;
  main-portal)
    compose pull data-web
    compose up -d --no-deps --force-recreate data-web
    ;;
  lab-massa)
    compose pull labmassa-web
    compose up -d --no-deps --force-recreate labmassa-web
    ;;
  database)
    ;;
  *)
    echo "unknown component" >&2
    exit 1
    ;;
esac

if [[ "$application" != database ]]; then
  for attempt in $(seq 1 30); do
    if compose exec -T satusnsu-api wget -qO- http://127.0.0.1:8080/readyz >/dev/null 2>&1 &&
       curl --max-time 5 -fsS http://127.0.0.1:3100/healthz >/dev/null &&
       curl --max-time 5 -fsS http://127.0.0.1:3120/healthz >/dev/null; then
      break
    fi
    if [[ "$attempt" = 30 ]]; then
      echo "production services failed readiness; backup=$backup rollback/env-$stamp" >&2
      exit 1
    fi
    sleep 3
  done
  test "$(curl --max-time 5 -s -o /dev/null -w '%{http_code}' http://127.0.0.1:3100/api/auth/me)" = 401
  test "$(curl --max-time 5 -s -o /dev/null -w '%{http_code}' http://127.0.0.1:3120/api/auth/me)" = 401
fi
compose ps
printf 'deployed=%s version=%s rollback=rollback/env-%s\n' "$application" "$version" "$stamp"
