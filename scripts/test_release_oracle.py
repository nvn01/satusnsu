"""Contracts for remote builds, immutable versions and component rollback."""
import argparse
import importlib.util
import json
from pathlib import Path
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
                    imageId=IMAGE, imageConfigDigest=IMAGE, registryDigest=DIGEST, state='published')

    def test_client_rejects_shell_and_mutable_inputs(self):
        base = dict(version='0.10.60', source=SHA, host='100.100.20.2', user='root')
        client.validate(argparse.Namespace(**base))
        for key, value in [('version', 'latest'), ('source', 'HEAD'), ('host', 'x; whoami'), ('user', 'root && x')]:
            with self.subTest(key=key), self.assertRaises(ValueError):
                client.validate(argparse.Namespace(**(base | {key: value})))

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
    @patch.object(worker, 'manifest', return_value=DIGEST)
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
        config = 'sha256:' + 'd' * 64
        run.return_value = json.dumps({'config': {'digest': config}})
        with tempfile.TemporaryDirectory() as directory:
            receipt = self.receipt() | {'state': 'built', 'imageConfigDigest': config}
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
