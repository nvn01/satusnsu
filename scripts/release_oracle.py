"""Send a reviewed source archive to Oracle; all checks/builds run on the server."""
from __future__ import annotations

import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import shlex
import subprocess

ROOT = Path(__file__).resolve().parents[1]
APPLICATIONS = ('main-portal', 'backend', 'lab-massa')


def validate(args):
    for value, pattern, description in (
        (args.version, r'[0-9]+\.[0-9]+\.[0-9]+', 'immutable X.Y.Z version'),
        (args.source or 'a' * 40, r'[0-9a-f]{40}', 'full Git SHA'),
        (args.host, r'[a-zA-Z0-9][a-zA-Z0-9.-]*', 'SSH host'),
        (args.user, r'[a-z_][a-z0-9_-]*', 'SSH user'),
    ):
        if not re.fullmatch(pattern, value):
            raise ValueError('Invalid ' + description)


def git(*arguments):
    return subprocess.run(['git', *arguments], cwd=ROOT, capture_output=True, text=True, check=True).stdout.strip()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('mode', choices=('plan', 'build', 'publish', 'deploy', 'release', 'status'))
    parser.add_argument('--application', required=True, choices=APPLICATIONS)
    parser.add_argument('--version', required=True)
    parser.add_argument('--source')
    parser.add_argument('--host', default='100.100.20.2')
    parser.add_argument('--user', default='root')
    parser.add_argument('--evidence-dir', type=Path)
    args = parser.parse_args()
    validate(args)
    source = git('rev-parse', '--verify', f'{args.source or "HEAD"}^{{commit}}')
    folder = f'/docker/satusnsu-preview/releases/oracle-{args.application}-{args.version}-{source[:12]}'
    plan = dict(application=args.application, version=args.version, source=source,
                buildHost=args.host, platform='linux/arm64', remoteFolder=folder,
                flow='Oracle checks -> native build -> same local image deploy -> registry backup')
    if args.mode == 'plan':
        print(json.dumps(plan, indent=2))
        return
    remote = f'{args.user}@{args.host}'
    ssh = ['ssh', '-o', 'BatchMode=yes', '-o', 'ConnectTimeout=10', remote]
    if args.mode == 'status':
        subprocess.run(ssh + [f'cat {shlex.quote(folder)}/release.json'], check=True)
        return
    if git('status', '--porcelain'):
        raise RuntimeError('Commit reviewed changes first; releases require a clean checkout.')
    evidence = (args.evidence_dir or Path(os.environ.get('LOCALAPPDATA', str(Path.home() / '.cache'))) / 'SatuSNSU/oracle-releases' / f'{args.application}-{args.version}-{source[:12]}').resolve()
    if evidence == ROOT or ROOT in evidence.parents:
        raise ValueError('Keep release evidence outside the application repository.')
    evidence.mkdir(parents=True, exist_ok=True)
    archive = evidence / 'source.tar.gz'
    subprocess.run(['git', 'archive', '--format=tar.gz', f'--output={archive}', source], cwd=ROOT, check=True)
    checksum = hashlib.sha256(archive.read_bytes()).hexdigest()
    subprocess.run(ssh + [f'mkdir -p {folder} && chmod 700 {folder}'], check=True)
    subprocess.run(['scp', '-o', 'BatchMode=yes', str(archive), f'{remote}:{folder}/source-upload.tar.gz'], check=True)
    # Git archive is the only source input; no laptop Docker, npm, Go or runtime
    # environment is needed. The remote worker checks the archive again.
    worker = ['python3', '-u', f'{folder}/source/scripts/oracle_release_worker.py', args.mode,
              '--application', args.application, '--version', args.version, '--source', source,
              '--archive-sha256', checksum]
    unit = f'satusnsu-release-{args.application}-{args.version}-{source[:12]}'
    launch = ['systemd-run', '--quiet', '--collect', '--unit', unit,
              '--property', f'WorkingDirectory={folder}', '--property', 'UMask=0077',
              '--property', f'StandardOutput=append:{folder}/runner.log',
              '--property', f'StandardError=append:{folder}/runner.log', *worker]
    command = (f'set -e; cd {folder} && '
               f"printf '%s\\n' '{checksum}  source-upload.tar.gz' | sha256sum -c - && "
               'mkdir -p source && tar -xzf source-upload.tar.gz --no-same-owner -C source && '
               f'if systemctl is-active --quiet {unit}; then echo "Joining active Oracle release"; '
               f'else {shlex.join(launch)}; fi; '
               f'while systemctl is-active --quiet {unit}; do sleep 3; done')
    print(f'Oracle release folder: {folder}', flush=True)
    try:
        subprocess.run(ssh + [command], check=True)
    finally:
        # systemd owns the job: disconnecting this laptop does not stop the build.
        subprocess.run(['scp', '-q', '-o', 'BatchMode=yes', f'{remote}:{folder}/release.json', str(evidence / 'release.json')], check=False)
    receipt = json.loads((evidence / 'release.json').read_text(encoding='utf-8'))
    if any(receipt.get(key) != value for key, value in (
        ('application', args.application), ('version', args.version), ('source', source),
        ('archiveSha256', checksum), ('lastMode', args.mode), ('lastRunSucceeded', True),
    )):
        raise RuntimeError(f'Oracle release incomplete/failed; inspect {folder}/runner.log and receipt.')
    print(f'Receipt: {evidence / "release.json"}')


if __name__ == '__main__':
    main()
