-- Initial identity, laboratory, application, and access-control data.
-- The three initial local accounts use separately salted Argon2id hashes and
-- must change their temporary password after the first successful login.

INSERT INTO "laboratories" (
  "id", "code", "slug", "name", "directorate_code", "subdomain"
) VALUES
  ('10000000-0000-4000-8000-000000000001', 'SNSU-PANJANG', 'lab-panjang', 'Laboratorium SNSU Panjang', 'SNSU_MRB', 'labpanjang.satusnsu.site'),
  ('10000000-0000-4000-8000-000000000002', 'SNSU-MASSA', 'lab-massa', 'Laboratorium SNSU Massa', 'SNSU_MRB', 'labmassa.satusnsu.site'),
  ('10000000-0000-4000-8000-000000000003', 'SNSU-AKUSTIK-VIBRASI', 'lab-akustik-vibrasi', 'Laboratorium SNSU Akustik dan Vibrasi', 'SNSU_MRB', 'labakustikvibrasi.satusnsu.site'),
  ('10000000-0000-4000-8000-000000000004', 'SNSU-SUHU', 'lab-suhu', 'Laboratorium SNSU Suhu', 'SNSU_TK', 'labsuhu.satusnsu.site'),
  ('10000000-0000-4000-8000-000000000005', 'SNSU-KIMIA', 'lab-kimia', 'Laboratorium SNSU Kimia', 'SNSU_TK', 'labkimia.satusnsu.site')
ON CONFLICT ("code") DO UPDATE SET
  "slug" = EXCLUDED."slug",
  "name" = EXCLUDED."name",
  "directorate_code" = EXCLUDED."directorate_code",
  "subdomain" = EXCLUDED."subdomain",
  "is_active" = true,
  "updated_at" = CURRENT_TIMESTAMP;

INSERT INTO "roles" ("id", "code", "name", "description") VALUES
  ('20000000-0000-4000-8000-000000000001', 'director_viewer', 'Director Viewer', 'Views approved executive portal data and underlying approved records.'),
  ('20000000-0000-4000-8000-000000000002', 'lab_staff', 'Laboratory Staff', 'Creates and maintains operational records in an assigned laboratory.'),
  ('20000000-0000-4000-8000-000000000003', 'lab_head', 'Laboratory Head', 'Reviews laboratory operations and validates records for an assigned laboratory.'),
  ('20000000-0000-4000-8000-000000000004', 'validator', 'Validator', 'Verifies submitted operational data and reports.'),
  ('20000000-0000-4000-8000-000000000005', 'secretary', 'Secretary', 'Maintains administrative records and prepares approved reporting data.'),
  ('20000000-0000-4000-8000-000000000006', 'administrator', 'Administrator', 'Manages users, applications, roles, and operational configuration.')
ON CONFLICT ("code") DO UPDATE SET
  "name" = EXCLUDED."name",
  "description" = EXCLUDED."description";

INSERT INTO "applications" (
  "id", "code", "name", "application_type", "laboratory_id", "base_url"
) VALUES
  ('30000000-0000-4000-8000-000000000001', 'main-portal', 'Satu SNSU Main Portal', 'PORTAL', NULL, 'https://data.satusnsu.site'),
  ('30000000-0000-4000-8000-000000000002', 'lab-panjang', 'Satu SNSU Lab Panjang', 'LABORATORY', '10000000-0000-4000-8000-000000000001', 'https://labpanjang.satusnsu.site'),
  ('30000000-0000-4000-8000-000000000003', 'lab-massa', 'Satu SNSU Lab Massa', 'LABORATORY', '10000000-0000-4000-8000-000000000002', 'https://labmassa.satusnsu.site'),
  ('30000000-0000-4000-8000-000000000004', 'lab-akustik-vibrasi', 'Satu SNSU Lab Akustik dan Vibrasi', 'LABORATORY', '10000000-0000-4000-8000-000000000003', 'https://labakustikvibrasi.satusnsu.site'),
  ('30000000-0000-4000-8000-000000000005', 'lab-suhu', 'Satu SNSU Lab Suhu', 'LABORATORY', '10000000-0000-4000-8000-000000000004', 'https://labsuhu.satusnsu.site'),
  ('30000000-0000-4000-8000-000000000006', 'lab-kimia', 'Satu SNSU Lab Kimia', 'LABORATORY', '10000000-0000-4000-8000-000000000005', 'https://labkimia.satusnsu.site')
ON CONFLICT ("code") DO UPDATE SET
  "name" = EXCLUDED."name",
  "application_type" = EXCLUDED."application_type",
  "laboratory_id" = EXCLUDED."laboratory_id",
  "base_url" = EXCLUDED."base_url",
  "is_active" = true,
  "updated_at" = CURRENT_TIMESTAMP;

INSERT INTO "users" (
  "id", "username", "display_name", "job_title", "auth_source",
  "password_hash", "must_change_password", "account_status"
) VALUES
  (
    '40000000-0000-4000-8000-000000000001', '00100', 'DYAH STYARINI', 'DIREKTUR SNSU MRB', 'LOCAL',
    '$argon2id$v=19$m=65536,t=3,p=4$o/OYAPOkhoJWiliAnulnfg$GCp/t1WS/TwRmlEw2pIpzp+VNDmLk92o9VhQNwLUVzY', true, 'ACTIVE'
  ),
  (
    '40000000-0000-4000-8000-000000000002', '00200', 'FADHLI IHSAN', 'LAB. SNSU MASSA', 'LOCAL',
    '$argon2id$v=19$m=65536,t=3,p=4$KsvpzM+QS+zgCO+LSX5xBA$prcPeDc0yJEVft41BaRPkwnt96NdvQ5DzOjK1ZVeyN4', true, 'ACTIVE'
  ),
  (
    '40000000-0000-4000-8000-000000000003', '00300', 'KELVIN SAPTA DEWANTARA', 'LAB. SNSU SUHU', 'LOCAL',
    '$argon2id$v=19$m=65536,t=3,p=4$r+vkw0xW+aI6sl/+ikqBCQ$JS+Sfcuwddg5qFTndSaRnRf3jBdYHOM0ixTQHAJ4KZ0', true, 'ACTIVE'
  )
ON CONFLICT ("username") DO UPDATE SET
  "display_name" = EXCLUDED."display_name",
  "job_title" = EXCLUDED."job_title",
  "auth_source" = EXCLUDED."auth_source",
  "password_hash" = EXCLUDED."password_hash",
  "must_change_password" = true,
  "account_status" = 'ACTIVE',
  "updated_at" = CURRENT_TIMESTAMP;

INSERT INTO "user_lab_memberships" (
  "user_id", "laboratory_id", "membership_title", "is_primary"
) VALUES
  ('40000000-0000-4000-8000-000000000002', '10000000-0000-4000-8000-000000000002', 'LAB. SNSU MASSA', true),
  ('40000000-0000-4000-8000-000000000003', '10000000-0000-4000-8000-000000000004', 'LAB. SNSU SUHU', true)
ON CONFLICT ("user_id", "laboratory_id") DO UPDATE SET
  "membership_title" = EXCLUDED."membership_title",
  "is_primary" = EXCLUDED."is_primary";

INSERT INTO "access_grants" (
  "id", "user_id", "application_id", "role_id", "is_active"
) VALUES
  ('50000000-0000-4000-8000-000000000001', '40000000-0000-4000-8000-000000000001', '30000000-0000-4000-8000-000000000001', '20000000-0000-4000-8000-000000000001', true),
  ('50000000-0000-4000-8000-000000000002', '40000000-0000-4000-8000-000000000002', '30000000-0000-4000-8000-000000000003', '20000000-0000-4000-8000-000000000002', true),
  ('50000000-0000-4000-8000-000000000003', '40000000-0000-4000-8000-000000000003', '30000000-0000-4000-8000-000000000005', '20000000-0000-4000-8000-000000000002', true)
ON CONFLICT ("user_id", "application_id", "role_id") DO UPDATE SET
  "is_active" = true,
  "updated_at" = CURRENT_TIMESTAMP;
