#!/usr/bin/env bash
set -euo pipefail
umask 077

stack=/docker/satusnsu-preview
backup_dir="$stack/backups/admin-data"
mkdir -p "$backup_dir"
chmod 700 "$backup_dir"

# Share the release/publication inode; never replace the lock file.
exec 9>>"$stack/.local-release.lock"
flock -w 900 9
python3 - "$stack" <<'PY'
from pathlib import Path
import shutil, sys
available = next(int(line.split()[1]) * 1024 for line in Path('/proc/meminfo').read_text().splitlines() if line.startswith('MemAvailable:'))
if shutil.disk_usage(sys.argv[1]).free < 2 * 1024**3 or available < 1024**3:
    raise SystemExit('Verified backup postponed: host capacity below reserve')
PY

target="$backup_dir/admin-$(date -u +%Y%m%dT%H%M%SZ).dump"
temporary="$(mktemp "$backup_dir/.pending-XXXXXXXX.dump")"
trap 'rm -f -- "$temporary"' EXIT
docker compose --env-file "$stack/.env" -f "$stack/compose.yml" exec -T postgres \
  sh -ec 'pg_dump -Fc -Z6 --no-owner --no-acl -U "$POSTGRES_USER" -d "$POSTGRES_DB"' > "$temporary"
test -s "$temporary"
test ! -e "$target"
mv -- "$temporary" "$target"
bash "$stack/ops/verify-preview-backup.sh" "$target" "$stack/.env" "$stack/compose.yml"
sha256sum "$target" > "$target.sha256"

# Retain the latest seven verified backups owned by this job only.
python3 - "$backup_dir" <<'PY'
from pathlib import Path
import re, sys
root = Path(sys.argv[1]).resolve(strict=True)
if root != Path('/docker/satusnsu-preview/backups/admin-data'):
    raise SystemExit('Unexpected backup directory')
verified = sorted(p for p in root.iterdir() if re.fullmatch(r'admin-\d{8}T\d{6}Z\.dump', p.name) and p.is_file() and not p.is_symlink() and p.with_suffix('.dump.sha256').is_file() and not p.with_suffix('.dump.sha256').is_symlink())
for path in verified[:-7]:
    path.unlink()
    path.with_suffix('.dump.sha256').unlink()
print('Verified backup retained; available copies:', min(len(verified), 7))
PY
