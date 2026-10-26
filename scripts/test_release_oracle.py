"""Contracts for remote builds, immutable versions and component rollback."""
import argparse
import hashlib
import importlib.util
import json
from pathlib import Path
import shlex
import subprocess
import tempfile
import unittest
from unittest.mock import patch


def load(name, filename):
    spec = importlib.util.spec_from_file_location(name, Path(__file__).with_name(filename))
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


client = load('oracle_client', 'release_oracle.py')
worker = load('oracle_worker', 'oracle_release_worker.py')
SHA = 'a' * 40
IMAGE = 'sha256:' + 'b' * 64
DIGEST = 'sha256:' + 'c' * 64


class OracleReleaseTests(unittest.TestCase):
    def receipt(self):
        return dict(application='main-portal', version='0.10.60', source=SHA,
                    candidate='candidate', target='version', checksPassed=True,
                    imageId=IMAGE, buildManifestDigest=DIGEST, registryDigest=DIGEST, state='published')

    def test_client_rejects_shell_and_mutable_inputs(self):
        base = dict(version='0.10.60', source=SHA, host='100.100.20.2', user='root')
        client.validate(argparse.Namespace(**base))
        for key, value in [('version', 'latest'), ('source', 'HEAD'), ('host', 'x; whoami'), ('user', 'root && x')]:
            with self.subTest(key=key), self.assertRaises(ValueError):
                client.validate(argparse.Namespace(**(base | {key: value})))

    def test_identity_must_be_an_existing_local_file(self):
        args = dict(version='0.10.60', source=SHA, host='168.110.193.14', user='ubuntu')
        with tempfile.TemporaryDirectory() as directory:
            for identity in (Path(directory), Path(directory) / 'missing'):
                with self.subTest(identity=identity), self.assertRaises(ValueError):
                    client.validate(argparse.Namespace(**args, identity_file=identity))
            identity = Path(directory) / 'oracle identity'
            identity.write_text('test fixture')
            client.validate(argparse.Namespace(**args, identity_file=identity))

    def test_public_transport_quotes_sudo_command_and_keeps_identity_local(self):
        identity = Path('oracle identity')
        connection = client.OracleConnection(argparse.Namespace(
            host='168.110.193.14', user='ubuntu', sudo=True, identity_file=identity))
        command = "printf '%s\\n' 'argument with spaces'; cat /private/release.json"
        arguments = connection.command(command)
        self.assertEqual(arguments[-2], 'ubuntu@168.110.193.14')
        self.assertEqual(shlex.split(arguments[-1]), ['sudo', '-n', 'sh', '-c', command])
        for option in ('BatchMode=yes', 'StrictHostKeyChecking=yes', 'IdentitiesOnly=yes'):
            self.assertIn(option, arguments)
        self.assertEqual(arguments[arguments.index('-i') + 1], str(identity.resolve()))
        self.assertNotIn(str(identity), arguments[-1])

    @patch.object(client.subprocess, 'run')
    def test_sudo_upload_streams_into_private_folder_without_scp(self, run):
        connection = client.OracleConnection(argparse.Namespace(
            host='168.110.193.14', user='ubuntu', sudo=True))
        folder = '/docker/satusnsu-preview/releases/test'
        with tempfile.TemporaryDirectory() as directory:
            archive = Path(directory) / 'source.tar.gz'
            archive.write_bytes(b'archive fixture')

            def receive(arguments, **kwargs):
                self.assertEqual(arguments[0], 'ssh')
                self.assertEqual(kwargs['stdin'].read(), b'archive fixture')
                command = shlex.split(arguments[-1])
                self.assertEqual(command[:4], ['sudo', '-n', 'sh', '-c'])
                self.assertEqual(command[4], 'umask 077; cat > ' + folder + '/source-upload.tar.gz')
                return subprocess.CompletedProcess(arguments, 0)

            run.side_effect = receive
            connection.upload(archive, folder)
            self.assertEqual(run.call_count, 1)

    @patch.object(client.subprocess, 'run')
    def test_default_root_transport_preserves_scp_upload(self, run):
        connection = client.OracleConnection(argparse.Namespace(host='100.100.20.2', user='root'))
        connection.upload(Path('source.tar.gz'), '/private/release')
        arguments = run.call_args.args[0]
        self.assertEqual(arguments[0], 'scp')
        self.assertIn('StrictHostKeyChecking=yes', arguments)
        self.assertEqual(arguments[-1], 'root@100.100.20.2:/private/release/source-upload.tar.gz')
        self.assertEqual(connection.command('id -u')[-1], 'id -u')

    @patch.object(client.subprocess, 'run')
    def test_sudo_receipt_is_read_fresh_and_read_failure_is_not_ignored(self, run):
        connection = client.OracleConnection(argparse.Namespace(
            host='168.110.193.14', user='ubuntu', sudo=True))
        with tempfile.TemporaryDirectory() as directory:
            target = Path(directory) / 'release.json'
            target.write_text('{"stale":true}')
            run.side_effect = subprocess.CalledProcessError(1, ['ssh'])
            with self.assertRaises(subprocess.CalledProcessError):
                connection.receipt('/private/release', target)
            self.assertEqual(target.read_text(), '{"stale":true}')
            run.side_effect = None
            run.return_value = subprocess.CompletedProcess([], 0, '{"fresh":true}\n', '')
            connection.receipt('/private/release', target)
            self.assertEqual(json.loads(target.read_text()), {'fresh': True})
            self.assertEqual(shlex.split(run.call_args.args[0][-1]),
                             ['sudo', '-n', 'sh', '-c', 'cat /private/release/release.json'])

    @patch.object(client, 'git', return_value=SHA)
    @patch.object(client.subprocess, 'run')
    def test_status_uses_public_sudo_without_archive_or_scp(self, run, git):
        with patch('sys.argv', ['release_oracle.py', 'status', '--application', 'backend',
                                '--version', '0.10.60', '--host', '168.110.193.14',
                                '--user', 'ubuntu', '--sudo']):
            client.main()
        self.assertEqual(run.call_count, 1)
        command = run.call_args.args[0]
        self.assertEqual(command[-2], 'ubuntu@168.110.193.14')
        self.assertEqual(shlex.split(command[-1]), ['sudo', '-n', 'sh', '-c',
            f'cat /docker/satusnsu-preview/releases/oracle-backend-0.10.60-{SHA[:12]}/release.json'])
        git.assert_called_once()

    @patch.object(client, 'git', side_effect=[SHA, ' M backend/main.go'])
    @patch.object(client.subprocess, 'run')
    def test_public_release_still_requires_clean_checkout(self, run, git):
        with patch('sys.argv', ['release_oracle.py', 'release', '--application', 'backend',
                                '--version', '0.10.60', '--host', '168.110.193.14',
                                '--user', 'ubuntu', '--sudo']):
            with self.assertRaisesRegex(RuntimeError, 'clean checkout'):
                client.main()
        run.assert_not_called()

    @patch.object(client, 'git', side_effect=[SHA, ''])
    @patch.object(client.subprocess, 'run')
    def test_public_release_upload_launch_and_matching_receipt(self, run, git):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            identity = root / 'identity with spaces'
            identity.write_text('test fixture')
            evidence = root / 'evidence'
            uploaded = []

            def execute(arguments, **kwargs):
                if arguments[:2] == ['git', 'archive']:
                    Path(next(x.removeprefix('--output=') for x in arguments if x.startswith('--output='))).write_bytes(b'source fixture')
                    return subprocess.CompletedProcess(arguments, 0)
                self.assertEqual(arguments[0], 'ssh')
                self.assertIn('StrictHostKeyChecking=yes', arguments)
                command = shlex.split(arguments[-1])
                self.assertEqual(command[:4], ['sudo', '-n', 'sh', '-c'])
                if 'stdin' in kwargs:
                    uploaded.append(kwargs['stdin'].read())
                if command[4].startswith('cat '):
                    receipt = dict(application='backend', version='0.10.60', source=SHA,
                        archiveSha256=hashlib.sha256(b'source fixture').hexdigest(),
                        lastMode='release', lastRunSucceeded=True)
                    return subprocess.CompletedProcess(arguments, 0, json.dumps(receipt), '')
                return subprocess.CompletedProcess(arguments, 0)

            run.side_effect = execute
            with patch('sys.argv', ['release_oracle.py', 'release', '--application', 'backend',
                                    '--version', '0.10.60', '--host', '168.110.193.14',
                                    '--user', 'ubuntu', '--sudo', '--identity-file', str(identity),
                                    '--evidence-dir', str(evidence)]):
                client.main()
            self.assertEqual(uploaded, [b'source fixture'])
            self.assertEqual(json.loads((evidence / 'release.json').read_text())['source'], SHA)
            launch = next(shlex.split(c.args[0][-1])[4] for c in run.call_args_list
                          if c.args[0][0] == 'ssh' and 'systemd-run' in c.args[0][-1])
            self.assertIn('sha256sum -c -', launch)
            self.assertIn('systemd-run --quiet --collect', launch)
            self.assertIn('--archive-sha256 ' + hashlib.sha256(b'source fixture').hexdigest(), launch)
            self.assertNotIn('test fixture', launch)

    @patch.object(worker.subprocess, 'run')
    def test_registry_errors_are_not_treated_as_unused_versions(self, run):
        run.return_value = subprocess.CompletedProcess([], 1, '', 'manifest unknown')
        self.assertIsNone(worker.manifest('version', optional=True))
        for error in ('unauthorized', 'network timeout'):
            run.return_value = subprocess.CompletedProcess([], 1, '', error)
            with self.assertRaises(RuntimeError):
                worker.manifest('version', optional=True)

    @patch.object(worker.Path, 'read_text', return_value='MemAvailable: 5000000 kB\n')
    @patch.object(worker.shutil, 'disk_usage')
    def test_low_disk_blocks_build(self, disk, read):
        disk.return_value = argparse.Namespace(free=7 * 1024**3)
        with self.assertRaises(RuntimeError):
            worker.capacity()

    @patch.object(worker.Path, 'read_text', return_value='MemAvailable: 2000000 kB\n')
    @patch.object(worker.shutil, 'disk_usage')
    def test_low_memory_blocks_build(self, disk, read):
        disk.return_value = argparse.Namespace(free=12 * 1024**3)
        with self.assertRaises(RuntimeError):
            worker.capacity()

    @patch.object(worker, 'image')
    def test_resume_rejects_same_source_but_different_image(self, inspect):
        inspect.return_value = {'Id': 'sha256:' + 'd' * 64, 'Architecture': 'arm64',
                                'Config': {'Labels': {'org.opencontainers.image.revision': SHA}}}
        with self.assertRaises(RuntimeError):
            worker.require_image(self.receipt())

    @patch.object(worker, 'image')
    def test_resume_rejects_wrong_architecture_and_unverified_image(self, inspect):
        inspect.return_value = {'Id': IMAGE, 'Architecture': 'amd64',
                                'Config': {'Labels': {'org.opencontainers.image.revision': SHA}}}
        with self.assertRaises(RuntimeError):
            worker.require_image(self.receipt())
        inspect.return_value['Architecture'] = 'arm64'
        with self.assertRaises(RuntimeError):
            worker.require_image(self.receipt() | {'checksPassed': False})

    @patch.object(worker, 'promote_local')
    @patch.object(worker, 'require_image')
    @patch.object(worker, 'manifest', return_value='sha256:' + 'd' * 64)
    @patch.object(worker, 'run', return_value=json.dumps({'config': {'digest': 'sha256:' + 'd' * 64}}))
    def test_publication_refuses_overwriting_another_image(self, run, manifest, require, promote):
        with tempfile.TemporaryDirectory() as directory, self.assertRaises(RuntimeError):
            worker.publish(Path(directory), self.receipt())
        self.assertFalse(any(command[0][0][1] in ('push', 'tag') for command in run.call_args_list))

    @patch.object(worker, 'promote_local')
    @patch.object(worker, 'require_image')
    @patch.object(worker, 'manifest', return_value=DIGEST)
    @patch.object(worker, 'run')
    def test_publication_resumes_identical_config_without_push(self, run, manifest, require, promote):
        run.return_value = ''
        with tempfile.TemporaryDirectory() as directory:
            receipt = self.receipt() | {'state': 'built'}
            worker.publish(Path(directory), receipt)
            self.assertEqual(receipt['state'], 'published')
        self.assertFalse(any(command[0][0][1] == 'push' for command in run.call_args_list))

    @patch.object(worker, 'promote_local')
    @patch.object(worker, 'require_image')
    @patch.object(worker, 'manifest', return_value=DIGEST)
    @patch.object(worker, 'run', return_value=json.dumps({'config': {'digest': IMAGE}}))
    def test_backup_retry_preserves_deployed_state_and_clears_old_error(self, run, manifest, require, promote):
        with tempfile.TemporaryDirectory() as directory:
            receipt = self.receipt() | {'state': 'deployed', 'registryBackupError': 'old timeout'}
            worker.publish(Path(directory), receipt)
            self.assertEqual(receipt['state'], 'deployed')
            self.assertEqual(receipt['registryBackup'], 'published')
            self.assertNotIn('registryBackupError', receipt)

    @patch.object(worker, 'require_image')
    @patch.object(worker, 'manifest', return_value=DIGEST)
    @patch.object(worker, 'image', return_value={'Id': IMAGE})
    @patch.object(worker, 'promote_local')
    def test_deploy_failure_restores_config_and_previous_component(self, promote, inspect, manifest, require):
        with tempfile.TemporaryDirectory() as directory:
            folder = Path(directory)
            stack = folder / 'stack'
            source = folder / 'source'
            stack.mkdir()
            source.mkdir()
            (stack / '.env').write_text('original-env')
            (stack / 'compose.yml').write_text('original-compose')
            (source / 'compose.ui-preview.yml').write_text('new-compose')
            receipt = self.receipt()
            with patch.object(worker, 'STACK', stack), \
                 patch.object(worker, 'container', return_value={'Image': 'previous', 'Id': 'preserved'}), \
                 patch.object(worker, 'run'), patch.object(worker, 'compose') as compose, \
                 patch.object(worker, 'verify_runtime', side_effect=[RuntimeError('health failed'), None]) as verify:
                with self.assertRaisesRegex(RuntimeError, 'health failed'):
                    worker.deploy(folder, source, receipt)
                self.assertEqual((stack / '.env').read_text(), 'original-env')
                self.assertEqual((stack / 'compose.yml').read_text(), 'original-compose')
                self.assertTrue(receipt['rollbackRestored'])
                self.assertEqual(verify.call_args.args, ('data-web', 'previous'))
                self.assertEqual(compose.call_count, 2)
                for call in compose.call_args_list:
                    self.assertEqual(call.args, ('up', '-d', '--no-deps', '--force-recreate', '--pull', 'never', 'data-web'))

    @patch.object(worker, 'require_image')
    def test_deploy_refuses_unchecked_plan(self, require):
        with self.assertRaises(RuntimeError):
            worker.deploy(None, None, self.receipt() | {'state': 'planned'})

    @patch.object(worker.subprocess, 'run')
    def test_local_promotion_refuses_overwriting_other_image(self, run):
        run.return_value = subprocess.CompletedProcess([], 0, json.dumps([{'Id': 'different'}]), '')
        with self.assertRaises(RuntimeError):
            worker.promote_local(self.receipt())


if __name__ == '__main__':
    unittest.main()
