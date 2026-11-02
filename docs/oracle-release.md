# Oracle-native releases

Historical fallback only. The user replaced this workflow on 2 November 2026 with [GitHub builds and direct Oracle deployment](github-oracle-release.md): no staging, and no application builds on Oracle or the laptop.

The current release path, selected on18 October2026, is:

```text
reviewed clean Git commit -> small source archive sent by SSH/SCP
-> Oracle check containers -> native ARM64 image build
-> immutable local version -> same local image deployed -> registry backup -> live QA
```

GitHub Actions has no push trigger and consumes no hosted minutes in this path. No application build, dependency installation or Docker runtime is needed on the laptop. GitHub still stores source. There is no Debian step or second production build.

## Release commands

From the application checkout, commit reviewed changes and choose the next unused version for that component:

```powershell
python scripts/release_oracle.py plan --application main-portal --version X.Y.Z
python scripts/release_oracle.py release --application main-portal --version X.Y.Z
```

Components: `main-portal`, `backend`. The separate Lab Massa app was retired in favor of the same portal for PIC, CMC and future Sistu. `plan` is read-only. `build` and `deploy` can be run separately for review, using identical application/version/source. `release` builds, deploys and attempts a registry backup. `publish` retries that backup independently. No database or full-stack mode exists; migrations require their separately reviewed procedure.

The laptop needs Python3, Git, OpenSSH and SCP. Oracle needs Python3.10+, Docker/Compose/Buildx, systemd, curl and its existing authenticated private Docker Hub access. No GitHub token, laptop Docker login or production environment file is sent to a build.

### Public-IP connection

When the office network cannot reach the tailnet, the same client can connect to Oracle's public IP using the existing local SSH identity and a sudo-enabled account:

```powershell
python scripts/release_oracle.py plan --application main-portal --version X.Y.Z --host 168.110.193.14 --user ubuntu --identity-file "C:\path\oracle.key" --sudo
python scripts/release_oracle.py release --application main-portal --version X.Y.Z --host 168.110.193.14 --user ubuntu --identity-file "C:\path\oracle.key" --sudo
python scripts/release_oracle.py status --application main-portal --version X.Y.Z --host 168.110.193.14 --user ubuntu --identity-file "C:\path\oracle.key" --sudo
```

`--identity-file` selects a file that stays on the laptop. `--sudo` runs only the remote release commands through non-interactive `sudo -n`; the account must already have that permission. All SSH/SCP calls require an existing trusted host key and batch authentication. The default root/tailnet connection remains available without these options. No SSH configuration or firewall settings are changed.

The sudo connection streams the archive over SSH directly into the root-owned private release folder, with a restrictive file mode. It does not make the release folder writable by the SSH account or stage the source in a public temporary directory. Receipt readback also uses sudo over SSH and fails if a fresh receipt cannot be read. The clean-source, checksum, native checks, immutable image and rollback rules remain the same. Browser/API traffic continues to use the application's normal domain.

## Server isolation and capacity

Oracle is `root@100.100.20.2` (`ubserver3`), ARM64. The active Compose project remains `satusnsu-preview` in `/docker/satusnsu-preview`. An archived Git commit is uploaded to a component/version/source-specific folder under `releases/`; its SHA256 is checked before extraction and again by the worker. `git archive` excludes untracked local configuration.

A transient systemd service owns the release. Closing the laptop or losing SSH does not terminate the server job. Checks run in disposable Node22.15.0 or Go1.27.1 containers without production environment/network mounts. Frontend runs `npm ci` and `npm run check`; backend runs `go test ./...` and `go vet ./...` with one Go worker. The production Dockerfile builds the application. The dedicated builder uses Docker Official Images on [Amazon ECR Public](https://gallery.ecr.aws/docker/) as its Docker Hub mirror. Node checks use the exact SHA256 from the previous verified Docker Hub base image, not a different Node version. No host-wide registry mirror or daemon restart is required.

Checks and the dedicated `satusnsu-oracle` BuildKit builder are capped at0.7 CPU /3 GiB memory, run sequentially and stop afterward. The builder has one parallel build step and cache GC targeting3 GB with8 GB free disk. No Docker daemon configuration or other project's builder is changed. Resource options follow [Docker's container driver](https://docs.docker.com/build/builders/drivers/docker-container/) and [BuildKit configuration](https://docs.docker.com/build/buildkit/toml-configuration/).

Before a build, the worker requires8 GiB free disk and3500 MiB available memory. It stops before deployment if capacity is insufficient. It does not automatically prune images, volumes or application data. On this1 CPU host, native builds avoid ARM emulation and laptop load; completion time still depends on workload and cache.

## Publication and deployment

Checks must succeed before promotion. An immutable local `novn01/satusnsu:<component>-oracle-X.Y.Z` tag identifies the exact checked image and cannot replace a different local image. These server-owned versions are separate from historical CI tags. Source SHA, archive SHA256, platform and image ID are recorded.

Deployment validates the local image, snapshots the previous env/Compose, updates the selected version to `oracle-X.Y.Z` and recreates **only that service** using `--no-deps --pull never`. There is no registry download or rebuild at this step. Image ID, health, API readiness, auth boundaries and other Satu SNSU container identities are verified. The shared `.local-release.lock` also excludes historical local release jobs.

After a healthy deployment the same image is backed up to Docker Hub. An existing remote version is accepted only if its complete manifest digest equals the checked build manifest or its previously verified publication; a different image fails without overwriting it. Build manifest, local runtime ID and published registry manifest are recorded separately. If registry access fails, the healthy deployment remains active and the receipt says `registryBackup: pending`; retry with `publish`. Registry errors never bypass checks or overwrite another registry version. Docker Hub HTTP429 during initial setup motivated this separation.

If deployment fails, env/Compose and the previous local component image are restored and health checked. Failure is still returned. The receipt records whether restoration succeeded. Runtime data, migrations, PostgreSQL volumes and other applications are outside this command's mutation scope.

## Progress, receipts and recovery

```powershell
python scripts/release_oracle.py status --application main-portal --version X.Y.Z
# If HEAD changed, add --source <original full40-character Git SHA>.
```

Server receipts/logs: `/docker/satusnsu-preview/releases/oracle-<application>-<version>-<sha12>/` (`release.json`, `runner.log`, `checks.log`, `image-build.log`, `publication.log`, `build-metadata.json`, `rollback/`). Inspect `runner.log` during a job; successful build alone is not successful deployment.

A receipt copy defaults to `%LOCALAPPDATA%\SatuSNSU\oracle-releases\...`; `--evidence-dir` chooses a task folder outside this checkout. Retry an identical command after interruption: an active job is joined, a checked local image is reused, an identical published version is verified, and a completed deployment is checked again. No candidate is trusted solely because its source SHA matches. Preserve the previous image/config for rollback.

Finish the feature's authenticated API/data reconciliation and browser QA separately. Release health checks establish the deployment, not design acceptance or correctness of every page.
