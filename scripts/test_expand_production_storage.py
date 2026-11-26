"""Storage maintenance guard tests; no disk, cloud, Docker or network access."""
import copy
from contextlib import nullcontext
import importlib.util
import os
from pathlib import Path
import tempfile
from types import SimpleNamespace
import unittest
from unittest.mock import patch

spec=importlib.util.spec_from_file_location('storage',Path(__file__).with_name('expand-production-storage.py'))
storage=importlib.util.module_from_spec(spec)
spec.loader.exec_module(storage)

def context(mode='expand'):
    return dict(mode=mode,instance='ocid1.instance.oc1.test.abcdefgh',volume='ocid1.bootvolume.oc1.test.abcdefgh',
        backup='ocid1.bootvolumebackup.oc1.test.abcdefgh',start=206848,bytes=107374182400,source='a'*40)

def layout(grown=False):
    return dict(label='gpt',device='/dev/sda',id=storage.GPT_ID,sectorsize=512,
        partitions=[dict(node='/dev/sda1',start=206848,size=(209508319 if grown else 97470431),
            type='0FC63DAF-8483-4772-8E79-3D69D8477DE4',uuid=storage.PARTITION_ID),
            dict(node='/dev/sda15',start=2048,size=202753,type='C12A7328-F81F-11D2-BA4B-00A0C93EC93B',uuid='unchanged-efi')])

def snapshot(grown=False):
    partition=layout(grown)['partitions'][0]['size']*512
    return dict(table=layout(grown),diskBytes=(107374182400 if grown else 50010783744),
        partitionBytes=partition,filesystemBytes=partition-partition%4096,filesystemUUID='original-filesystem',
        availableBytes=(53*1024**3 if grown else 250*1024**2),totalBytes=partition,
        runtime={'web':dict(id='same-id',image='same-image')},
        backups={'before.dump':dict(bytes=477713904,mtime=123,inode=456)},volumes=['original-data'])

class StorageGuards(unittest.TestCase):
    def setUp(self):
        mock=patch.object(storage,'release_lock',side_effect=nullcontext)
        mock.start(); self.addCleanup(mock.stop)

    def test_preflight_rejects_unreviewed_targets(self):
        for field,value in [('mode','delete'),('instance','wrong'),('volume','wrong'),('backup',''),
            ('start',2048),('bytes',200*1024**3),('source','short')]:
            with self.subTest(field=field),patch.object(storage,'snapshot') as inspect:
                args=context(); args[field]=value
                with self.assertRaises(storage.StorageError): storage.remote(args)
                inspect.assert_not_called()

    def test_inspect_requires_no_backup_and_is_read_only(self):
        args=context('inspect'); args['backup']=''
        with patch.object(storage,'instance_id',return_value=args['instance']),patch.object(storage,'snapshot',return_value=snapshot()),\
            patch.object(storage,'command') as command,patch.object(storage,'write_new') as write,patch.object(Path,'mkdir') as mkdir:
            result=storage.remote(args)
            self.assertTrue(result['passed'] and result['readOnly'])
            command.assert_not_called(); write.assert_not_called(); mkdir.assert_not_called()

    def test_wrong_instance_prevents_inspection(self):
        with patch.object(storage,'instance_id',return_value='different'),patch.object(storage,'snapshot') as inspect:
            with self.assertRaises(storage.StorageError): storage.remote(context())
            inspect.assert_not_called()

    def test_layout_identity_and_efi_guards(self):
        for field in ['gpt','root','efi-start','efi-size','extra','overlap']:
            candidate=layout()
            if field=='gpt': candidate['id']='different'
            elif field=='root': candidate['partitions'][0]['uuid']='different'
            elif field=='efi-start': candidate['partitions'][1]['start']=4096
            elif field=='efi-size': candidate['partitions'][1]['size']+=1
            elif field=='extra': candidate['partitions'].append(copy.deepcopy(candidate['partitions'][0]))
            else: candidate['partitions'][0]['start']=1024
            with self.subTest(field=field),self.assertRaises(storage.StorageError): storage.validate_layout(candidate,206848)

    def test_growth_keeps_gpt_and_efi_and_cannot_shrink(self):
        storage.compare_layout(layout(),layout(True),206848)
        with self.assertRaises(storage.StorageError): storage.compare_layout(layout(True),layout(),206848)
        candidate=layout(True); candidate['partitions'][1]['uuid']='changed'
        with self.assertRaises(storage.StorageError): storage.compare_layout(layout(),candidate,206848)

    def test_existing_backups_must_remain_exact(self):
        before=snapshot()['backups']
        after={**before,'new-partition-backup':dict(bytes=100,mtime=1,inode=2)}
        storage.assert_backups_preserved(before,after)
        for after in [{},{'before.dump':dict(bytes=1,mtime=123,inode=456)}]:
            with self.assertRaises(storage.StorageError): storage.assert_backups_preserved(before,after)

    def run_mock_expansion(self,after=None,rescan_size=107374182400,already_grown=False,dry_failure=False,kernel_partition=None):
        args=context(); before=snapshot(already_grown); after=after or snapshot(True)
        executed=[]
        def command(arguments,**kwargs):
            executed.append(arguments)
            if arguments[:2]==['growpart','--dry-run']:
                return SimpleNamespace(returncode=(1 if already_grown or dry_failure else 0),stdout=('error' if dry_failure else 'NOCHANGE:' if already_grown else 'CHANGE:'),stderr='')
            return SimpleNamespace(returncode=0,stdout='partition-backup',stderr='')
        with tempfile.TemporaryDirectory() as folder:
            root=Path(folder); (root/'releases').mkdir(); (root/'backups').mkdir()
            rescan=root/'rescan'; rescan.touch(); original_open=Path.open
            def path_open(path,*pargs,**kwargs):
                return original_open(rescan if str(path)=='/sys/class/block/sda/device/rescan' else path,*pargs,**kwargs)
            with patch.object(storage,'ROOT',root),patch.object(storage,'instance_id',return_value=args['instance']),\
                patch.object(storage,'snapshot',side_effect=[before,after]),patch.object(storage,'command',side_effect=command),\
                patch.object(storage,'table',return_value=layout(True)),patch.object(storage,'filesystem_bytes',return_value=before['filesystemBytes']),\
                patch.object(storage,'disk_bytes',side_effect=lambda device:rescan_size if device==storage.DISK else kernel_partition if kernel_partition is not None else after['partitionBytes']),\
                patch.object(storage.time,'sleep'),patch.object(Path,'open',path_open):
                result=storage.remote(args)
                receipt=Path(result['receipt'])
                self.assertTrue((receipt/('result.json' if result['passed'] else 'failure.json')).exists())
                self.assertTrue(Path(result['partitionBackup']).exists())
                return result,executed

    def test_full_online_growth_preserves_runtime_volumes_and_backups(self):
        result,commands=self.run_mock_expansion()
        self.assertTrue(result['passed'])
        self.assertEqual(result['preservedBackupFiles'],1)
        self.assertEqual(commands,[['sfdisk','--dump','/dev/sda'],['dd','if=/dev/sda','of=/dev/null','iflag=direct','bs=512','count=1','status=none'],
            ['growpart','--dry-run','/dev/sda','1'],['growpart','/dev/sda','1'],['resize2fs','/dev/sda1']])

    def test_already_grown_partition_does_not_repeat_growpart(self):
        result,commands=self.run_mock_expansion(already_grown=True)
        self.assertTrue(result['passed'])
        self.assertNotIn(['growpart','/dev/sda','1'],commands)

    def test_unobserved_cloud_size_cannot_grow_partition_or_filesystem(self):
        result,commands=self.run_mock_expansion(rescan_size=50010783744)
        self.assertFalse(result['passed'])
        self.assertFalse(any(args[0] in ('growpart','resize2fs') for args in commands))

    def test_failed_dry_run_cannot_grow_partition_or_filesystem(self):
        result,commands=self.run_mock_expansion(dry_failure=True)
        self.assertFalse(result['passed'])
        self.assertNotIn(['growpart','/dev/sda','1'],commands)
        self.assertNotIn(['resize2fs','/dev/sda1'],commands)

    def test_stale_or_partial_kernel_partition_cannot_resize_filesystem(self):
        for size in [snapshot()['partitionBytes'],80*1024**3]:
            with self.subTest(size=size):
                result,commands=self.run_mock_expansion(kernel_partition=size)
                self.assertFalse(result['passed'])
                self.assertNotIn(['resize2fs','/dev/sda1'],commands)

    def test_partial_gpt_growth_fails_target_boundary_guard(self):
        partial=layout(True); partial['partitions'][0]['size']-=10000
        with self.assertRaises(storage.StorageError):
            storage.validate_target_partition(partial,partial['partitions'][0]['size']*512,107374182400,206848)

    def test_changed_backups_runtime_or_volumes_fail_verification(self):
        for field,value in [('backups',{}),('runtime',{}),('volumes',[]),('filesystemUUID','changed'),('availableBytes',1)]:
            after=snapshot(True); after[field]=value
            with self.subTest(field=field):
                result,_=self.run_mock_expansion(after)
                self.assertFalse(result['passed'])

    def test_backup_requires_completed_capacity_and_headroom(self):
        for before in [snapshot(),{**snapshot(True),'availableBytes':1024}]:
            with self.subTest(before=before['diskBytes']),patch.object(storage.subprocess,'run') as run:
                with self.assertRaises(storage.StorageError): storage.database_backup(context('backup'),before)
                run.assert_not_called()

    def test_backup_streams_one_dump_checks_toc_and_preserves_old_files(self):
        before=snapshot(True)
        content=b'PGDMP'+b'x'*1000001
        with tempfile.TemporaryDirectory() as folder:
            root=Path(folder); (root/'releases').mkdir(); (root/'backups').mkdir()
            def run(args,**kwargs):
                if 'pg_restore' in args:
                    # Emulate inheritance of the OS descriptor, not a Python
                    # buffered read that could hide a stale underlying offset.
                    self.assertEqual(os.lseek(kwargs['stdin'].fileno(),0,os.SEEK_CUR),0)
                    self.assertEqual(os.read(kwargs['stdin'].fileno(),5),b'PGDMP')
                    return SimpleNamespace(returncode=0,stdout=b'; PostgreSQL archive\n1; TABLE DATA public inventory\n',stderr=b'')
                self.assertEqual(args[:4],['docker','exec',storage.CONTAINERS[0],'sh'])
                kwargs['stdout'].write(content)
                return SimpleNamespace(returncode=0,stderr=b'')
            with patch.object(storage,'ROOT',root),patch.object(storage.subprocess,'run',side_effect=run) as run_mock,\
                patch.object(storage,'snapshot',return_value=before):
                result=storage.database_backup(context('backup'),before)
                self.assertTrue(result['passed'])
                self.assertEqual(result['dataDeletes'],0)
                self.assertEqual(result['bytes'],len(content))
                self.assertEqual(run_mock.call_count,2)
                self.assertTrue(Path(result['backup']).with_suffix('.dump.sha256').exists())

    def test_failed_dump_remains_visible_and_is_not_marked_verified(self):
        with tempfile.TemporaryDirectory() as folder:
            root=Path(folder); (root/'releases').mkdir(); (root/'backups').mkdir()
            with patch.object(storage,'ROOT',root),patch.object(storage.subprocess,'run',return_value=SimpleNamespace(returncode=1)):
                result=storage.database_backup(context('backup'),snapshot(True))
                self.assertFalse(result['passed'])
                self.assertTrue(Path(result['backup']).exists())
                self.assertTrue((Path(result['receipt'])/'failure.json').exists())
                self.assertFalse(Path(result['backup']).with_suffix('.dump.sha256').exists())

    def test_existing_backup_filename_cannot_escape_backup_directory(self):
        for name in ['../outside.dump','before-inventory-links-20261126T031854076833Z.dump/extra','unrelated.dump']:
            args=context('verify-backup'); args['backupFile']=name
            with self.subTest(name=name),self.assertRaises(storage.StorageError): storage.validate_context(args)

    def test_archive_failure_preserves_bounded_diagnostics(self):
        with tempfile.TemporaryDirectory() as folder:
            backup=Path(folder)/'test.dump'; backup.write_bytes(b'PGDMP'+b'x'*1000001)
            with patch.object(storage.subprocess,'run',return_value=SimpleNamespace(returncode=1,stdout=b'',stderr=b'archive check failed')):
                verified=storage.verify_database_archive(backup)
                self.assertFalse(verified['passed'])
                self.assertEqual(verified['archiveCheck']['stderr'],'archive check failed')
                self.assertTrue(backup.exists())

class LockGuards(unittest.TestCase):
    def test_existing_lock_inode_is_used_without_creating_or_truncating(self):
        with patch.object(storage.os,'open',return_value=9) as opened,\
            patch.object(storage.os,'fstat',return_value=SimpleNamespace(st_mode=0o100600)),\
            patch.object(storage.fcntl,'flock') as flock,patch.object(storage.os,'close') as close:
            with storage.release_lock(): pass
            opened.assert_called_once_with(storage.ROOT/'.local-release.lock',storage.os.O_RDONLY|storage.os.O_NOFOLLOW)
            flock.assert_called_once_with(9,storage.fcntl.LOCK_EX|storage.fcntl.LOCK_NB)
            close.assert_called_once_with(9)

    def test_busy_lock_prevents_any_work_and_closes_handle(self):
        with patch.object(storage.os,'open',return_value=9),\
            patch.object(storage.os,'fstat',return_value=SimpleNamespace(st_mode=0o100600)),\
            patch.object(storage.fcntl,'flock',side_effect=BlockingIOError),patch.object(storage.os,'close') as close:
            with self.assertRaises(storage.StorageError):
                with storage.release_lock(): self.fail('Must not enter while a backup or release is active')
            close.assert_called_once_with(9)

if __name__=='__main__': unittest.main(verbosity=2)
