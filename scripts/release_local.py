"""Verify/build locally, publish immutable images and deploy to Oracle without Actions."""
from __future__ import annotations

import argparse
import datetime as dt
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import tarfile
import time

ROOT = Path(__file__).resolve().parents[1]
APPLICATIONS = {
    'main-portal': ('apps/main-portal', 'main-portal-web'),
    'backend': ('backend', 'backend'),
    'lab-massa': ('apps/lab-massa', 'lab-massa-web'),
}
REPOSITORY = 'novn01/satusnsu'
DIGEST = re.compile(r'^sha256:[0-9a-f]{64}$')


def validate_inputs(args):
    if not re.fullmatch(r'\d+\.\d+\.\d+', args.version):
        raise ValueError('Version must be an immutable X.Y.Z release.')
    if args.source and not re.fullmatch(r'[0-9a-f]{40}', args.source):
        raise ValueError('Source must be a full lowercase Git SHA.')
    if not re.fullmatch(r'[a-zA-Z0-9][a-zA-Z0-9.-]*', args.host):
        raise ValueError('Invalid SSH host.')
    if not re.fullmatch(r'[a-z_][a-z0-9_-]*', args.user):
        raise ValueError('Invalid SSH user.')
    platforms = args.platform.split(',')
    if 'linux/arm64' not in platforms or any(p not in ('linux/arm64', 'linux/amd64') for p in platforms):
        raise ValueError('Platforms must include linux/arm64 for Oracle.')


def manifest_digest(reference, optional=False):
    result = subprocess.run(['docker', 'buildx', 'imagetools', 'inspect', reference,
                             '--format', '{{json .Manifest.Digest}}'],
                            capture_output=True, text=True, check=False)
    if result.returncode:
        if optional and re.search(r'manifest unknown|not found|no such manifest', result.stderr, re.I):
            return None
        raise RuntimeError(f'Cannot inspect {reference}: {result.stderr.strip()}')
    value = json.loads(result.stdout)
    if not isinstance(value, str) or not DIGEST.fullmatch(value):
        raise RuntimeError(f'Invalid registry digest for {reference}.')
    return value


def require_same_digest(expected, actual, context):
    if not DIGEST.fullmatch(expected or '') or actual != expected:
        raise RuntimeError(f'{context}: manifest differs from the verified build.')


def wait_for_digest(reference, expected):
    # Registry tag publication can lag behind a successful push. Only retry
    # absence; authentication, transport errors and wrong digests still fail.
    for attempt in range(20):
        actual = manifest_digest(reference, optional=True)
        if actual is not None:
            require_same_digest(expected, actual, 'Published manifest')
            return
        if attempt < 19:
            time.sleep(3)
    raise RuntimeError(f'Published tag did not become visible: {reference}.')


def save_receipt(path, receipt):
    path.write_text(json.dumps(receipt, indent=2) + '\n', encoding='utf-8')


def run_logged(command, cwd, log_path):
    print(f'Running {log_path.name}', flush=True)
    with log_path.open('w', encoding='utf-8') as stream:
        result = subprocess.run(command, cwd=cwd, stdout=stream, stderr=subprocess.STDOUT, check=False)
    if result.returncode:
        raise RuntimeError(f'Command failed ({result.returncode}); see {log_path}.')


def npm_command():
    node = shutil.which('node')
    if not node:
        raise RuntimeError('Node.js is required for frontend verification.')
    executable = Path(node).resolve()
    candidates = [executable.parent / 'node_modules/npm/bin/npm-cli.js',
                  executable.parent.parent / 'lib/node_modules/npm/bin/npm-cli.js']
    for candidate in candidates:
        if candidate.is_file():
            return [str(executable), str(candidate)]
    npm = shutil.which('npm')
    if not npm:
        raise RuntimeError('npm is required for frontend verification.')
    return [npm]


def build(args, receipt, receipt_path, evidence):
    if receipt.get('digest'):
        if not receipt.get('checksPassed'):
            raise RuntimeError('Existing build receipt has no successful verification.')
        require_same_digest(receipt['digest'], manifest_digest(receipt['candidate']), 'Resume candidate')
        return
    if manifest_digest(receipt['candidate'], optional=True):
        raise RuntimeError('Candidate exists without a verified local receipt; use a new commit.')
    if manifest_digest(receipt['target'], optional=True):
        raise RuntimeError('Production version already exists; choose a new patch version.')
    subprocess.run(['docker', 'info', '--format', '{{.Architecture}}'], check=True)
    snapshot = evidence / 'source'
    if snapshot.exists():
        raise RuntimeError(f'Unfinished source snapshot exists at {snapshot}; preserve it for diagnosis.')
    snapshot.mkdir()
    archive = evidence / 'source.tar'
    subprocess.run(['git', 'archive', '--format=tar', f'--output={archive}', receipt['source']], cwd=ROOT, check=True)
    try:
        with tarfile.open(archive) as source_tar:
            source_tar.extractall(snapshot, filter='data')
        archive.unlink()
        context = snapshot / APPLICATIONS[args.application][0]
        checks = []
        if args.application == 'backend':
            for name, command in [('go-test', ['go', 'test', './...']), ('go-vet', ['go', 'vet', './...'])]:
                run_logged(command, context, evidence / f'{name}.log')
                checks.append(name)
        else:
            npm = npm_command()
            run_logged(npm + ['ci', '--no-audit', '--no-fund'], context, evidence / 'npm-ci.log')
            run_logged(npm + ['run', 'check'], context, evidence / 'frontend-check.log')
            checks.append('npm run check (lint/typecheck/tests where configured)')
        metadata = evidence / 'build-metadata.json'
        command = ['docker', 'buildx', 'build', '--platform', args.platform, '--progress', 'plain',
                   '--file', str(context / 'Dockerfile'), '--tag', receipt['candidate'],
                   '--label', f'org.opencontainers.image.revision={receipt["source"]}',
                   '--label', f'org.opencontainers.image.version={args.version}',
                   '--metadata-file', str(metadata), '--push', str(context)]
        run_logged(command, snapshot, evidence / 'image-build.log')
        digest = json.loads(metadata.read_text(encoding='utf-8'))['containerimage.digest']
        wait_for_digest(receipt['candidate'], digest)
        receipt.update(digest=digest, checks=checks, checksPassed=True, state='built',
                       builtAt=dt.datetime.now(dt.timezone.utc).isoformat())
        save_receipt(receipt_path, receipt)
    finally:
        # Only remove this invocation's exact snapshot directory, never its parent.
        if snapshot.resolve().parent != evidence.resolve() or snapshot.is_symlink():
            raise RuntimeError('Refusing to remove a source snapshot outside its release folder.')
        shutil.rmtree(snapshot)


def promote(receipt, receipt_path, evidence):
    if not receipt.get('checksPassed') or not receipt.get('digest'):
        raise RuntimeError('Promotion requires a successful local build receipt.')
    digest = receipt['digest']
    require_same_digest(digest, manifest_digest(receipt['candidate']), 'Candidate before promotion')
    existing = manifest_digest(receipt['target'], optional=True)
    if existing:
        require_same_digest(digest, existing, 'Existing immutable version')
    else:
        run_logged(['docker', 'buildx', 'imagetools', 'create', '--tag', receipt['target'],
                    f'{REPOSITORY}@{digest}'], ROOT, evidence / 'promotion.log')
    wait_for_digest(receipt['target'], digest)
    receipt.update(state='promoted', promotedAt=dt.datetime.now(dt.timezone.utc).isoformat())
    save_receipt(receipt_path, receipt)


def deploy(args, receipt, receipt_path, evidence):
    if receipt.get('state') not in ('promoted', 'deployed'):
        raise RuntimeError('Deploy requires a promoted local receipt.')
    require_same_digest(receipt['digest'], manifest_digest(receipt['target']), 'Version before deployment')
    remote = f'{args.user}@{args.host}'
    folder = f'/docker/satusnsu-preview/releases/local-{args.application}-{args.version}-{receipt["source"]}'
    ssh = ['ssh', '-o', 'BatchMode=yes', '-o', 'ConnectTimeout=10', remote]
    subprocess.run(ssh + [f'mkdir -p {folder} && chmod 700 {folder}'], check=True)
    # Upload deployment files from the same reviewed commit as the image.
    paths = ['compose.ui-preview.yml', 'scripts/update-version.sh', 'scripts/verify-preview-backup.sh',
             'scripts/deploy-oracle.sh', 'scripts/deploy-local-release.sh']
    upload = evidence / 'deploy-files'
    upload.mkdir(exist_ok=True)
    for path in paths:
        data = subprocess.run(['git', 'show', f'{receipt["source"]}:{path}'], cwd=ROOT,
                              capture_output=True, check=True).stdout
        local = upload / Path(path).name
        local.write_bytes(data.replace(b'\r\n', b'\n'))
        subprocess.run(['scp', '-o', 'BatchMode=yes', str(local), f'{remote}:{folder}/'], check=True)
    command = f'bash {folder}/deploy-local-release.sh {args.application} {args.version} {receipt["digest"]} {receipt["source"]}'
    run_logged(ssh + [command], ROOT, evidence / 'deployment.log')
    text = (evidence / 'deployment.log').read_text(encoding='utf-8')
    if f'release_verified={receipt["digest"]}' not in text:
        raise RuntimeError('Deployment returned without exact-runtime verification.')
    receipt.update(state='deployed', deployedAt=dt.datetime.now(dt.timezone.utc).isoformat(),
                   productionHost=args.host, remoteReleaseFolder=folder)
    save_receipt(receipt_path, receipt)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('mode', choices=('plan', 'build', 'promote', 'deploy', 'release'))
    parser.add_argument('--application', required=True, choices=APPLICATIONS)
    parser.add_argument('--version', required=True)
    parser.add_argument('--source')
    parser.add_argument('--platform', default='linux/arm64')
    parser.add_argument('--host', default='100.100.20.2')
    parser.add_argument('--user', default='root')
    parser.add_argument('--evidence-dir', type=Path)
    args = parser.parse_args()
    validate_inputs(args)
    source = subprocess.run(['git', 'rev-parse', '--verify', f'{args.source or "HEAD"}^{{commit}}'],
                            cwd=ROOT, capture_output=True, text=True, check=True).stdout.strip()
    component = APPLICATIONS[args.application][1]
    receipt = dict(application=args.application, version=args.version, source=source,
                   platform=args.platform, candidate=f'{REPOSITORY}:{component}-local-git-{source}',
                   target=f'{REPOSITORY}:{component}-{args.version}', state='planned')
    if args.mode == 'plan':
        print(json.dumps(receipt, indent=2))
        return
    dirty = subprocess.run(['git', 'status', '--porcelain'], cwd=ROOT,
                           capture_output=True, text=True, check=True).stdout.strip()
    if dirty:
        raise RuntimeError('Commit reviewed changes before release; the working tree must be clean.')
    evidence = args.evidence_dir or Path(os.environ.get('LOCALAPPDATA', str(Path.home() / '.cache'))) / 'SatuSNSU/releases' / f'{args.application}-{args.version}-{source[:12]}'
    evidence = evidence.resolve()
    if evidence == ROOT or ROOT in evidence.parents:
        raise ValueError('Store release logs outside the application repository.')
    evidence.mkdir(parents=True, exist_ok=True)
    receipt_path = evidence / 'release.json'
    if receipt_path.exists():
        old = json.loads(receipt_path.read_text(encoding='utf-8'))
        for key in ('application', 'version', 'source', 'platform', 'candidate', 'target'):
            if old.get(key) != receipt[key]:
                raise ValueError(f'Receipt mismatch: {key}.')
        receipt = old
    else:
        save_receipt(receipt_path, receipt)
    receipt['releaseToolSource'] = subprocess.run(['git', 'rev-parse', 'HEAD'], cwd=ROOT,
                                                 capture_output=True, text=True, check=True).stdout.strip()
    save_receipt(receipt_path, receipt)
    print(f'Release receipt: {receipt_path}', flush=True)
    if args.mode in ('build', 'release'):
        build(args, receipt, receipt_path, evidence)
    if args.mode in ('promote', 'release'):
        promote(receipt, receipt_path, evidence)
    if args.mode in ('deploy', 'release'):
        deploy(args, receipt, receipt_path, evidence)
    print(json.dumps(receipt, indent=2))


if __name__ == '__main__':
    main()
