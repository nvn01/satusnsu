"""Read-only production evidence; never deploy, pull, restore, migrate or write DB rows.

The runner streams this reviewed implementation to Python's stdin over Tailnet
SSH. Production receives no script/config files. Only aggregate hashes, counts,
runtime identity and release receipt metadata return to the private CI artifact.
"""

import argparse
import base64
import datetime as dt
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


ROOT = Path("/docker/satusnsu-preview")
COMPONENTS = ("database", "backend", "main-portal-web")
CONTAINERS = (
    "satusnsu-preview-postgres-1",
    "satusnsu-preview-satusnsu-api-1",
    "satusnsu-preview-data-web-1",
)
TABLES = (
    "permohonan_layanan", "aktivitas_layanan", "sparta_identitas_versi",
    "sparta_observasi_monitoring", "sparta_proyeksi_order", "sparta_publikasi",
    "sparta_aktif", "alat_laboratorium", "kalibrasi_alat",
    "rencana_pemeliharaan_lab", "versi_rencana_pemeliharaan_lab", "hak_akses",
    "keanggotaan_laboratorium", "pemetaan_katalog_sublingkup", "_prisma_migrations",
)
DOCUMENT_TABLES = ("dokumen_laboratorium", "versi_dokumen_laboratorium", "dokumen_alat", "lampiran")
MIGRATION = "202611250001_sistu_recalibration_workflow"


class AuditError(Exception):
    pass


def require(condition, message):
    if not condition:
        raise AuditError(message)


def run(command, *, input_text=None, timeout=120):
    # Command output may contain private runtime configuration. Capture it and
    # project explicitly permitted fields; never print stdout/stderr on failure.
    result = subprocess.run(command, input=input_text, text=True, encoding="utf-8",
                            capture_output=True, timeout=timeout, check=False)
    require(result.returncode == 0, "A read-only evidence command failed")
    return result.stdout


def promotion_context(source, version):
    repo = os.environ.get("GITHUB_REPOSITORY", "")
    require(re.fullmatch(r"[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+", repo), "GitHub repository is required")
    repository = json.loads(run(["gh", "api", f"repos/{repo}"]))
    require(repository.get("private") is True, "Aggregate production artifacts require a private repository")
    runs = json.loads(run([
        "gh", "api", f"repos/{repo}/actions/workflows/promote-production.yml/runs?head_sha={source}&status=success&per_page=20",
    ]))["workflow_runs"]
    for candidate in runs:
        if candidate.get("head_sha") != source or candidate.get("conclusion") != "success" or candidate.get("status") != "completed":
            continue
        log = run(["gh", "run", "view", str(candidate["id"]), "--repo", repo, "--log"], timeout=180)
        receipts = re.findall(
            r"deployed=full-stack version=" + re.escape(version)
            + r" backup=([^\s]+) rollback=(rollback/env-(\d{8}T\d{6}Z)) receipt=([^\s]+)", log,
        )
        if not receipts:
            continue
        require(len(set(receipts)) == 1, "Release receipt is ambiguous")
        digests = {}
        for component in COMPONENTS:
            values = set(re.findall(r"\b" + component + r" (?:sha256:)?([a-f0-9]{64})[ \t]*$", log, re.MULTILINE))
            require(len(values) == 1, "Promoted image digest is missing or ambiguous")
            digests[component] = "sha256:" + values.pop()
        backup, rollback, stamp, receipt = receipts[0]
        require(backup != "none", "Coordinated release backup is missing")
        require(receipt == f"releases/full-stack-{version}-{stamp}", "Unexpected release receipt path")
        return {"source": source, "version": version, "deployment": candidate["id"],
                "workflowUrl": candidate["html_url"], "digests": digests, "backup": backup,
                "rollback": rollback, "stamp": stamp, "receipt": receipt}
    raise AuditError("No successful full-stack promotion matches this source and version")


def fingerprint_select(name):
    # This is the EXACT pre-release fingerprint normalization. Subtract only
    # the newly added nullable type; every historical calibration field stays.
    row = "(to_jsonb(t)-'jenis_kalibrasi')" if name == "kalibrasi_alat" else "to_jsonb(t)"
    return (f"SELECT '{name}' AS name,count(*) AS total,"
            f"md5(COALESCE(string_agg(md5({row}::text),'' ORDER BY md5({row}::text)),'')) AS hash "
            f'FROM "{name}" t')


def database_evidence(completion_required=False):
    fingerprints = " UNION ALL ".join(fingerprint_select(name) for name in TABLES)
    documents = " UNION ALL ".join(fingerprint_select(name) for name in DOCUMENT_TABLES)
    documents += " UNION ALL SELECT 'isi_berkas_sistu',count(*),md5(COALESCE(string_agg(lampiran_id::text||':'||md5(isi),',' ORDER BY lampiran_id),'')) FROM isi_berkas_sistu"
    # Constants only: no user text or arbitrary SQL is accepted by this audit.
    query = """
SELECT jsonb_build_object(
 'transactionReadOnly',current_setting('transaction_read_only'),
 'transactionIsolation',current_setting('transaction_isolation'),
 'timeZone',current_setting('TimeZone'),
 'fingerprints',(SELECT jsonb_agg(x) FROM (FINGERPRINTS) x),
 'documents',(SELECT jsonb_agg(CASE WHEN x.name='isi_berkas_sistu' THEN to_jsonb(x)||jsonb_build_object('bytes',(SELECT COALESCE(sum(octet_length(isi)),0) FROM isi_berkas_sistu)) ELSE to_jsonb(x) END) FROM (DOCUMENTS) x),
 'calibrations',(SELECT jsonb_build_object('count',count(*),'nullTypeCount',count(*) FILTER(WHERE jenis_kalibrasi IS NULL),
  'hash',md5(COALESCE(string_agg(md5((to_jsonb(t)-'jenis_kalibrasi')::text),'' ORDER BY md5((to_jsonb(t)-'jenis_kalibrasi')::text)),'')),
  'algorithm','postgresql-row-md5-sorted-v1','excludedColumns',jsonb_build_array('jenis_kalibrasi')) FROM kalibrasi_alat t),
 'migrations',(SELECT jsonb_agg(x ORDER BY migration_name) FROM (SELECT migration_name,finished_at IS NOT NULL AS finished,rolled_back_at IS NULL AS not_rolled_back,checksum FROM _prisma_migrations WHERE migration_name IN (EXPECTED_MIGRATIONS)) x),
 'incompleteMigrations',(SELECT count(*) FROM _prisma_migrations WHERE finished_at IS NULL AND rolled_back_at IS NULL),
 'schema',jsonb_build_object(
  'memberLinks',(SELECT count(*) FROM tautan_anggota_rekalibrasi),
  'proofs',(SELECT count(*) FROM bukti_rekalibrasi_eksternal),
  'activeAssets',(SELECT count(*) FROM alat_laboratorium a JOIN laboratorium l ON l.id=a.laboratorium_id WHERE l.kode='SNSU-MASSA' AND a.status_rekaman<>'ARCHIVED'),
  'calibrations',(SELECT count(*) FROM kalibrasi_alat),
  'massaPlans',(SELECT count(*) FROM rencana_pemeliharaan_lab r JOIN laboratorium l ON l.id=r.laboratorium_id WHERE l.kode='SNSU-MASSA' AND r.jenis='RECALIBRATION_PLAN'),
  'activeMassaPlans',(SELECT count(*) FROM rencana_pemeliharaan_lab r JOIN laboratorium l ON l.id=r.laboratorium_id JOIN versi_rencana_pemeliharaan_lab v ON v.rekaman_id=r.id AND v.urutan=r.revisi WHERE l.kode='SNSU-MASSA' AND r.jenis='RECALIBRATION_PLAN' AND v.data->>'state'<>'ARCHIVED'),
  'proofFKs',(SELECT count(*) FROM pg_constraint WHERE conrelid='bukti_rekalibrasi_eksternal'::regclass AND contype='f'),
  'proofConstraints',(SELECT jsonb_agg(jsonb_build_object('name',conname,'type',contype,'validated',convalidated,'definition',pg_get_constraintdef(oid))) FROM pg_constraint WHERE conrelid='bukti_rekalibrasi_eksternal'::regclass),
  'proofTriggers',(SELECT jsonb_agg(tgname ORDER BY tgname) FROM pg_trigger WHERE tgrelid='bukti_rekalibrasi_eksternal'::regclass AND NOT tgisinternal),
  'proofTriggerStates',(SELECT jsonb_agg(jsonb_build_object('name',tgname,'enabled',tgenabled) ORDER BY tgname) FROM pg_trigger WHERE tgrelid='bukti_rekalibrasi_eksternal'::regclass AND NOT tgisinternal),
  'completionTrigger',(SELECT count(*) FROM pg_trigger WHERE tgrelid='versi_rencana_pemeliharaan_lab'::regclass AND tgname='external_recalibration_complete' AND tgdeferrable AND tginitdeferred),
  'completionTriggerState',(SELECT tgenabled FROM pg_trigger WHERE tgrelid='versi_rencana_pemeliharaan_lab'::regclass AND tgname='external_recalibration_complete'),
  'calibrationTypeColumn',(SELECT jsonb_build_object('name',attname,'type',format_type(atttypid,atttypmod),'nullable',NOT attnotnull) FROM pg_attribute WHERE attrelid='kalibrasi_alat'::regclass AND attname='jenis_kalibrasi' AND NOT attisdropped)
  COMPLETION_SCHEMA),
 'laboratories',(SELECT jsonb_agg(jsonb_build_object('id',id,'code',kode) ORDER BY kode) FROM laboratorium WHERE kode IN ('SNSU-MASSA','SNSU-PANJANG')),
 'liveCountGuard',(SELECT concat_ws('|',(SELECT count(*) FROM permohonan_layanan),(SELECT count(*) FROM aktivitas_layanan),(SELECT count(*) FROM versi_dokumen_laboratorium),(SELECT count(*) FROM akip_rekaman)))
)
""".replace("FINGERPRINTS", fingerprints).replace("DOCUMENTS", documents)
    migrations = ["202611250001_sistu_recalibration_workflow"]
    completion_schema = ""
    if completion_required:
        migrations.append("202611260001_sistu_recalibration_completion")
        completion_schema = """,
  'completions',(SELECT count(*) FROM penyelesaian_rekalibrasi),
  'completionResults',(SELECT count(*) FROM hasil_penyelesaian_rekalibrasi),
  'completionConstraints',(SELECT jsonb_agg(jsonb_build_object('name',conname,'type',contype,'validated',convalidated)) FROM pg_constraint WHERE conrelid IN ('penyelesaian_rekalibrasi'::regclass,'hasil_penyelesaian_rekalibrasi'::regclass)),
  'completionTriggerStates',(SELECT jsonb_agg(jsonb_build_object('name',tgname,'enabled',tgenabled) ORDER BY tgname) FROM pg_trigger WHERE (tgrelid IN ('penyelesaian_rekalibrasi'::regclass,'hasil_penyelesaian_rekalibrasi'::regclass) OR tgname='completed_recalibration_frozen') AND NOT tgisinternal)
"""
    query = query.replace("EXPECTED_MIGRATIONS", ",".join("'" + name + "'" for name in migrations)).replace("COMPLETION_SCHEMA", completion_schema)
    sql = "BEGIN TRANSACTION ISOLATION LEVEL REPEATABLE READ READ ONLY;\nSET LOCAL statement_timeout='90s';\nSET LOCAL lock_timeout='5s';\n" + query + ";\nROLLBACK;\n"
    command = ["docker", "compose", "--env-file", str(ROOT / ".env"), "-f", str(ROOT / "compose.yml"),
               "exec", "-T", "postgres", "sh", "-c",
               'exec psql -X -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$POSTGRES_DB" -Atq']
    data = json.loads(run(command, input_text=sql, timeout=120))
    document_order = DOCUMENT_TABLES + ("isi_berkas_sistu",)
    data["documents"].sort(key=lambda row: document_order.index(row["name"]))
    require(data["transactionReadOnly"] == "on" and data["transactionIsolation"] == "repeatable read", "Database audit is not a read-only snapshot")
    require(len(data["fingerprints"]) == 15 and len(data["documents"]) == 5, "Incomplete source fingerprint set")
    require(data["incompleteMigrations"] == 0 and {row["migration_name"] for row in data["migrations"] or []} == set(migrations), "Expected finished migration is missing")
    require(all(row["finished"] and row["not_rolled_back"] for row in data["migrations"]), "Expected migration is unfinished or rolled back")
    require(data["schema"]["proofFKs"] == 2 and data["schema"]["completionTrigger"] == 1, "Workflow proof constraints are incomplete")
    require(all(item["validated"] for item in data["schema"]["proofConstraints"]), "Workflow proof constraint is not validated")
    require(set(data["schema"]["proofTriggers"] or []) == {"external_recalibration_proof_immutable", "external_recalibration_proof_scope"}, "Workflow proof triggers differ")
    trigger_states = data["schema"]["proofTriggerStates"] or []
    require(len(trigger_states) == 2 and all(row["enabled"] in ("O", "A") for row in trigger_states)
            and data["schema"]["completionTriggerState"] in ("O", "A"), "Workflow proof triggers do not fire normally")
    require(data["schema"]["calibrationTypeColumn"] == {"name": "jenis_kalibrasi", "type": "character varying(8)", "nullable": True}, "Calibration type column differs")
    if completion_required:
        constraints = data["schema"]["completionConstraints"] or []
        states = data["schema"]["completionTriggerStates"] or []
        require(sum(row["type"] == "f" for row in constraints) == 8 and all(row["validated"] for row in constraints), "Completion foreign keys/constraints differ")
        expected = {"recalibration_completion_immutable", "recalibration_completion_row_immutable", "recalibration_completion_scope", "recalibration_completion_row_scope", "recalibration_completion_coverage", "completed_recalibration_frozen"}
        require(expected <= {row["name"] for row in states} and all(row["enabled"] in ("O", "A") for row in states), "Completion evidence triggers do not fire normally")
    require({row["code"] for row in data["laboratories"]} == {"SNSU-MASSA", "SNSU-PANJANG"}, "Required laboratory identity is missing")
    return data


def file_metadata(path, boundary):
    resolved = path.resolve(strict=True)
    require(resolved.is_relative_to(boundary.resolve(strict=True)) and resolved.is_file(), "Receipt path is outside the permitted release directory")
    digest = hashlib.sha256()
    with resolved.open("rb") as stream:
        for chunk in iter(lambda: stream.read(1024 * 1024), b""):
            digest.update(chunk)
    return {"path": str(resolved), "bytes": resolved.stat().st_size, "sha256": digest.hexdigest()}


def capacity_evidence():
    """Fixed, bounded metadata reads only; no resize/prune/install/restart path."""
    started = time.monotonic()
    deadline = started + 240
    candidates = {
        "lsblk": ("/usr/bin/lsblk", "/bin/lsblk"),
        "findmnt": ("/usr/bin/findmnt", "/bin/findmnt"),
        "df": ("/usr/bin/df", "/bin/df"),
        "du": ("/usr/bin/du", "/bin/du"),
        "sfdisk": ("/usr/sbin/sfdisk", "/sbin/sfdisk"),
        "fdisk": ("/usr/sbin/fdisk", "/sbin/fdisk"),
        "tune2fs": ("/usr/sbin/tune2fs", "/sbin/tune2fs"),
        "dumpe2fs": ("/usr/sbin/dumpe2fs", "/sbin/dumpe2fs"),
        "docker": ("/usr/bin/docker", "/bin/docker"),
        "growpart": ("/usr/bin/growpart", "/usr/sbin/growpart"),
        "resize2fs": ("/usr/sbin/resize2fs", "/sbin/resize2fs"),
        "xfs_growfs": ("/usr/sbin/xfs_growfs", "/sbin/xfs_growfs"),
        "oci": ("/usr/local/bin/oci", "/usr/bin/oci", "/root/bin/oci"),
    }
    tools = {name: {"available": False, "path": None, "checkedPaths": list(paths)}
             for name, paths in candidates.items()}
    for name, paths in candidates.items():
        for path in paths:
            if Path(path).is_file() and os.access(path, os.X_OK):
                tools[name]["available"], tools[name]["path"] = True, path
                break

    def command(name, arguments, timeout=15):
        if not tools[name]["available"]:
            return "", {"status": "unavailable"}
        remaining = deadline - time.monotonic()
        if remaining <= 0:
            return "", {"status": "budget-exhausted"}
        try:
            result = subprocess.run([tools[name]["path"], *arguments], capture_output=True,
                                    text=True, encoding="utf-8", errors="replace",
                                    env={**os.environ, "LC_ALL": "C"},
                                    timeout=min(timeout, remaining), check=False)
            return result.stdout, {"status": "complete" if result.returncode == 0 else "partial-or-failed",
                                   "exitCode": result.returncode}
        except subprocess.TimeoutExpired as error:
            output = error.stdout or ""
            if isinstance(output, bytes):
                output = output.decode("utf-8", errors="replace")
            return output, {"status": "timeout"}
        except OSError:
            return "", {"status": "unavailable"}

    def json_command(name, arguments):
        output, result = command(name, arguments)
        if result["status"] == "complete":
            try:
                result["data"] = json.loads(output)
            except ValueError:
                result["status"] = "invalid-format"
        return result

    # No labels, UUIDs, serials, mount credentials, file contents or environment
    # values are requested. Parent/mount and byte fields identify unused space.
    block_devices = json_command("lsblk", ["--bytes", "--json", "--output",
        "NAME,KNAME,PATH,TYPE,SIZE,FSTYPE,MOUNTPOINTS,PKNAME,PTTYPE,START,LOG-SEC,MAJ:MIN"])
    if block_devices["status"] != "complete":
        first_attempt = {key: block_devices[key] for key in ("status", "exitCode") if key in block_devices}
        block_devices = json_command("lsblk", ["--bytes", "--json", "--output",
            "NAME,KNAME,PATH,TYPE,SIZE,FSTYPE,MOUNTPOINT,PKNAME"])
        block_devices["compatibilityFallback"] = first_attempt
    root_mount = json_command("findmnt", ["--json", "--target", "/", "--output", "SOURCE,TARGET,FSTYPE,FSROOT,MAJ:MIN"])
    filesystem_paths = ("/", "/docker", "/var", "/var/lib/docker", str(ROOT), "/var/log")
    output, filesystems = command("df", ["--block-size=1", "--output=source,fstype,size,used,avail,pcent,target", "--", *filesystem_paths])
    filesystems["rows"] = []
    for line in output.splitlines()[1:]:
        fields = line.split(maxsplit=6)
        if len(fields) == 7 and all(value.isdigit() for value in fields[2:5]):
            filesystems["rows"].append(dict(source=fields[0], filesystem=fields[1],
                totalBytes=int(fields[2]), usedBytes=int(fields[3]), availableBytes=int(fields[4]),
                usedPercent=fields[5], mountpoint=fields[6]))
    filesystem = os.statvfs("/")
    fragment = filesystem.f_frsize
    root_space = dict(totalBytes=filesystem.f_blocks * fragment,
                      freeBytes=filesystem.f_bfree * fragment,
                      availableBytes=filesystem.f_bavail * fragment,
                      reservedOrUnavailableBytes=(filesystem.f_bfree - filesystem.f_bavail) * fragment)
    instance_metadata = {"status": "unavailable"}
    try:
        request = urllib.request.Request("http://169.254.169.254/opc/v2/instance/",
            headers={"Authorization": "Bearer Oracle"})
        opener = urllib.request.build_opener(urllib.request.ProxyHandler({}))
        with opener.open(request, timeout=3) as response:
            metadata = json.load(response)
        instance_metadata = {"status": "complete", "data": {key: metadata.get(key) for key in
            ("id", "displayName", "region", "availabilityDomain", "compartmentId", "shape")}}
    except (OSError, ValueError, TypeError):
        pass

    def flatten(nodes):
        for node in nodes:
            yield node
            yield from flatten(node.get("children") or [])

    nodes = list(flatten(block_devices.get("data", {}).get("blockdevices") or []))

    def block_path(value):
        # Only observed real kernel block devices can become read-only probe
        # arguments. No arbitrary path or command can come from a CLI input.
        if not isinstance(value, str) or not re.fullmatch(r"/dev/(?:[A-Za-z0-9_.+-]+|mapper/[A-Za-z0-9_.+-]+)", value):
            return None
        try:
            return value if stat.S_ISBLK(os.stat(value).st_mode) else None
        except OSError:
            return None

    partition_tables = []
    disks = sorted({path for node in nodes if node.get("type") == "disk" and (path := block_path(node.get("path")))})
    for disk in disks[:16]:
        if tools["sfdisk"]["available"]:
            table = json_command("sfdisk", ["--json", disk])
        else:
            output, table = command("fdisk", ["--list", "--units=sectors", disk])
            # fdisk list output is partition metadata, never sector contents.
            if table["status"] == "complete":
                table["listing"] = output[:16384]
        partition_tables.append({"device": disk, **table})

    root_rows = root_mount.get("data", {}).get("filesystems") or []
    root_source = (root_rows[0].get("source") or "") if root_rows else ""
    root_device = block_path(root_source.split("[", 1)[0])
    root_fs = root_rows[0].get("fstype") if root_rows else None
    ext4 = {"status": "not-ext4" if root_fs != "ext4" else "unavailable", "device": root_device}
    if root_fs == "ext4" and root_device:
        name, arguments = ("tune2fs", ["-l", root_device]) if tools["tune2fs"]["available"] else ("dumpe2fs", ["-h", root_device])
        output, ext4_result = command(name, arguments)
        ext4.update(ext4_result)
        counts = {}
        for line in output.splitlines():
            key, separator, value = line.partition(":")
            if separator and key in ("Block count", "Reserved block count", "Free blocks", "Block size") and value.strip().isdigit():
                counts[key] = int(value)
        ext4["counts"] = counts
        if len(counts) == 4:
            ext4.update(totalBytes=counts["Block count"] * counts["Block size"],
                        reservedBytes=counts["Reserved block count"] * counts["Block size"],
                        freeBytes=counts["Free blocks"] * counts["Block size"])

    output, docker_usage = command("docker", ["system", "df", "--format", "{{json .}}"], timeout=30)
    docker_usage["rows"] = []
    if docker_usage["status"] == "complete":
        try:
            for line in output.splitlines():
                row = json.loads(line)
                docker_usage["rows"].append({key: row.get(key) for key in ("Type", "TotalCount", "Active", "Size", "Reclaimable")})
        except (ValueError, AttributeError):
            docker_usage["status"] = "invalid-format"

    # stat() on /proc/PID/fd reads metadata only; do not read symlink names,
    # command lines, environ, descriptors' bytes or deleted log contents.
    deleted = {"status": "complete", "scope": "root-filesystem", "scannedDescriptors": 0,
               "consistency": "best-effort live metadata; exiting/inaccessible descriptors skipped"}
    root_device_id = os.stat("/").st_dev
    deleted_files = {}
    scan_deadline = min(deadline, time.monotonic() + 8)
    try:
        with os.scandir("/proc") as processes:
            for process in processes:
                if not process.name.isdigit():
                    continue
                if time.monotonic() >= scan_deadline or deleted["scannedDescriptors"] >= 50000:
                    deleted["status"] = "partial-budget"
                    break
                try:
                    with os.scandir(process.path + "/fd") as descriptors:
                        for descriptor in descriptors:
                            if time.monotonic() >= scan_deadline or deleted["scannedDescriptors"] >= 50000:
                                deleted["status"] = "partial-budget"
                                break
                            deleted["scannedDescriptors"] += 1
                            try:
                                metadata = descriptor.stat(follow_symlinks=True)
                            except OSError:
                                continue
                            if stat.S_ISREG(metadata.st_mode) and metadata.st_nlink == 0 and metadata.st_dev == root_device_id:
                                key = (metadata.st_dev, metadata.st_ino)
                                entry = deleted_files.setdefault(key, dict(inode=metadata.st_ino,
                                    logicalBytes=metadata.st_size, allocatedBytes=metadata.st_blocks * 512, descriptors=0, pids=set()))
                                entry["descriptors"] += 1
                                entry["pids"].add(int(process.name))
                except OSError:
                    continue
    except OSError:
        deleted["status"] = "unavailable"
    deleted.update(regularFiles=len(deleted_files),
                   logicalBytes=sum(row["logicalBytes"] for row in deleted_files.values()),
                   allocatedBytes=sum(row["allocatedBytes"] for row in deleted_files.values()))
    deleted["largest"] = [{**row, "pids": sorted(row["pids"])[:32]} for row in sorted(
        deleted_files.values(), key=lambda row: row["allocatedBytes"], reverse=True)[:20]]

    targets = filesystem_paths + ("/var/cache/apt", "/var/lib/apt/lists", "/root/.cache", "/tmp",
        str(ROOT / "backups"), str(ROOT / "releases"), str(ROOT / "rollback"), str(ROOT / "source"), str(ROOT / "archives"))
    directory_usage = []
    for target in targets:
        if not Path(target).is_dir():
            directory_usage.append({"path": target, "status": "missing"})
            continue
        # Two levels only for existing release snapshots, to separate source
        # and verification-source directories without listing their files.
        depth = 2 if target == str(ROOT / "releases") else 1
        output, usage = command("du", ["--one-file-system", f"--max-depth={depth}", "--block-size=1", "--null", "--", target], timeout=25)
        rows = []
        for line in output.split("\0"):
            size, separator, path = line.partition("\t")
            if separator and size.isdigit():
                if depth == 1 or str(Path(path).parent) == target or path == target or Path(path).name in ("source", "verification-source", "archives"):
                    rows.append({"path": path, "allocatedBytes": int(size)})
        directory_usage.append({"path": target, **usage, "rows": rows})

    archives = {"status": "complete", "files": []}
    try:
        with os.scandir(ROOT / "releases") as entries:
            releases = [entry for entry in entries if entry.is_dir(follow_symlinks=False)]
        archives["truncated"] = len(releases) > 128
        for release in sorted(releases, key=lambda entry: entry.name)[:128]:
            for filename in ("source-upload.tar.gz", "source.tar.gz", "source.tar"):
                try:
                    metadata = os.stat(Path(release.path) / filename, follow_symlinks=False)
                except OSError:
                    continue
                if stat.S_ISREG(metadata.st_mode):
                    archives["files"].append({"release": release.name, "name": filename,
                        "bytes": metadata.st_size, "allocatedBytes": metadata.st_blocks * 512})
    except OSError:
        archives["status"] = "unavailable"
    archives["allocatedBytes"] = sum(row["allocatedBytes"] for row in archives["files"])
    return {"readOnly": True, "blockDevices": block_devices, "rootMount": root_mount,
            "filesystems": filesystems, "rootSpace": root_space, "partitionTables": partition_tables,
            "instanceMetadata": instance_metadata,
            "partitionTablesTruncated": len(disks) > 16, "ext4": ext4, "directoryUsage": directory_usage,
            "dockerSystemDf": docker_usage, "tools": tools, "deletedOpenRegularFiles": deleted,
            "releaseArchives": archives, "elapsedSeconds": round(time.monotonic() - started, 3)}


def remote_evidence(context):
    require(ROOT.is_dir(), "Production stack directory is unavailable")
    raw = json.loads(run(["docker", "inspect", *CONTAINERS], timeout=30))
    runtime = {"containers": []}
    by_name = {}
    for value in raw:
        labels = value["Config"].get("Labels") or {}
        item = {"name": value["Name"], "id": value["Id"], "imageId": value["Image"],
                "image": value["Config"]["Image"], "health": value["State"].get("Health", {}).get("Status"),
                "source": labels.get("org.opencontainers.image.revision")}
        require(item["health"] == "healthy" and labels.get("com.docker.compose.project") == "satusnsu-preview", "Runtime health/project identity differs")
        by_name[item["name"]] = value
        runtime["containers"].append(item)
    require(set(by_name) == {"/" + name for name in CONTAINERS}, "Unexpected production runtime set")
    images = {}
    for component in COMPONENTS:
        reference = f"novn01/satusnsu:{component}-{context['version']}"
        value = json.loads(run(["docker", "image", "inspect", reference], timeout=30))[0]
        digest = context["digests"][component]
        label = (value["Config"].get("Labels") or {}).get("org.opencontainers.image.revision")
        require(value["Architecture"] == "arm64" and value["Os"] == "linux", "Production image architecture differs")
        require(any(item.endswith("@" + digest) for item in value.get("RepoDigests", [])), "Production image does not match promoted manifest")
        require(label in (None, context["source"]), "Image source label differs")
        if component == "main-portal-web":
            require(label == context["source"], "Portal image has no exact source label")
        images[component] = {"id": value["Id"], "digest": digest, "architecture": value["Architecture"],
                             "sourceLabel": label, "reference": reference,
                             "sourceVerification": "successful-source-promotion-manifest" if label is None else "source-label-and-promoted-manifest"}
    for component, container in (("backend", CONTAINERS[1]), ("main-portal-web", CONTAINERS[2])):
        actual = by_name["/" + container]
        require(actual["Image"] == images[component]["id"] and actual["Config"]["Image"] == images[component]["reference"], "Running service differs from expected release image")
    portal_label = (by_name["/" + CONTAINERS[2]]["Config"].get("Labels") or {}).get("org.opencontainers.image.revision")
    require(portal_label == context["source"], "Running portal source differs")
    api_version = [value.removeprefix("APP_VERSION=") for value in by_name["/" + CONTAINERS[1]]["Config"].get("Env", []) if value.startswith("APP_VERSION=")]
    require(api_version == [context["version"]], "Running API version differs")
    # Whitelist three non-secret version settings; never return an env file.
    version_keys = {"BACKEND_VERSION", "MAIN_PORTAL_WEB_VERSION", "DATABASE_VERSION"}
    configured = {}
    for line in (ROOT / ".env").read_text(encoding="utf-8").splitlines():
        key, separator, value = line.partition("=")
        if separator and key in version_keys:
            configured[key] = value.strip().strip("\"'")
    require(set(configured) == version_keys and all(value == context["version"] for value in configured.values()), "Configured component versions differ")
    runtime["versions"] = configured
    runtime["apiVersion"] = api_version[0]
    runtime["disk"] = run(["df", "-Pk", str(ROOT)], timeout=10).splitlines()[-1]

    stamp = context["stamp"]
    require(re.fullmatch(r"\d{8}T\d{6}Z", stamp), "Invalid release receipt timestamp")
    receipt = (ROOT / context["receipt"]).resolve(strict=True)
    require(receipt.is_relative_to((ROOT / "releases").resolve(strict=True)), "Invalid receipt directory")
    require(not (receipt / "failure.txt").exists(), "Deployment receipt reports failure")
    counts = {phase: (receipt / f"counts-{phase}.txt").read_text(encoding="ascii").strip() for phase in ("before", "expected", "after")}
    require(all(re.fullmatch(r"\d+\|\d+\|\d+\|\d+", value) for value in counts.values()) and len(set(counts.values())) == 1, "Release count guard differs")
    backup_path = Path(context["backup"])
    backup_path = backup_path if backup_path.is_absolute() else ROOT / backup_path
    backup = file_metadata(backup_path, ROOT / "backups")
    require(backup["bytes"] > 1000000, "Release backup is unexpectedly small")
    with Path(backup["path"]).open("rb") as stream:
        require(stream.read(5) == b"PGDMP", "Release backup is not a PostgreSQL custom dump")
    recorded_sha = (receipt / "backup.sha256").read_text(encoding="ascii").split()[0]
    require(re.fullmatch(r"[a-f0-9]{64}", recorded_sha) and recorded_sha == backup["sha256"], "Release backup SHA differs from receipt")
    rollback = {"environment": file_metadata(ROOT / context["rollback"], ROOT / "rollback"),
                "compose": file_metadata(ROOT / "rollback" / f"compose-{stamp}.yml", ROOT / "rollback")}
    receipt_files = {name: file_metadata(receipt / name, ROOT / "releases") for name in
                     ("counts-before.txt", "counts-expected.txt", "counts-after.txt", "backup.sha256", "backup-toc.txt", "migrations.log", "runtime.txt")}
    database = database_evidence(tuple(map(int, context["version"].split("."))) >= (0, 34, 0))
    require(database["liveCountGuard"] == counts["after"], "Live aggregate counts differ from deployment receipt")
    return {"runtime": runtime, "images": images, "backup": backup, "rollback": rollback,
            "receipts": {"path": str(receipt), "counts": counts, "files": receipt_files, "failure": False},
            "database": database, "capacity": capacity_evidence(), "businessWrites": 0}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--source-sha", required=True)
    parser.add_argument("--version", required=True)
    parser.add_argument("--host")
    parser.add_argument("--user")
    parser.add_argument("--output")
    parser.add_argument("--remote", action="store_true", help=argparse.SUPPRESS)
    parser.add_argument("--release-context", help=argparse.SUPPRESS)
    args = parser.parse_args()
    require(re.fullmatch(r"[a-f0-9]{40}", args.source_sha), "Source must be a full Git SHA")
    require(re.fullmatch(r"[0-9]+\.[0-9]+\.[0-9]+", args.version), "Version must be immutable semver")
    if args.remote:
        context = json.loads(base64.b64decode(args.release_context, validate=True))
        require(context["source"] == args.source_sha and context["version"] == args.version, "Remote release context differs")
        print(json.dumps(remote_evidence(context), ensure_ascii=True))
        return
    require(args.host == "100.100.20.2" and args.user == "root", "Only the existing Oracle Tailnet root boundary is allowed")
    require(args.output and os.environ.get("GITHUB_ACTIONS") == "true", "Run this audit from GitHub Actions")
    context = promotion_context(args.source_sha, args.version)
    encoded = base64.b64encode(json.dumps(context).encode("utf-8")).decode("ascii")
    remote_command = shlex.join(["python3", "-", "--remote", "--source-sha", args.source_sha,
                                 "--version", args.version, "--release-context", encoded])
    remote = json.loads(run(["ssh", "-T", "-o", "BatchMode=yes", "-o", "ConnectTimeout=15",
                             "-o", "StrictHostKeyChecking=yes", f"{args.user}@{args.host}", remote_command],
                            input_text=Path(__file__).read_text(encoding="utf-8"), timeout=600))
    result = {"passed": True, "auditedAt": dt.datetime.now(dt.timezone.utc).isoformat(),
              "release": context, "verificationSource": os.environ.get("GITHUB_SHA"),
              "verificationRun": os.environ.get("GITHUB_RUN_ID"), "remote": remote,
              "baselineComparison": "required-locally; passed covers collection/runtime/schema/receipts only"}
    target = Path(args.output)
    with target.open("x", encoding="utf-8") as stream:
        json.dump(result, stream, ensure_ascii=True, indent=2)
        stream.write("\n")
    print(json.dumps({"passed": True, "artifact": target.name, "protectedTables": 15,
                      "documentGuards": 5, "businessWrites": 0, "baselineComparisonRequired": True}))


if __name__ == "__main__":
    try:
        main()
    except (AuditError, OSError, ValueError, KeyError, IndexError, TypeError, subprocess.TimeoutExpired) as error:
        # Never echo captured commands, logs, env values, DB data or tracebacks.
        message = str(error) if isinstance(error, AuditError) else type(error).__name__
        print("Read-only production audit failed: " + message, file=sys.stderr)
        sys.exit(1)
