"""Expand only the verified Oracle ext4 root; never delete, format or restart."""
import argparse
import base64
from contextlib import contextmanager
from datetime import datetime, timezone
import fcntl
import hashlib
import json
import os
from pathlib import Path
import re
import shlex
import stat
import subprocess
import sys
import time
import urllib.request

ROOT=Path('/docker/satusnsu-preview')
DISK='/dev/sda'
PARTITION='/dev/sda1'
GPT_ID='40668321-C325-4128-84B8-00A030D93C06'
PARTITION_ID='D57F2F3A-E9F2-433D-9E65-888136C094E8'
CONTAINERS=('satusnsu-preview-postgres-1','satusnsu-preview-satusnsu-api-1','satusnsu-preview-data-web-1')

class StorageError(Exception): pass
def require(ok,message):
    if not ok: raise StorageError(message)
def command(arguments,allowed=(0,),timeout=60):
    result=subprocess.run(arguments,capture_output=True,text=True,encoding='utf-8',timeout=timeout,check=False)
    require(result.returncode in allowed,'Command failed: '+arguments[0])
    return result
def ocid(value,kind):
    return isinstance(value,str) and bool(re.fullmatch(r'ocid1\.'+kind+r'\.oc1\.[A-Za-z0-9._-]{8,400}',value))
def validate_context(context):
    require(context.get('mode') in ('inspect','expand','backup','verify-backup'),'Unknown storage operation')
    require(ocid(context.get('instance'),'instance'),'Exact instance OCID required')
    require(ocid(context.get('volume'),'bootvolume'),'Exact boot volume OCID required')
    require(type(context.get('start')) is int and context['start']==206848,'Unexpected root partition start')
    require(type(context.get('bytes')) is int and context['bytes']==107374182400,'Only the reviewed 100 GiB target is supported')
    require(isinstance(context.get('source'),str) and re.fullmatch('[a-f0-9]{40}',context['source']),'Full deployed source SHA required')
    if context['mode']!='inspect':
        require(ocid(context.get('backup'),'bootvolumebackup'),'Provider-verified full backup OCID required')
    if context['mode']=='verify-backup':
        require(isinstance(context.get('backupFile'),str) and re.fullmatch(r'before-inventory-links-\d{8}T\d{12}Z\.dump',context['backupFile']),'Exact inventory backup filename required')

def instance_id():
    request=urllib.request.Request('http://169.254.169.254/opc/v2/instance/',headers={'Authorization':'Bearer Oracle'})
    opener=urllib.request.build_opener(urllib.request.ProxyHandler({}))
    with opener.open(request,timeout=5) as response: return json.load(response)['id']
def table():
    return json.loads(command(['sfdisk','--json',DISK]).stdout)['partitiontable']
def disk_bytes(device): return int(command(['blockdev','--getsize64',device]).stdout.strip())
def filesystem_bytes():
    values={}
    for line in command(['tune2fs','-l',PARTITION]).stdout.splitlines():
        key,separator,value=line.partition(':')
        if separator and key in ('Block count','Block size'): values[key]=int(value.strip())
    require(len(values)==2,'Filesystem size metadata unavailable')
    return values['Block count']*values['Block size']
def backup_manifest():
    result={}
    for directory,subdirs,files in os.walk(ROOT/'backups',followlinks=False):
        subdirs[:]=[name for name in subdirs if not (Path(directory)/name).is_symlink()]
        for name in files:
            path=Path(directory)/name
            item=path.lstat()
            require(stat.S_ISREG(item.st_mode),'Unexpected non-regular backup entry')
            result[str(path.relative_to(ROOT/'backups'))]=dict(bytes=item.st_size,mtime=item.st_mtime_ns,inode=item.st_ino)
    require(bool(result),'Existing backup inventory is empty')
    return result
def runtime(source):
    items=json.loads(command(['docker','inspect',*CONTAINERS]).stdout)
    result={}
    for item in items:
        require(item['State']['Running'] and item['State'].get('Health',{}).get('Status')=='healthy','Production service is not healthy')
        result[item['Name']]=dict(id=item['Id'],image=item['Image'],reference=item['Config']['Image'])
        if item['Name']=='/satusnsu-preview-data-web-1':
            require(item['Config']['Labels'].get('org.opencontainers.image.revision')==source,'Deployed application source changed')
    require(set(result)=={'/'+name for name in CONTAINERS},'Unexpected production container set')
    return result
def validate_layout(value,start):
    require(value.get('label')=='gpt' and value.get('device')==DISK and value.get('sectorsize')==512,'Unexpected disk partitioning')
    require(value.get('id','').upper()==GPT_ID,'Unexpected GPT identity')
    parts=value['partitions']
    require(len(parts)==2 and {p['node'] for p in parts}=={PARTITION,'/dev/sda15'},'Unexpected partitions')
    root=next(p for p in parts if p['node']==PARTITION)
    require(root['start']==start and root['size']>0,'Root partition identity changed')
    require(root['type'].upper()=='0FC63DAF-8483-4772-8E79-3D69D8477DE4','Root is not a Linux filesystem partition')
    require(root.get('uuid','').upper()==PARTITION_ID,'Unexpected root partition UUID')
    efi=next(p for p in parts if p['node']=='/dev/sda15')
    require(efi['start']==2048 and efi['size']==202753 and efi['type'].upper()=='C12A7328-F81F-11D2-BA4B-00A0C93EC93B','EFI partition identity changed')
    require(efi['start']+efi['size']<=root['start'],'Partitions overlap')
    require(root['start']+root['size']==max(p['start']+p['size'] for p in parts),'Root is not the final partition')
    return root
def compare_layout(before,after,start):
    old=validate_layout(before,start); new=validate_layout(after,start)
    require(before['id']==after['id'],'GPT identity changed')
    require({k:v for k,v in old.items() if k!='size'}=={k:v for k,v in new.items() if k!='size'},'Root partition fields changed')
    require(new['size']>=old['size'],'Root partition shrank')
    require([p for p in before['partitions'] if p['node']!=PARTITION]==[p for p in after['partitions'] if p['node']!=PARTITION],'Non-root partition changed')
def assert_backups_preserved(before,after):
    require(all(after.get(name)==value for name,value in before.items()),'An existing backup changed or disappeared')

def validate_target_partition(value,kernel_bytes,target,start):
    root=validate_layout(value,start)
    require(kernel_bytes==root['size']*512,'Kernel partition size differs from GPT')
    require(target//512-2048<=root['start']+root['size']<=target//512-33,'Root partition did not reach the target disk boundary')

@contextmanager
def release_lock():
    # Open the existing inode without creating, replacing or truncating it.
    fd=os.open(ROOT/'.local-release.lock',os.O_RDONLY|os.O_NOFOLLOW)
    try:
        require(stat.S_ISREG(os.fstat(fd).st_mode),'Release lock is not a regular file')
        try:
            fcntl.flock(fd,fcntl.LOCK_EX|fcntl.LOCK_NB)
        except BlockingIOError as error:
            raise StorageError('Another backup or release holds the production lock') from error
        yield
    finally:
        os.close(fd)
def snapshot(source):
    mount=command(['findmnt','--noheadings','--output','SOURCE,FSTYPE','--target','/']).stdout.split()
    require(mount==[PARTITION,'ext4'],'Root is not the expected ext4 partition')
    usage=os.statvfs('/')
    return dict(table=table(),diskBytes=disk_bytes(DISK),partitionBytes=disk_bytes(PARTITION),filesystemBytes=filesystem_bytes(),
        filesystemUUID=command(['blkid','-s','UUID','-o','value',PARTITION]).stdout.strip(),
        availableBytes=usage.f_bavail*usage.f_frsize,totalBytes=usage.f_blocks*usage.f_frsize,
        runtime=runtime(source),backups=backup_manifest(),volumes=sorted(command(['docker','volume','ls','--quiet']).stdout.splitlines()))
def write_new(path,value):
    with path.open('x',encoding='utf-8') as stream: json.dump(value,stream,indent=2); stream.write('\n')
    path.chmod(0o600)

def verify_database_archive(backup):
    require(not backup.is_symlink() and stat.S_ISREG(backup.stat().st_mode) and backup.stat().st_size>1000000,'Expected regular database dump is unavailable')
    with backup.open('rb') as source:
        require(source.read(5)==b'PGDMP','Backup is not a PostgreSQL custom dump')
    # subprocess inherits the raw descriptor, not the BufferedReader position.
    # Reopen after checking the header so pg_restore starts at raw offset zero.
    with backup.open('rb') as source:
        listed=subprocess.run(['docker','exec','-i',CONTAINERS[0],'pg_restore','--list'],stdin=source,capture_output=True,timeout=60,check=False)
    digest=hashlib.sha256()
    with backup.open('rb') as stream:
        for chunk in iter(lambda:stream.read(1024*1024),b''): digest.update(chunk)
    return dict(passed=listed.returncode==0 and b'TABLE DATA' in listed.stdout,bytes=backup.stat().st_size,sha256=digest.hexdigest(),
        archiveCheck=dict(returncode=listed.returncode,stderr=listed.stderr.decode('utf-8',errors='replace')[:2000],
            tocBytes=len(listed.stdout),tocHeader=listed.stdout[:2000].decode('utf-8',errors='replace')),toc=listed.stdout)

def database_backup(context,before):
    """Create one verified dump without invoking the host's rotating backup job."""
    require(before['diskBytes']==context['bytes'],'Complete capacity expansion before backing up')
    validate_target_partition(before['table'],before['partitionBytes'],context['bytes'],context['start'])
    require(before['availableBytes']>=2*1024**3,'Not enough space for a fresh database backup')
    stamp=datetime.now(timezone.utc).strftime('%Y%m%dT%H%M%S%fZ')
    receipt=ROOT/'releases'/('inventory-backup-'+stamp)
    receipt.mkdir(mode=0o700)
    backup=ROOT/'backups'/('before-inventory-links-'+stamp+'.dump')
    result=dict(passed=False,mode='backup',receipt=str(receipt),backup=str(backup),before=before,dataDeletes=0)
    write_new(receipt/'before.json',before)
    try:
        with backup.open('xb') as output:
            backup.chmod(0o600)
            dumped=subprocess.run(['docker','exec',CONTAINERS[0],'sh','-ec','exec pg_dump -Fc --no-owner --no-acl -U "$POSTGRES_USER" -d "$POSTGRES_DB"'],
                stdout=output,stderr=subprocess.PIPE,timeout=300,check=False)
        require(dumped.returncode==0 and backup.stat().st_size>1000000,'Database dump failed; retained file is not verified')
        verified=verify_database_archive(backup)
        result['archiveCheck']=verified['archiveCheck']
        require(verified['passed'],'Backup table-of-contents verification failed')
        toc=receipt/'backup-toc.txt'
        with toc.open('xb') as stream: stream.write(verified['toc'])
        toc.chmod(0o600)
        checksum=backup.with_suffix('.dump.sha256')
        with checksum.open('x',encoding='ascii') as stream: stream.write(verified['sha256']+'  '+backup.name+'\n')
        checksum.chmod(0o600)
        after=snapshot(context['source'])
        assert_backups_preserved(before['backups'],after['backups'])
        require(after['runtime']==before['runtime'] and after['volumes']==before['volumes'],'Runtime or volumes changed during backup')
        result.update(passed=True,bytes=verified['bytes'],sha256=verified['sha256'],tocEntries=len(verified['toc'].splitlines()),
            preservedBackupFiles=len(before['backups']),after=after)
        write_new(receipt/'result.json',result)
    except Exception as error:
        result['failure']=str(error) if isinstance(error,StorageError) else type(error).__name__
        write_new(receipt/'failure.json',result)
    return result
def remote(context):
    validate_context(context)
    require(instance_id()==context['instance'],'Connected to the wrong Oracle instance')
    with release_lock():
        return remote_locked(context)

def remote_locked(context):
    before=snapshot(context['source'])
    validate_layout(before['table'],context['start'])
    require(before['diskBytes'] in (50010783744,context['bytes']),'Unexpected disk size')
    require(before['filesystemBytes']<=before['partitionBytes'],'Filesystem exceeds its partition')
    require(bool(before['filesystemUUID']),'Filesystem UUID is unavailable')
    result=dict(passed=False,mode=context['mode'],instance=context['instance'],bootVolume=context['volume'],
        providerVerifiedBackup=context.get('backup'),backupVerification='Verified by the operator through OCI before dispatch; not independently queried on the guest',before=before,operations=[],dataDeletes=0)
    if context['mode']=='inspect':
        result.update(passed=True,readOnly=True)
        return result
    if context['mode']=='backup':
        return database_backup(context,before)
    if context['mode']=='verify-backup':
        backup=ROOT/'backups'/context['backupFile']
        verified=verify_database_archive(backup)
        verified.pop('toc')
        after=snapshot(context['source'])
        assert_backups_preserved(before['backups'],after['backups'])
        require(before['runtime']==after['runtime'] and before['volumes']==after['volumes'],'Runtime or volumes changed during verification')
        return dict(mode='verify-backup',readOnly=True,backup=str(backup),before=before,after=after,dataDeletes=0,**verified)
    # All capacity writes follow the exact identity/layout/backup preconditions.
    stamp=datetime.now(timezone.utc).strftime('%Y%m%dT%H%M%S%fZ')
    receipt=ROOT/'releases'/('capacity-'+stamp)
    receipt.mkdir(mode=0o700)
    write_new(receipt/'before.json',before)
    backup=ROOT/'backups'/('before-capacity-'+stamp+'.sfdisk')
    with backup.open('x',encoding='utf-8') as stream: stream.write(command(['sfdisk','--dump',DISK]).stdout)
    backup.chmod(0o600)
    result.update(receipt=str(receipt),partitionBackup=str(backup))
    try:
        command(['dd','if='+DISK,'of=/dev/null','iflag=direct','bs=512','count=1','status=none'])
        with Path('/sys/class/block/sda/device/rescan').open('w') as stream: stream.write('1\n')
        result['operations'].append('Rescan the existing disk')
        for attempt in range(15):
            if disk_bytes(DISK)==context['bytes']: break
            time.sleep(1)
        require(disk_bytes(DISK)==context['bytes'],'Kernel has not observed the provisioned volume size')
        dry=command(['growpart','--dry-run',DISK,'1'],allowed=(0,1))
        if dry.returncode==1:
            require('NOCHANGE:' in dry.stdout+dry.stderr,'Partition dry-run failed')
            current=validate_layout(table(),context['start'])
            require(current['start']+current['size']>=context['bytes']//512-2048,'Partition cannot reach the target size')
        else:
            require('CHANGE:' in dry.stdout+dry.stderr,'Partition dry-run did not report a growth')
            command(['growpart',DISK,'1'])
            result['operations'].append('Grow only partition 1')
        current=table()
        compare_layout(before['table'],current,context['start'])
        validate_target_partition(current,disk_bytes(PARTITION),context['bytes'],context['start'])
        require(disk_bytes(PARTITION)>=before['partitionBytes'],'Partition size decreased')
        require(disk_bytes(PARTITION)<=context['bytes'],'Partition exceeds the disk')
        require(filesystem_bytes()<=disk_bytes(PARTITION),'Filesystem would shrink')
        command(['resize2fs',PARTITION],timeout=180)
        result['operations'].append('Grow ext4 to the enlarged partition, with no explicit size argument')
        after=snapshot(context['source'])
        compare_layout(before['table'],after['table'],context['start'])
        validate_target_partition(after['table'],after['partitionBytes'],context['bytes'],context['start'])
        require(after['diskBytes']==context['bytes'],'Disk size changed during expansion')
        require(after['filesystemUUID']==before['filesystemUUID'],'Filesystem UUID changed')
        require(after['filesystemBytes']>=before['filesystemBytes'],'Filesystem shrank')
        require(0<=after['partitionBytes']-after['filesystemBytes']<4096,'Filesystem did not fill the partition')
        require(after['availableBytes']>=10*1024**3,'Expected capacity headroom was not recovered')
        require(after['runtime']==before['runtime'],'Production containers or images changed')
        require(after['volumes']==before['volumes'],'Docker volume inventory changed')
        assert_backups_preserved(before['backups'],after['backups'])
        write_new(receipt/'after.json',after)
        result.update(passed=True,after=after,preservedBackupFiles=len(before['backups']),spaceGainBytes=after['availableBytes']-before['availableBytes'])
        write_new(receipt/'result.json',result)
        return result
    except Exception as error:
        result['failure']=str(error) if isinstance(error,StorageError) else type(error).__name__
        write_new(receipt/'failure.json',result)
        return result

def main():
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--remote-config')
    parser.add_argument('--mode',choices=('inspect','expand','backup','verify-backup'),default='inspect')
    parser.add_argument('--backup-file',default='')
    parser.add_argument('--expected-instance')
    parser.add_argument('--boot-volume')
    parser.add_argument('--verified-backup',default='')
    parser.add_argument('--partition-start',type=int,default=206848)
    parser.add_argument('--target-bytes',type=int,default=107374182400)
    parser.add_argument('--source-sha')
    parser.add_argument('--host')
    parser.add_argument('--user')
    parser.add_argument('--output',default='storage-expansion.json')
    args=parser.parse_args()
    if args.remote_config:
        context=json.loads(base64.b64decode(args.remote_config,validate=True))
        evidence=remote(context)
        print(json.dumps(evidence))
        if not evidence['passed']: sys.exit(1)
        return
    require(os.environ.get('GITHUB_ACTIONS')=='true','Run guest maintenance through GitHub Actions')
    require(args.host=='100.100.20.2' and args.user=='root','Only the existing Oracle Tailnet target is supported')
    context=dict(mode=args.mode,instance=args.expected_instance,volume=args.boot_volume,backup=args.verified_backup,start=args.partition_start,bytes=args.target_bytes,source=args.source_sha,backupFile=args.backup_file)
    validate_context(context)
    encoded=base64.b64encode(json.dumps(context).encode()).decode('ascii')
    remote_command=shlex.join(['python3','-','--remote-config',encoded])
    result=subprocess.run(['ssh','-T','-o','BatchMode=yes','-o','ConnectTimeout=15','-o','StrictHostKeyChecking=yes','root@100.100.20.2',remote_command],
        input=Path(__file__).read_text(encoding='utf-8'),capture_output=True,text=True,encoding='utf-8',timeout=600,check=False)
    try:
        evidence=json.loads(result.stdout)
    except ValueError:
        evidence=dict(passed=False,mode=args.mode,failure='Guest returned no receipt; preflight or connection failed')
    evidence.update(workflowSource=os.environ.get('GITHUB_SHA'),workflowRun=os.environ.get('GITHUB_RUN_ID'))
    write_new(Path(args.output),evidence)
    require(result.returncode==0 and evidence.get('passed') and evidence.get('mode')==args.mode,'Guest capacity operation failed; inspect the artifact and server receipt before retrying')
    print(json.dumps(dict(passed=True,mode=args.mode,artifact=args.output,dataDeletes=0)))

if __name__=='__main__':
    try: main()
    except (StorageError,OSError,ValueError,KeyError,subprocess.TimeoutExpired) as error:
        print('Storage operation failed: '+(str(error) if isinstance(error,StorageError) else type(error).__name__),file=sys.stderr)
        sys.exit(1)
