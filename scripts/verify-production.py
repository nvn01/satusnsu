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
import subprocess
import sys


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


def database_evidence():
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
 'migrations',(SELECT jsonb_agg(x) FROM (SELECT migration_name,finished_at IS NOT NULL AS finished,rolled_back_at IS NULL AS not_rolled_back,checksum FROM _prisma_migrations WHERE migration_name='202611250001_sistu_recalibration_workflow') x),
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
  'calibrationTypeColumn',(SELECT jsonb_build_object('name',attname,'type',format_type(atttypid,atttypmod),'nullable',NOT attnotnull) FROM pg_attribute WHERE attrelid='kalibrasi_alat'::regclass AND attname='jenis_kalibrasi' AND NOT attisdropped)),
 'laboratories',(SELECT jsonb_agg(jsonb_build_object('id',id,'code',kode) ORDER BY kode) FROM laboratorium WHERE kode IN ('SNSU-MASSA','SNSU-PANJANG')),
 'liveCountGuard',(SELECT concat_ws('|',(SELECT count(*) FROM permohonan_layanan),(SELECT count(*) FROM aktivitas_layanan),(SELECT count(*) FROM versi_dokumen_laboratorium),(SELECT count(*) FROM akip_rekaman)))
)
""".replace("FINGERPRINTS", fingerprints).replace("DOCUMENTS", documents)
    sql = "BEGIN TRANSACTION ISOLATION LEVEL REPEATABLE READ READ ONLY;\nSET LOCAL statement_timeout='90s';\nSET LOCAL lock_timeout='5s';\n" + query + ";\nROLLBACK;\n"
    command = ["docker", "compose", "--env-file", str(ROOT / ".env"), "-f", str(ROOT / "compose.yml"),
               "exec", "-T", "postgres", "sh", "-c",
               'exec psql -X -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$POSTGRES_DB" -Atq']
    data = json.loads(run(command, input_text=sql, timeout=120))
    document_order = DOCUMENT_TABLES + ("isi_berkas_sistu",)
    data["documents"].sort(key=lambda row: document_order.index(row["name"]))
    require(data["transactionReadOnly"] == "on" and data["transactionIsolation"] == "repeatable read", "Database audit is not a read-only snapshot")
    require(len(data["fingerprints"]) == 15 and len(data["documents"]) == 5, "Incomplete source fingerprint set")
    require(data["incompleteMigrations"] == 0 and len(data["migrations"] or []) == 1, "Expected finished migration is missing")
    require(data["migrations"][0]["finished"] and data["migrations"][0]["not_rolled_back"], "Expected migration is unfinished or rolled back")
    require(data["schema"]["proofFKs"] == 2 and data["schema"]["completionTrigger"] == 1, "Workflow proof constraints are incomplete")
    require(all(item["validated"] for item in data["schema"]["proofConstraints"]), "Workflow proof constraint is not validated")
    require(set(data["schema"]["proofTriggers"] or []) == {"external_recalibration_proof_immutable", "external_recalibration_proof_scope"}, "Workflow proof triggers differ")
    trigger_states = data["schema"]["proofTriggerStates"] or []
    require(len(trigger_states) == 2 and all(row["enabled"] in ("O", "A") for row in trigger_states)
            and data["schema"]["completionTriggerState"] in ("O", "A"), "Workflow proof triggers do not fire normally")
    require(data["schema"]["calibrationTypeColumn"] == {"name": "jenis_kalibrasi", "type": "character varying(8)", "nullable": True}, "Calibration type column differs")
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
    database = database_evidence()
    require(database["liveCountGuard"] == counts["after"], "Live aggregate counts differ from deployment receipt")
    return {"runtime": runtime, "images": images, "backup": backup, "rollback": rollback,
            "receipts": {"path": str(receipt), "counts": counts, "files": receipt_files, "failure": False},
            "database": database, "businessWrites": 0}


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
