# GitHub builds, direct Oracle production deployment

The user's 2 November 2026 instruction supersedes the older Oracle-native build and homelab staging defaults.

1. Push the reviewed source to `main`. `build-images.yml` installs dependencies, verifies frontend/backend/migrations, then publishes source-SHA images to `novn01/satusnsu`.
2. Dispatch `promote-production.yml` with the successful source SHA, component(s), and a new semantic version. It promotes the same registry manifests without rebuilding and deploys directly to Oracle `100.100.20.2` over Tailnet.
3. Oracle pulls the images, backs up the database before migrations, updates only selected services, and checks live readiness/authentication. Keep previous images/config for rollback.
4. Verify user-visible routes, access boundaries and real exports on `https://data.satusnsu.site`.

There is no staging deployment or staging-test prerequisite. Do not start Debian or an isolated Oracle application stack. Laptop and Oracle do not build application images. GitHub's ephemeral database service validates migrations during CI; it is not a deployed application environment.

The empty CI database resolves an explicit allowlist of historical, data-only institutional source imports without executing them. Those immutable imports require actual source batches/hashes or current operational users and are already applied in production. CI still executes the schema migrations and new additive migrations. Production uses ordinary `prisma migrate deploy`, without this CI adapter or any skipped migration.

Production stays on the existing Oracle Compose project and database. A failed deployment restores the previous application configuration/images; additive migrations and their database backup remain recorded.
