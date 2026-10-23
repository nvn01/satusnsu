#!/usr/bin/env bash
set -euo pipefail

backup="${1:?backup path required}"
env_file="${2:-.env}"
compose_file="${3:-compose.yml}"
test -s "$backup"

sql='SELECT concat_ws(chr(124), (SELECT count(*) FROM permohonan_layanan), (SELECT count(*) FROM aktivitas_layanan), (SELECT count(*) FROM "_prisma_migrations"))'
live_counts="$(docker compose --env-file "$env_file" -f "$compose_file" exec -T postgres \
  sh -c 'psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -Atqc "$1"' sh "$sql")"

restore_container="satusnsu-restore-check-$$"
restore_volume="satusnsu-restore-check-$$"
cleanup() {
  docker rm -f "$restore_container" >/dev/null 2>&1 || true
  docker volume rm "$restore_volume" >/dev/null 2>&1 || true
}
trap cleanup EXIT

docker volume create "$restore_volume" > /dev/null
docker run -d --name "$restore_container" --network none \
  --cpus 0.5 --memory 768m --memory-swap 768m --pids-limit 128 \
  -v "$restore_volume:/var/lib/postgresql/data" \
  -e POSTGRES_HOST_AUTH_METHOD=trust postgres:16-alpine > /dev/null

ready=false
for attempt in $(seq 1 30); do
  if docker logs "$restore_container" 2>&1 | grep -q 'PostgreSQL init process complete; ready for start up.' &&
    docker exec "$restore_container" psql -U postgres -d postgres -Atqc 'SELECT 1' > /dev/null 2>&1; then
    ready=true
    break
  fi
  sleep 1
done

test "$ready" = true

docker exec -i "$restore_container" pg_restore --no-owner --no-acl \
  -U postgres -d postgres < "$backup"
restored_counts="$(docker exec "$restore_container" psql -U postgres -d postgres -Atqc "$sql")"

test "$restored_counts" = "$live_counts"

python3 - "$env_file" <<'PY'
import datetime as dt
import json
from pathlib import Path
import sys
target = Path(sys.argv[1]).resolve().parent / 'admin-backup-receipt.json'
temp = target.with_suffix('.tmp')
temp.write_text(json.dumps({'status': 'verified', 'verifiedAt': dt.datetime.now(dt.timezone.utc).isoformat()}))
temp.chmod(0o644)
temp.replace(target)
PY

printf 'backup_restore=passed permohonan|aktivitas|migrations=%s\n' "$restored_counts"
