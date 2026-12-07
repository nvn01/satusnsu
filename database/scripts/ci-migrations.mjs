// CI's empty database has no institutional import batch, source row hashes or
// operational user assignments. Historical data-only imports require those
// exact production prerequisites and must not be fabricated to test new DDL.
import { execFileSync } from "node:child_process";
import { existsSync } from "node:fs";
import { fileURLToPath } from "node:url";

const url = new URL(process.env.DATABASE_URL || "");
if ((process.env.GITHUB_ACTIONS !== "true" && process.env.SATUSNSU_LOCAL_TESTS !== "true") || !["localhost", "127.0.0.1"].includes(url.hostname) || url.pathname !== "/satusnsu_ci") throw new Error("Migration adapter requires an empty loopback satusnsu_ci database and an explicit CI/local test mode");
const prisma = fileURLToPath(new URL("../node_modules/prisma/build/index.js", import.meta.url));
const sourceImports = [
 "20261019050100_cmc_tracking_source_seed",
 "20261020010100_sistu_r051_source_candidates",
 "20261020020100_sistu_m2_source_candidates",
 "20261020030100_sistu_m3_source_candidates",
 "20261020040100_sistu_m4_source_candidates",
 "20261021010000_cmc_kcdb_source_snapshot",
 "202610260002_subscope_massa_source_mapping",
 "202610270001_subscope_all_laboratories",
 "202610300001_lab_massa_role_assignments",
];
for (const migration of sourceImports) {
 if (!existsSync(`migrations/${migration}/migration.sql`)) throw new Error(`Historical source import missing: ${migration}`);
 console.log(`Test database: source-specific data import not executed: ${migration}`);
 execFileSync(process.execPath,[prisma,"migrate","resolve","--applied",migration,"--config","prisma.config.ts"],{stdio:"inherit"});
}
execFileSync(process.execPath,[prisma,"migrate","deploy","--config","prisma.config.ts"],{stdio:"inherit"});
