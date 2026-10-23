"""Fixed read-only host collector; never executes a submitted command or SQL.

Invoke from the approved host timer after deployment setup. Output is an atomic
small receipt mounted read-only into the API. No Docker socket is required.
"""
import argparse
import datetime as dt
import json
import os
from pathlib import Path
import shutil


def collect(stack: Path, output: Path):
    memory = next(int(line.split()[1]) * 1024 for line in Path('/proc/meminfo').read_text().splitlines() if line.startswith('MemAvailable:'))
    receipt = {'schema': 'satusnsu-host-v1', 'observedAt': dt.datetime.now(dt.timezone.utc).isoformat(),
               'freeDiskBytes': shutil.disk_usage(stack).free, 'availableMemoryBytes': memory,
               'release': None, 'backup': None}
    # Only a fixed public subset of existing structured receipts is forwarded.
    for kind, name in [('release', 'admin-release-receipt.json'), ('backup', 'admin-backup-receipt.json')]:
        path = stack / name
        if path.is_file() and not path.is_symlink() and path.stat().st_size <= 16384:
            try:
                value = json.loads(path.read_text())
                if isinstance(value, dict):
                    receipt[kind] = {k: v for k, v in value.items() if k in ('version', 'component', 'status', 'verifiedAt', 'observedAt') and isinstance(v, str) and len(v) <= 96}
            except (ValueError, OSError):
                pass
    output.parent.mkdir(mode=0o755, parents=True, exist_ok=True)
    if output.is_symlink():
        raise RuntimeError('Receipt path must not be a symlink')
    temp = output.with_suffix('.tmp')
    with temp.open('w') as stream:
        json.dump(receipt, stream, separators=(',', ':'))
        stream.flush()
        os.fsync(stream.fileno())
    temp.chmod(0o644)
    temp.replace(output)


if __name__ == '__main__':
    parser = argparse.ArgumentParser()
    parser.add_argument('--stack', type=Path, default=Path('/docker/satusnsu-preview'))
    parser.add_argument('--output', type=Path, default=Path('/docker/satusnsu-preview/host-observations/host.json'))
    args = parser.parse_args()
    collect(args.stack.resolve(strict=True), args.output.absolute())
