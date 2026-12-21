"""Historical build path only. Current releases follow docs/github-oracle-release.md."""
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
APPLICATIONS = ('main-portal', 'backend')


def validate(args):
    for value, pattern, description in (
        (args.version, r'[0-9]+\.[0-9]+\.[0-9]+', 'immutable X.Y.Z version'),
        (args.source or 'a' * 40, r'[0-9a-f]{40}', 'full Git SHA'),
        (args.host, r'[a-zA-Z0-9][a-zA-Z0-9.-]*', 'SSH host'),
        (args.user, r'[a-z_][a-z0-9_-]*', 'SSH user'),
    ):
        if not re.fullmatch(pattern, value):
            raise ValueError('Invalid ' + description)
    identity = getattr(args, 'identity_file', None)
    if identity is not None and not identity.is_file():
        raise ValueError('SSH identity file does not exist.')


def git(*arguments):
    return subprocess.run(['git', *arguments], cwd=ROOT, capture_output=True, text=True, check=True).stdout.strip()


class OracleConnection:
    """Keep the private key local; elevate only the remote release commands."""

    def __init__(self, args):
        self.remote = f'{args.user}@{args.host}'
        self.sudo = getattr(args, 'sudo', False)
        self.options = ['-o', 'BatchMode=yes', '-o', 'ConnectTimeout=10',
                        '-o', 'StrictHostKeyChecking=yes']
        identity = getattr(args, 'identity_file', None)
        if identity is not None:
            self.options += ['-i', str(identity.resolve()), '-o', 'IdentitiesOnly=yes']

    def command(self, command):
        if self.sudo:
            command = shlex.join(['sudo', '-n', 'sh', '-c', command])
        return ['ssh', *self.options, self.remote, command]

    def run(self, command, **kwargs):
        return subprocess.run(self.command(command), check=True, **kwargs)

    def upload(self, archive, folder):
        target = folder + '/source-upload.tar.gz'
        if self.sudo:
            # SCP cannot elevate on the receiver. Stream directly into the
            # root-owned 0700 release folder, without a public staging copy or
            # changing ownership of existing receipts/configuration snapshots.
            with archive.open('rb') as source:
                self.run('umask 077; cat > ' + shlex.quote(target), stdin=source)
        else:
            subprocess.run(['scp', *self.options, str(archive),
                            f'{self.remote}:{target}'], check=True)

    def receipt(self, folder, target):
        source = folder + '/release.json'
        if self.sudo:
            result = self.run('cat ' + shlex.quote(source), capture_output=True,
                              text=True, encoding='utf-8')
            target.write_text(result.stdout, encoding='utf-8')
        else:
            subprocess.run(['scp', '-q', *self.options, f'{self.remote}:{source}',
                            str(target)], check=True)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('mode', choices=('plan', 'build', 'publish', 'deploy', 'release', 'status'))
    parser.add_argument('--application', required=True, choices=APPLICATIONS)
    parser.add_argument('--version', required=True)
    parser.add_argument('--source')
    parser.add_argument('--host', default='100.100.20.2')
    parser.add_argument('--user', default='root')
    parser.add_argument('--identity-file', type=Path,
                        help='Existing local SSH identity; never uploaded.')
    parser.add_argument('--sudo', action='store_true',
                        help='Use non-interactive sudo for remote release commands.')
    parser.add_argument('--evidence-dir', type=Path)
    args = parser.parse_args()
    validate(args)
    source = git('rev-parse', '--verify', f'{args.source or "HEAD"}^{{commit}}')
    folder = f'/docker/satusnsu-preview/releases/oracle-{args.application}-{args.version}-{source[:12]}'
    plan = dict(application=args.application, version=args.version, source=source,
                buildHost=args.host, platform='linux/arm64', remoteFolder=folder,
                sshUser=args.user, remoteSudo=args.sudo,
                flow='Oracle checks -> native build -> same local image deploy -> registry backup')
    if args.mode == 'plan':
        print(json.dumps(plan, indent=2))
        return
    connection = OracleConnection(args)
    if args.mode == 'status':
        connection.run('cat ' + shlex.quote(folder + '/release.json'))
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
    connection.run(f'mkdir -p {shlex.quote(folder)} && chmod 700 {shlex.quote(folder)}')
    connection.upload(archive, folder)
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
        connection.run(command)
    finally:
        # systemd owns the job: disconnecting this laptop does not stop the build.
        connection.receipt(folder, evidence / 'release.json')
    receipt = json.loads((evidence / 'release.json').read_text(encoding='utf-8'))
    if any(receipt.get(key) != value for key, value in (
        ('application', args.application), ('version', args.version), ('source', source),
        ('archiveSha256', checksum), ('lastMode', args.mode), ('lastRunSucceeded', True),
    )):
        raise RuntimeError(f'Oracle release incomplete/failed; inspect {folder}/runner.log and receipt.')
    print(f'Receipt: {evidence / "release.json"}')


if __name__ == '__main__':
    main()
