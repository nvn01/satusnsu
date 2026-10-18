"""Safety contracts for local release validation and manifest promotion."""
import argparse
import importlib.util
from pathlib import Path
import unittest
from unittest.mock import patch
import subprocess

spec = importlib.util.spec_from_file_location('release_local', Path(__file__).with_name('release_local.py'))
release = importlib.util.module_from_spec(spec)
spec.loader.exec_module(release)


class ReleaseTests(unittest.TestCase):
    def args(self, **updates):
        values = dict(version='0.10.57', source='a' * 40, host='100.100.20.2', user='root', platform='linux/arm64')
        values.update(updates)
        return argparse.Namespace(**values)

    def test_oracle_requires_arm64(self):
        with self.assertRaises(ValueError):
            release.validate_inputs(self.args(platform='linux/amd64'))
        release.validate_inputs(self.args(platform='linux/amd64,linux/arm64'))

    def test_rejects_unversioned_or_shell_inputs(self):
        for updates in ({'version':'latest'}, {'source':'main'}, {'host':'host; whoami'}, {'user':'root && echo'}):
            with self.subTest(updates=updates), self.assertRaises(ValueError):
                release.validate_inputs(self.args(**updates))

    def test_digest_mismatch_stops_promotion(self):
        with self.assertRaises(RuntimeError):
            release.require_same_digest('sha256:' + 'a' * 64, 'sha256:' + 'b' * 64, 'test')

    @patch.object(release.subprocess, 'run')
    def test_only_missing_manifest_is_optional(self, run):
        run.return_value = subprocess.CompletedProcess([], 1, '', 'manifest unknown')
        self.assertIsNone(release.manifest_digest('example', optional=True))
        for error in ('unauthorized: access denied', 'network timeout'):
            run.return_value = subprocess.CompletedProcess([], 1, '', error)
            with self.assertRaises(RuntimeError):
                release.manifest_digest('example', optional=True)

    @patch.object(release, 'manifest_digest')
    def test_existing_version_cannot_be_overwritten(self, digest):
        digest.side_effect = ['sha256:' + 'a' * 64, 'sha256:' + 'b' * 64]
        with self.assertRaises(RuntimeError):
            release.promote(dict(checksPassed=True, digest='sha256:' + 'a' * 64, candidate='c', target='t'), None, None)

    def test_unverified_receipt_cannot_be_promoted(self):
        with self.assertRaises(RuntimeError):
            release.promote(dict(digest='sha256:' + 'a' * 64), None, None)

    @patch.object(release.time, 'sleep')
    @patch.object(release, 'manifest_digest')
    def test_newly_published_tag_can_become_visible(self, digest, sleep):
        expected = 'sha256:' + 'a' * 64
        digest.side_effect = [None, expected]
        release.wait_for_digest('new-tag', expected)
        sleep.assert_called_once_with(3)

    @patch.object(release.time, 'sleep')
    @patch.object(release, 'manifest_digest')
    def test_published_digest_mismatch_is_not_retried(self, digest, sleep):
        digest.return_value = 'sha256:' + 'b' * 64
        with self.assertRaises(RuntimeError):
            release.wait_for_digest('new-tag', 'sha256:' + 'a' * 64)
        sleep.assert_not_called()

    @patch.object(release.time, 'sleep')
    @patch.object(release, 'manifest_digest', return_value=None)
    def test_missing_published_tag_has_bounded_wait(self, digest, sleep):
        with self.assertRaises(RuntimeError):
            release.wait_for_digest('new-tag', 'sha256:' + 'a' * 64)
        self.assertEqual(digest.call_count, 20)
        self.assertEqual(sleep.call_count, 19)


if __name__ == '__main__':
    unittest.main()
