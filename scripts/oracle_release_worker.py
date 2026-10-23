"""Server-side, component-scoped checks, native builds, publication and rollback."""
from __future__ import annotations

import argparse
import datetime as dt
try:
    import fcntl
except ImportError:  # Allow validation/contract tests on the Windows client.
    fcntl = None
import hashlib
import json
from pathlib import Path
import platform
import re
import shutil
import subprocess
import time

STACK = Path('/docker/satusnsu-preview')
BUILDER = 'satusnsu-oracle'
REPOSITORY = 'novn01/satusnsu'
APPLICATIONS = {
    'main-portal': ('apps/main-portal', 'main-portal-web', 'data-web', 'MAIN_PORTAL_WEB_VERSION'),
    'backend': ('backend', 'backend', 'satusnsu-api', 'BACKEND_VERSION'),
}
DIGEST = re.compile(r'sha256:[0-9a-f]{64}')
NODE_IMAGE = 'public.ecr.aws/docker/library/node@sha256:ad1aedbcc1b0575074a91ac146d6956476c1f9985994810e4ee02efd932a68fd'


def now():
    return dt.datetime.now(dt.timezone.utc).isoformat()


def run(arguments, *, cwd=None, log=None):
    if log:
        print(f'Running {log.name}', flush=True)
        with log.open('w') as stream:
            subprocess.run(arguments, cwd=cwd, stdout=stream, stderr=subprocess.STDOUT, check=True)
        return log.read_text()
    return subprocess.run(arguments, cwd=cwd, capture_output=True, text=True, check=True).stdout.strip()


def save(folder, receipt):
    temporary = folder / 'release.json.tmp'
    temporary.write_text(json.dumps(receipt, indent=2) + '\n')
    temporary.replace(folder / 'release.json')


def image(reference):
    return json.loads(run(['docker', 'image', 'inspect', reference]))[0]


def manifest(reference, optional=False):
    result = subprocess.run(['docker', 'buildx', 'imagetools', 'inspect', reference,
                             '--format', '{{json .Manifest.Digest}}'], capture_output=True, text=True)
    if result.returncode:
        if optional and re.search(r'manifest unknown|not found|no such manifest', result.stderr, re.I):
            return None
        raise RuntimeError(f'Registry lookup failed for {reference}: {result.stderr.strip()}')
    value = json.loads(result.stdout)
    if not isinstance(value, str) or not DIGEST.fullmatch(value):
        raise RuntimeError('Invalid registry manifest digest.')
    return value


def capacity():
    free = shutil.disk_usage(STACK).free
    available = next(int(line.split()[1]) * 1024 for line in Path('/proc/meminfo').read_text().splitlines() if line.startswith('MemAvailable:'))
    if free < 8 * 1024**3 or available < 3500 * 1024**2:
        raise RuntimeError('Build needs 8 GiB free disk and 3500 MiB available RAM; production was not changed.')
    return dict(freeDiskBytes=free, availableMemoryBytes=available)


def ensure_builder(source):
    result = subprocess.run(['docker', 'buildx', 'inspect', BUILDER], capture_output=True, text=True)
    if result.returncode:
        run(['docker', 'buildx', 'create', '--name', BUILDER, '--driver', 'docker-container',
             '--buildkitd-config', str(source / 'scripts/oracle-buildkitd.toml'),
             '--driver-opt', 'image=moby/buildkit:v0.31.1',
             '--driver-opt', 'memory=3g', '--driver-opt', 'memory-swap=3g',
             '--driver-opt', 'cpu-period=100000', '--driver-opt', 'cpu-quota=70000',
             '--driver-opt', 'restart-policy=no'])
    run(['docker', 'buildx', 'inspect', BUILDER, '--bootstrap'])
    settings = json.loads(run(['docker', 'inspect', f'buildx_buildkit_{BUILDER}0']))[0]['HostConfig']
    if (settings['Memory'], settings['MemorySwap'], settings['CpuPeriod'], settings['CpuQuota']) != (3 * 1024**3, 3 * 1024**3, 100000, 70000):
        raise RuntimeError('Dedicated builder resource limits differ from the reviewed configuration.')


def require_image(receipt):
    built = image(receipt['candidate'])
    if (built['Id'] != receipt.get('imageId') or built['Architecture'] != 'arm64' or
            built['Config'].get('Labels', {}).get('org.opencontainers.image.revision') != receipt['source']):
        raise RuntimeError('Verified local image/source/architecture no longer matches the receipt.')
    if not receipt.get('checksPassed'):
        raise RuntimeError('Image has no successful checks receipt.')
    return built


def build(folder, source, receipt):
    if receipt.get('checksPassed'):
        require_image(receipt)
        print('Reusing the verified native image.', flush=True)
        return
    # Registry availability is checked at publication. A local candidate build
    # never overwrites a production version, even during a registry outage.
    receipt['capacityBeforeBuild'] = capacity()
    save(folder, receipt)
    ensure_builder(source)
    verification = folder / 'verification-source'
    # This exact disposable copy is the only directory removed by the worker.
    if verification.exists():
        if verification.is_symlink() or verification.resolve().parent != folder.resolve():
            raise RuntimeError('Unsafe verification workspace.')
        shutil.rmtree(verification)
    shutil.copytree(source, verification, symlinks=True)
    app_path = APPLICATIONS[receipt['application']][0]
    name = f'satusnsu-check-{receipt["application"]}-{receipt["source"][:12]}'
    base = ['docker', 'run', '--rm', '--name', name, '--cpus', '0.7', '--memory', '3g',
            '--memory-swap', '3g', '--pids-limit', '512',
            '--mount', f'type=bind,src={verification},dst=/workspace',
            '--workdir', '/workspace/' + app_path]
    if receipt['application'] == 'backend':
        command = base + ['-e', 'GOMAXPROCS=1', '-e', 'GOFLAGS=-p=1', 'golang:1.27.1-alpine',
                          'sh', '-ec', 'go test ./... && go vet ./...']
        checks = ['go test ./...', 'go vet ./...']
    else:
        command = base + ['-e', 'NEXT_TELEMETRY_DISABLED=1', NODE_IMAGE,
                          'sh', '-ec', 'npm ci --no-audit --no-fund && npm run check']
        checks = ['npm ci', 'npm run check (lint/typecheck/tests as configured)']
    try:
        run(command, log=folder / 'checks.log')
    finally:
        shutil.rmtree(verification)
    capacity()
    context = source / app_path
    run(['docker', 'buildx', 'build', '--builder', BUILDER, '--platform', 'linux/arm64',
         '--progress', 'plain', '--provenance=false', '--load',
         '--label', 'org.opencontainers.image.revision=' + receipt['source'],
         '--label', 'org.opencontainers.image.version=' + receipt['version'],
         '--metadata-file', str(folder / 'build-metadata.json'),
         '--tag', receipt['candidate'], str(context)], log=folder / 'image-build.log')
    built = image(receipt['candidate'])
    metadata = json.loads((folder / 'build-metadata.json').read_text())
    manifest_digest = metadata['containerimage.digest']
    if not DIGEST.fullmatch(manifest_digest) or built.get('Descriptor', {}).get('digest') != manifest_digest:
        raise RuntimeError('Loaded image descriptor differs from the completed build manifest.')
    # OCI --load metadata does not always include a config digest. Compare the
    # complete manifest, which binds the config and every layer, instead.
    receipt.update(imageId=built['Id'], buildManifestDigest=manifest_digest,
                   checks=checks, checksPassed=True, state='built', builtAt=now())
    require_image(receipt)
    promote_local(receipt)
    save(folder, receipt)


def promote_local(receipt):
    """Assign a server-owned fixed version without trusting a remote mutable tag."""
    result = subprocess.run(['docker', 'image', 'inspect', receipt['target']], capture_output=True, text=True)
    if result.returncode == 0:
        if json.loads(result.stdout)[0]['Id'] != receipt['imageId']:
            raise RuntimeError('Existing immutable Oracle version contains a different image.')
    elif 'No such image' not in result.stderr:
        raise RuntimeError('Cannot inspect the local production version: ' + result.stderr.strip())
    run(['docker', 'tag', receipt['candidate'], receipt['target']])


def publish(folder, receipt):
    require_image(receipt)
    promote_local(receipt)
    existing = manifest(receipt['target'], optional=True)
    if existing:
        # Compare full content identity, not source labels or store-dependent IDs.
        if existing != receipt.get('registryDigest', receipt['buildManifestDigest']):
            raise RuntimeError('Existing immutable version contains a different image.')
        digest = existing
    else:
        run(['docker', 'tag', receipt['candidate'], receipt['target']])
        output = run(['docker', 'push', receipt['target']], log=folder / 'publication.log')
        matches = re.findall(r'digest: (sha256:[0-9a-f]{64})', output)
        if not matches:
            raise RuntimeError('Push did not return an image manifest digest.')
        digest = matches[-1]
    receipt.update(registryDigest=digest)
    save(folder, receipt)
    for attempt in range(20):
        actual = manifest(receipt['target'], optional=True)
        if actual is not None:
            if actual != digest:
                raise RuntimeError('Published version has a different registry digest.')
            break
        if attempt == 19:
            raise RuntimeError('Published version is still absent from the registry.')
        time.sleep(3)
    # Ensure the local version tag exists even when publication was resumed.
    run(['docker', 'tag', receipt['candidate'], receipt['target']])
    receipt.update(state='deployed' if receipt['state'] == 'deployed' else 'published',
                   registryBackup='published', publishedAt=now())
    receipt.pop('registryBackupError', None)
    save(folder, receipt)


def compose(*arguments):
    return run(['docker', 'compose', '--env-file', str(STACK / '.env'), '-f', str(STACK / 'compose.yml'), *arguments], cwd=STACK)


def container(service):
    return json.loads(run(['docker', 'inspect', 'satusnsu-preview-' + service + '-1']))[0]


def verify_runtime(service, image_id):
    for attempt in range(40):
        current = container(service)
        if current['Image'] != image_id:
            raise RuntimeError('Running image differs from the verified native build.')
        if current['State'].get('Health', {}).get('Status') == 'healthy':
            break
        if attempt == 39:
            raise RuntimeError('Selected component did not become healthy.')
        time.sleep(3)
    run(['docker', 'exec', 'satusnsu-preview-satusnsu-api-1', 'wget', '-qO-', 'http://127.0.0.1:8080/readyz'])
    for port in (3100,):
        run(['curl', '--max-time', '10', '-fsS', f'http://127.0.0.1:{port}/healthz'])
        status = run(['curl', '--max-time', '10', '-s', '-o', '/dev/null', '-w', '%{http_code}', f'http://127.0.0.1:{port}/api/auth/me'])
        if status != '401':
            raise RuntimeError('Anonymous authentication boundary changed.')


def deploy(folder, source, receipt):
    require_image(receipt)
    if receipt.get('state') not in ('built', 'published', 'deployed'):
        raise RuntimeError('Deploy requires a checked native image.')
    promote_local(receipt)
    if image(receipt['target'])['Id'] != receipt['imageId']:
        raise RuntimeError('Local production tag differs from the checked image.')
    _, _, service, key = APPLICATIONS[receipt['application']]
    if receipt['state'] == 'deployed':
        verify_runtime(service, receipt['imageId'])
        return
    previous = container(service)['Image']
    protected = {name: container(name)['Id'] for name in ('postgres', 'data-web', 'satusnsu-api') if name != service}
    rollback = folder / 'rollback'
    rollback.mkdir(mode=0o700, exist_ok=True)
    shutil.copyfile(STACK / '.env', rollback / 'env')
    (rollback / 'env').chmod(0o600)
    shutil.copyfile(STACK / 'compose.yml', rollback / 'compose.yml')
    receipt.update(previousImageId=previous, rollbackFolder=str(rollback))
    save(folder, receipt)
    try:
        shutil.copyfile(source / 'compose.ui-preview.yml', STACK / 'compose.yml')
        run(['bash', str(source / 'scripts/update-version.sh'), str(STACK / '.env'), key, 'oracle-' + receipt['version']])
        # The built and published local image is used directly: no registry pull,
        # no rebuild, no dependency recreation and no migration profile.
        print('Updating only ' + service + ' from the verified local image.', flush=True)
        compose('up', '-d', '--no-deps', '--force-recreate', '--pull', 'never', service)
        verify_runtime(service, receipt['imageId'])
        if any(container(name)['Id'] != identity for name, identity in protected.items()):
            raise RuntimeError('An unrelated Satu SNSU service was recreated.')
    except Exception:
        print('Deployment failed; restoring previous component and config.', flush=True)
        shutil.copyfile(rollback / 'env', STACK / '.env')
        shutil.copyfile(rollback / 'compose.yml', STACK / 'compose.yml')
        try:
            compose('up', '-d', '--no-deps', '--force-recreate', '--pull', 'never', service)
            verify_runtime(service, previous)
            receipt['rollbackRestored'] = True
        except Exception as error:
            receipt['rollbackRestored'] = False
            receipt['rollbackError'] = str(error)
        save(folder, receipt)
        raise
    receipt.update(state='deployed', deployedAt=now(), runtimeImageId=container(service)['Image'])
    save(folder, receipt)
    # A small public receipt is read by Admin Data's read-only host collector.
    # Keep source paths, credentials and private deployment logs out of it.
    status_path = STACK / 'admin-release-receipt.json'
    status_temp = status_path.with_suffix('.tmp')
    status_temp.write_text(json.dumps({'component': receipt['application'], 'version': receipt['version'],
                                       'status': 'verified', 'verifiedAt': receipt['deployedAt']}))
    status_temp.chmod(0o644)
    status_temp.replace(status_path)
    print('release_verified=' + receipt['imageId'], flush=True)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('mode', choices=('build', 'publish', 'deploy', 'release'))
    parser.add_argument('--application', required=True, choices=APPLICATIONS)
    parser.add_argument('--version', required=True)
    parser.add_argument('--source', required=True)
    parser.add_argument('--archive-sha256', required=True)
    args = parser.parse_args()
    if not re.fullmatch(r'[0-9]+\.[0-9]+\.[0-9]+', args.version) or not re.fullmatch(r'[0-9a-f]{40}', args.source) or not re.fullmatch(r'[0-9a-f]{64}', args.archive_sha256):
        raise ValueError('Invalid release identity.')
    if fcntl is None or platform.machine() not in ('aarch64', 'arm64'):
        raise RuntimeError('This worker only builds natively on Oracle ARM64.')
    source = Path(__file__).resolve().parents[1]
    folder = source.parent
    expected = STACK / 'releases' / f'oracle-{args.application}-{args.version}-{args.source[:12]}'
    if folder != expected or source.is_symlink() or folder.is_symlink():
        raise RuntimeError('Worker must run from its isolated Oracle release folder.')
    if hashlib.sha256((folder / 'source-upload.tar.gz').read_bytes()).hexdigest() != args.archive_sha256:
        raise RuntimeError('Source archive checksum mismatch.')
    lock = (STACK / '.local-release.lock').open('a')
    try:
        fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
    except BlockingIOError:
        raise RuntimeError('Another production build/release holds the shared lock.') from None
    if container('postgres')['Config']['Labels'].get('com.docker.compose.project') != 'satusnsu-preview':
        raise RuntimeError('Unexpected production PostgreSQL project.')
    component = APPLICATIONS[args.application][1]
    receipt = dict(application=args.application, version=args.version, source=args.source,
                   archiveSha256=args.archive_sha256, platform='linux/arm64', buildHost=platform.node(),
                   candidate=f'{REPOSITORY}:{component}-oracle-{args.version}-{args.source[:12]}',
                   target=f'{REPOSITORY}:{component}-oracle-{args.version}', state='planned', startedAt=now())
    if (folder / 'release.json').exists():
        old = json.loads((folder / 'release.json').read_text())
        for key in ('application', 'version', 'source', 'archiveSha256', 'platform', 'candidate', 'target'):
            if receipt[key] != old.get(key):
                raise RuntimeError('Existing release receipt mismatch: ' + key)
        receipt = old
    receipt.update(lastRunSucceeded=False, lastMode=args.mode)
    save(folder, receipt)
    try:
        if args.mode in ('build', 'release'):
            build(folder, source, receipt)
        if args.mode == 'publish':
            publish(folder, receipt)
        if args.mode in ('deploy', 'release'):
            deploy(folder, source, receipt)
        if args.mode == 'release':
            # Registry backup is useful but a registry outage must not prevent
            # using the checked image already built on this production server.
            try:
                publish(folder, receipt)
            except Exception as error:
                receipt.update(registryBackup='pending', registryBackupError=str(error))
                save(folder, receipt)
                print('registry_backup=pending (deployment is healthy; retry publish later)', flush=True)
    except Exception as error:
        receipt.update(lastError=str(error), failedAt=now())
        save(folder, receipt)
        raise
    finally:
        # Stop only our disposable check container and dedicated builder.
        subprocess.run(['docker', 'rm', '-f', f'satusnsu-check-{args.application}-{args.source[:12]}'], capture_output=True)
        subprocess.run(['docker', 'buildx', 'stop', BUILDER], capture_output=True)
    receipt.update(lastRunSucceeded=True, finishedAt=now())
    receipt.pop('lastError', None)
    save(folder, receipt)
    print(json.dumps(receipt, indent=2), flush=True)


if __name__ == '__main__':
    main()
