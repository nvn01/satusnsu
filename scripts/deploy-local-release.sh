#!/usr/bin/env bash
# Invoked from a commit-specific upload directory by release_local.py.
set -euo pipefail
application="${1:?application required}"
version="${2:?version required}"
digest="${3:?manifest digest required}"
source_sha="${4:?source SHA required}"
[[ "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]]
[[ "$digest" =~ ^sha256:[0-9a-f]{64}$ ]]
[[ "$source_sha" =~ ^[0-9a-f]{40}$ ]]
case "$application" in
  main-portal) component=main-portal-web; service=data-web; container=satusnsu-preview-data-web-1 ;;
  backend) component=backend; service=satusnsu-api; container=satusnsu-preview-satusnsu-api-1 ;;
  lab-massa) component=lab-massa-web; service=labmassa-web; container=satusnsu-preview-labmassa-web-1 ;;
  *) echo 'Local release does not run database/full-stack migrations.' >&2; exit 1 ;;
esac
upload="$(cd "$(dirname "$0")" && pwd)"
cd /docker/satusnsu-preview
exec 9>.local-release.lock
flock -n 9 || { echo 'Another local production release is running.' >&2; exit 1; }
test "$(docker inspect -f '{{index .Config.Labels "com.docker.compose.project"}}' satusnsu-preview-postgres-1)" = satusnsu-preview
target="novn01/satusnsu:$component-$version"
docker pull "$target"
docker image inspect "$target" --format '{{join .RepoDigests "\n"}}' | grep -Fx "novn01/satusnsu@$digest" >/dev/null
test "$(docker image inspect "$target" --format '{{index .Config.Labels "org.opencontainers.image.revision"}}')" = "$source_sha"
previous_image="$(docker inspect "$container" --format '{{.Image}}')"
stamp="local-$application-$version-$(date -u +%Y%m%dT%H%M%SZ)"
mkdir -p rollback scripts
chmod 700 rollback
cp .env "rollback/env-$stamp"
chmod 600 "rollback/env-$stamp"
cp compose.yml "rollback/compose-$stamp.yml"

rollback_on_error() {
  result=$?
  trap - ERR
  echo "Release failed; restoring previous $application and configuration." >&2
  cp "rollback/env-$stamp" .env
  cp "rollback/compose-$stamp.yml" compose.yml
  if docker compose --env-file .env -f compose.yml up -d --no-deps --force-recreate --pull never "$service" &&
     test "$(docker inspect "$container" --format '{{.Image}}')" = "$previous_image"; then
    echo "rollback_restored=rollback/env-$stamp" >&2
  else
    echo "Automatic rollback needs attention: rollback/env-$stamp" >&2
  fi
  exit "$result"
}
trap rollback_on_error ERR
cp "$upload/compose.ui-preview.yml" compose.pending.yml
for script in update-version.sh verify-preview-backup.sh deploy-oracle.sh; do
  cp "$upload/$script" "scripts/$script"
done
bash scripts/deploy-oracle.sh "$application" "$version"
test "$(docker inspect "$container" --format '{{.Image}}')" = "$(docker image inspect "$target" --format '{{.Id}}')"
docker image inspect "$(docker inspect "$container" --format '{{.Image}}')" --format '{{join .RepoDigests "\n"}}' | grep -Fx "novn01/satusnsu@$digest" >/dev/null
for attempt in $(seq 1 40); do
  if test "$(docker inspect "$container" --format '{{.State.Health.Status}}')" = healthy; then
    break
  fi
  if [[ "$attempt" = 40 ]]; then echo 'Component healthcheck did not become healthy.' >&2; false; fi
  sleep 3
done
printf 'release_verified=%s\nsource_verified=%s\nrollback_available=rollback/env-%s\n' "$digest" "$source_sha" "$stamp"
